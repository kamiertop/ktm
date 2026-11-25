package db

import (
	"path/filepath"

	"github.com/jmoiron/sqlx"
	_ "turso.tech/database/tursogo"

	"github.com/kamiertop/ktm/pkg/utils"
)

const driverName = "turso"

func OpenDB() (*sqlx.DB, error) {
	exeDir, err := utils.GetExeDir()
	if err != nil {
		return nil, err
	}

	return sqlx.Open(driverName, filepath.Join(exeDir, "turso-ktm.db"))
}

func CloseDB(db *sqlx.DB) error {
	return db.Close()
}
