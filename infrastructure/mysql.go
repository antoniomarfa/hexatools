package infrastructure

import (
	"context"
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
	"github.com/pressly/goose/v3"
)

// ConnectMySQLDB opens a connection to MySQL
// and ensures that the database is reachable.
func ConnectMySQLDB(ctx context.Context, dsn string) (*sql.DB, error) {

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	err = pingSql(ctx, db)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

// MigrateMySQLDB runs all migrations found
// in the given directory against the db.
func MigrateMySQLDB(db *sql.DB, migrationsDir string) error {

	if err := goose.SetDialect("mysql"); err != nil {
		return err
	}

	goose.SetTableName("goose_db_version")

	return goose.Up(db, migrationsDir)
}

// MySQLRepository struct
type MySQLRepository struct {
	DB *sql.DB
}
