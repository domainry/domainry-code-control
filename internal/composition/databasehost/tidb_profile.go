package databasehost

import (
	"context"
	"database/sql"

	ormdriver "github.com/domainry/domainry-orm/driver"
	ormmysql "github.com/domainry/domainry-orm/mysql"
)

type tidbProfile struct{ ormmysql.Profile }

func newTiDBProfile() tidbProfile { return tidbProfile{Profile: ormmysql.NewProfile()} }

func (tidbProfile) BeginWrite(ctx context.Context, database *sql.DB) (ormdriver.Transaction, error) {
	transaction, err := database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	return ormdriver.StandardTransaction{Tx: transaction}, nil
}
