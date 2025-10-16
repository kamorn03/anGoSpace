package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func Open(path string) (*sql.DB, error) {
	// _pragma=busy_timeout=5000 makes writes friendlier
	dsn := path + "?_pragma=busy_timeout=5000&_pragma=foreign_keys=ON"
	return sql.Open("sqlite", dsn)
}

func Migrate(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS todos (
id INTEGER PRIMARY KEY AUTOINCREMENT,
title TEXT NOT NULL,
completed INTEGER NOT NULL DEFAULT 0,
created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
`)
	return err
}
