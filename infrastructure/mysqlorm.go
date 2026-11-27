package infrastructure

import (
	"context"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func ConnectMySQLOrm(ctx context.Context, dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db, pingMySQLOrm(db)
}

func pingMySQLOrm(db *gorm.DB) (err error) {
	// wait until db is ready
	for start := time.Now(); time.Since(start) < (5 * time.Second); {

		dbSQL, err := db.DB()
		if err != nil {
			break
		}

		// Hacemos un ping para asegurarnos de que la base de datos está viva
		err = dbSQL.Ping()
		if err == nil {
			return nil
		}

		time.Sleep(1 * time.Second)
	}

	return err
}

type MySQLRepositoryOrm struct {
	DB *gorm.DB
}
