package database

import (
	"database/sql"
)

// Connect opens a database/sql handle.
// Chapter example uses the postgres driver; this version accepts any driver
// name so the sample can also run with a pure-Go SQLite driver.
func Connect(driverName, connectionString string) (*sql.DB, error) {
	db, err := sql.Open(
		driverName,
		connectionString,
	)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// ConnectPostgres matches the chapter snippet (requires a postgres driver).
func ConnectPostgres(connectionString string) (*sql.DB, error) {
	db, err := sql.Open(
		"postgres",
		connectionString,
	)
	if err != nil {
		return nil, err
	}
	return db, nil
}
