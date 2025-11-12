package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func Connect(ctx context.Context, dsn string, schemaFile string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite3: %w", err)
	}

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping sqlite3: %w", err)
	}

	// bootstrap schema
	if schemaFile != "" {
		if err := BootstrapSchema(db, schemaFile); err != nil {
			return nil, err
		}
	}

	fmt.Println("✅ Connected to SQLite3 successfully")
	return db, nil
}

func BootstrapSchema(db *sql.DB, schemaPath string) error {
	schema, err := ioutil.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("failed to read schema: %w", err)
	}

	if _, err := db.Exec(string(schema)); err != nil {
		return fmt.Errorf("failed to execute schema: %w", err)
	}

	log.Println("✅ Database schema bootstrapped successfully")
	return nil
}
