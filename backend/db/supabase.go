package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

type SupabaseClient struct {
	db *sql.DB
}

func NewSupabaseClient(databaseURL string) (*SupabaseClient, error) {
	connStr := fmt.Sprintf("%s?sslmode=require", databaseURL)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(time.Hour)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &SupabaseClient{db: db}, nil
}

func (sc *SupabaseClient) Query(query string, args ...interface{}) (*sql.Rows, error) {
	return sc.db.Query(query, args...)
}

func (sc *SupabaseClient) QueryRow(query string, args ...interface{}) *sql.Row {
	return sc.db.QueryRow(query, args...)
}

func (sc *SupabaseClient) Exec(query string, args ...interface{}) (sql.Result, error) {
	return sc.db.Exec(query, args...)
}

func (sc *SupabaseClient) BeginTx() (*sql.Tx, error) {
	return sc.db.Begin()
}

func (sc *SupabaseClient) Close() error {
	return sc.db.Close()
}

func (sc *SupabaseClient) Health() error {
	return sc.db.Ping()
}

func (sc *SupabaseClient) DB() *sql.DB {
	return sc.db
}
