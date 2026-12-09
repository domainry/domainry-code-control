package databasehost

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigFromEnvironmentUsesOneExplicitDatabaseContract(t *testing.T) {
	t.Setenv("DATABASE_DRIVER", "sqlite")
	t.Setenv("APP_DB_PATH", "data/control.db")
	config, err := ConfigFromEnvironment()
	if err != nil || config.Driver != "sqlite" || config.SQLitePath != "data/control.db" {
		t.Fatalf("config=%+v err=%v", config, err)
	}
	t.Setenv("DATABASE_DSN", "postgres://do-not-log@database/control")
	if _, err := ConfigFromEnvironment(); err == nil {
		t.Fatal("SQLite accepted DATABASE_DSN")
	}

	t.Setenv("DATABASE_DRIVER", "postgres")
	t.Setenv("APP_DB_PATH", "")
	config, err = ConfigFromEnvironment()
	if err != nil || config.Schema != "public" {
		t.Fatalf("config=%+v err=%v", config, err)
	}

	t.Setenv("DATABASE_DRIVER", "tidb")
	t.Setenv("DATABASE_DSN", "user:pass@tcp(database:4000)/control?tidb_skip_isolation_level_check=1")
	t.Setenv("DATABASE_SCHEMA", "")
	if _, err := ConfigFromEnvironment(); err != nil {
		t.Fatal(err)
	}
	if _, _, _, _, err := resolveConnection(Config{Driver: "tidb", DSN: os.Getenv("DATABASE_DSN")}); err == nil {
		t.Fatal("TiDB accepted disabled isolation checks")
	}
}

func TestOpenSQLiteSecuresOnePersistentFile(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "control")
	path := filepath.Join(directory, "control.db")
	host, err := Open(t.Context(), Config{Driver: "sqlite", SQLitePath: path})
	if err != nil {
		t.Fatal(err)
	}
	defer host.Close()
	if host.FilePath() != path || host.Driver() != "sqlite" {
		t.Fatalf("host path=%q driver=%q", host.FilePath(), host.Driver())
	}
	information, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if information.Mode().Perm() != 0o600 {
		t.Fatalf("database mode=%o", information.Mode().Perm())
	}
}

func TestOpenSQLiteRejectsLinksBroadFileAndWritableDirectory(t *testing.T) {
	directory := t.TempDir()
	target := filepath.Join(directory, "target.db")
	if err := os.WriteFile(target, []byte{}, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(directory, "link.db")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(t.Context(), Config{Driver: "sqlite", SQLitePath: link}); err == nil {
		t.Fatal("SQLite accepted a symbolic link")
	}
	hardLink := filepath.Join(directory, "hard-link.db")
	if err := os.Link(target, hardLink); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(t.Context(), Config{Driver: "sqlite", SQLitePath: target}); err == nil {
		t.Fatal("SQLite accepted a multiply linked file")
	}
	if err := os.Remove(hardLink); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(target, 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(t.Context(), Config{Driver: "sqlite", SQLitePath: target}); err == nil {
		t.Fatal("SQLite accepted a group-readable file")
	}

	unsafeDirectory := filepath.Join(directory, "unsafe")
	if err := os.Mkdir(unsafeDirectory, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(unsafeDirectory, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(t.Context(), Config{Driver: "sqlite", SQLitePath: filepath.Join(unsafeDirectory, "control.db")}); err == nil {
		t.Fatal("SQLite accepted a group/world writable directory")
	}
}
