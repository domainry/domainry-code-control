package databasehost

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	ormdialect "github.com/domainry/domainry-orm/dialect"
	ormdriver "github.com/domainry/domainry-orm/driver"
	ormmysql "github.com/domainry/domainry-orm/mysql"
	ormpostgres "github.com/domainry/domainry-orm/postgres"
	ormsqlite "github.com/domainry/domainry-orm/sqlite"
	mysqldriver "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

type Config struct {
	Driver     string
	DSN        string
	Schema     string
	SQLitePath string
}

func ConfigFromEnvironment() (Config, error) {
	config := Config{
		Driver: strings.ToLower(environment("DATABASE_DRIVER", "sqlite")), DSN: strings.TrimSpace(os.Getenv("DATABASE_DSN")),
		Schema: strings.TrimSpace(os.Getenv("DATABASE_SCHEMA")), SQLitePath: environment("APP_DB_PATH", "data/control.db"),
	}
	switch config.Driver {
	case "sqlite":
		if config.DSN != "" || config.Schema != "" {
			return Config{}, errors.New("SQLite uses APP_DB_PATH and does not accept DATABASE_DSN or DATABASE_SCHEMA")
		}
	case "postgres":
		if config.DSN == "" {
			return Config{}, errors.New("DATABASE_DSN is required when DATABASE_DRIVER=postgres")
		}
		if config.Schema == "" {
			config.Schema = "public"
		}
	case "mysql", "tidb":
		if config.DSN == "" {
			return Config{}, fmt.Errorf("DATABASE_DSN is required when DATABASE_DRIVER=%s", config.Driver)
		}
		if config.Schema != "" {
			return Config{}, fmt.Errorf("DATABASE_SCHEMA is not supported when DATABASE_DRIVER=%s", config.Driver)
		}
	default:
		return Config{}, fmt.Errorf("unsupported DATABASE_DRIVER %q", config.Driver)
	}
	return config, nil
}

type Host struct {
	database *sql.DB
	profile  ormdriver.Profile
	renderer ormdialect.Renderer
	driver   string
	schema   string
	filePath string
}

func Open(ctx context.Context, config Config) (*Host, error) {
	if ctx == nil {
		return nil, errors.New("database context is required")
	}
	config.Driver = strings.ToLower(strings.TrimSpace(config.Driver))
	config.Schema = strings.TrimSpace(config.Schema)
	profile, sqlDriver, dsn, filePath, err := resolveConnection(config)
	if err != nil {
		return nil, err
	}
	rendererDriver := config.Driver
	if rendererDriver == "tidb" {
		rendererDriver = "mysql"
	}
	renderer, err := ormdialect.ParseRenderer(rendererDriver, config.Schema, "")
	if err != nil {
		return nil, err
	}
	database, err := sql.Open(sqlDriver, dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s database", config.Driver)
	}
	if config.Driver == "sqlite" {
		database.SetMaxOpenConns(1)
	} else {
		database.SetMaxOpenConns(20)
		database.SetMaxIdleConns(5)
		database.SetConnMaxLifetime(30 * time.Minute)
	}
	pingContext, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := database.PingContext(pingContext); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("connect %s database", config.Driver)
	}
	if err := verifyDatabaseEngine(pingContext, database, config.Driver); err != nil {
		_ = database.Close()
		return nil, err
	}
	if filePath != "" {
		if err := os.Chmod(filePath, 0o600); err != nil {
			_ = database.Close()
			return nil, err
		}
	}
	return &Host{database: database, profile: profile, renderer: renderer, driver: config.Driver, schema: config.Schema, filePath: filePath}, nil
}

func (host *Host) Close() error {
	if host == nil || host.database == nil {
		return nil
	}
	return host.database.Close()
}

