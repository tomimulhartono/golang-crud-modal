package database

import (
	"database/sql"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

const defaultDSN = "root:@tcp(localhost:3306)/golang"

// Connect opens a MySQL connection using the DATABASE_DSN env var,
// falling back to a local default.
func Connect() (*sql.DB, error) {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = defaultDSN
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	return db, db.Ping()
}
