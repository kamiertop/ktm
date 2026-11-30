package db

import (
	"path/filepath"

	"github.com/jmoiron/sqlx"
	_ "turso.tech/database/tursogo"

	"github.com/kamiertop/ktm/pkg/utils"
)

const driverName = "turso"

type DB struct {
	*sqlx.DB
}

// OpenDB 打开数据库连接
func OpenDB() (*DB, error) {
	exeDir, err := utils.GetExeDir()
	if err != nil {
		return nil, err
	}

	db, err := sqlx.Open(driverName, filepath.Join(exeDir, "turso-ktm.db"))
	if err != nil {
		return nil, err
	}

	return &DB{DB: db}, nil
}

func (db *DB) Close() error {
	return db.DB.Close()
}