func (host *Host) Database() *sql.DB             { return host.database }
func (host *Host) Profile() ormdriver.Profile    { return host.profile }
func (host *Host) Renderer() ormdialect.Renderer { return host.renderer }
func (host *Host) Driver() string                { return host.driver }
func (host *Host) Schema() string                { return host.schema }
func (host *Host) FilePath() string              { return host.filePath }

func resolveConnection(config Config) (ormdriver.Profile, string, string, string, error) {
	switch strings.ToLower(strings.TrimSpace(config.Driver)) {
	case "sqlite":
		absolute, err := secureSQLitePath(config.SQLitePath)
		if err != nil {
			return nil, "", "", "", err
		}
		dsn := (&url.URL{Scheme: "file", Path: absolute}).String() + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
		return ormsqlite.NewProfile(), "sqlite", dsn, absolute, nil
	case "postgres":
		return ormpostgres.NewProfile(), "pgx", strings.TrimSpace(config.DSN), "", nil
	case "mysql":
		return ormmysql.NewProfile(), "mysql", strings.TrimSpace(config.DSN), "", nil
	case "tidb":
		dsn, err := tiDBDSN(config.DSN)
		if err != nil {
			return nil, "", "", "", err
		}
		return newTiDBProfile(), "mysql", dsn, "", nil
	default:
		return nil, "", "", "", fmt.Errorf("unsupported database driver %q", config.Driver)
	}
}

func tiDBDSN(value string) (string, error) {
	config, err := mysqldriver.ParseDSN(strings.TrimSpace(value))
	if err != nil {
		return "", errors.New("DATABASE_DSN is not a valid TiDB DSN")
	}
	if config.Params == nil {
		config.Params = make(map[string]string)
	}
	for key := range config.Params {
		if strings.EqualFold(key, "tidb_skip_isolation_level_check") {
			return "", errors.New("TiDB isolation-level checks cannot be disabled")
		}
		if strings.EqualFold(key, "tidb_txn_mode") {
			delete(config.Params, key)
		}
	}
	config.Params["tidb_txn_mode"] = "'pessimistic'"
	return config.FormatDSN(), nil
}

func verifyDatabaseEngine(ctx context.Context, database *sql.DB, driver string) error {
	if driver != "mysql" && driver != "tidb" {
		return nil
	}
	var version string
	if err := database.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version); err != nil {
		return fmt.Errorf("verify %s database engine", driver)
	}
	isTiDB := strings.Contains(strings.ToLower(version), "tidb")
	if driver == "tidb" && !isTiDB {
		return errors.New("DATABASE_DRIVER=tidb requires a TiDB server")
	}
	if driver == "mysql" && isTiDB {
		return errors.New("TiDB must use DATABASE_DRIVER=tidb")
	}
	return nil
}

func secureSQLitePath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", errors.New("APP_DB_PATH is required when DATABASE_DRIVER=sqlite")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(absolute), 0o700); err != nil {
		return "", err
	}
	directoryInformation, err := os.Stat(filepath.Dir(absolute))
	if err != nil {
		return "", err
	}
	if !directoryInformation.IsDir() || directoryInformation.Mode().Perm()&0o022 != 0 {
		return "", errors.New("SQLite database directory must not be group/world writable")
	}
	information, statErr := os.Lstat(absolute)
	if errors.Is(statErr, os.ErrNotExist) {
		file, err := os.OpenFile(absolute, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
		if err != nil {
			return "", errors.New("create SQLite database")
		}
		if err := file.Close(); err != nil {
			return "", errors.New("close SQLite database")
		}
		information, statErr = os.Lstat(absolute)
	}
	if statErr != nil {
		return "", statErr
	}
	if !information.Mode().IsRegular() || information.Mode()&os.ModeSymlink != 0 || information.Mode().Perm()&0o077 != 0 {
		return "", errors.New("SQLite database must be a private regular file")
	}
	if stat, ok := information.Sys().(*syscall.Stat_t); !ok || stat.Nlink != 1 {
		return "", errors.New("SQLite database must have exactly one link")
	}
	return absolute, nil
}

func environment(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
