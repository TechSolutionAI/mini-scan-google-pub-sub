package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type sqliteStore struct {
	db *sql.DB
}

// NewSQLiteStore creates a new SQLite-backed store
func NewSQLiteStore(dbPath string) (Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	store := &sqliteStore{db: db}
	if err := store.init(); err != nil {
		db.Close()
		return nil, err
	}

	return store, nil
}

func (s *sqliteStore) init() error {
	query := `
		CREATE TABLE IF NOT EXISTS scan_results (
			ip TEXT NOT NULL,
			port INTEGER NOT NULL,
			service TEXT NOT NULL,
			last_scanned INTEGER NOT NULL,
			response TEXT NOT NULL,
			PRIMARY KEY (ip, port, service)
		);
		
		CREATE INDEX IF NOT EXISTS idx_last_scanned ON scan_results(last_scanned);
	`

	_, err := s.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	return nil
}

func (s *sqliteStore) Upsert(ctx context.Context, ip string, port uint32, service string, timestamp time.Time, response string) error {
	timestampUnix := timestamp.Unix()

	query := `
		INSERT INTO scan_results (ip, port, service, last_scanned, response)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(ip, port, service) 
		DO UPDATE SET
			last_scanned = CASE 
				WHEN excluded.last_scanned > scan_results.last_scanned 
				THEN excluded.last_scanned 
				ELSE scan_results.last_scanned 
			END,
			response = CASE 
				WHEN excluded.last_scanned > scan_results.last_scanned 
				THEN excluded.response 
				ELSE scan_results.response 
			END
	`

	_, err := s.db.ExecContext(ctx, query, ip, port, service, timestampUnix, response)
	if err != nil {
		return fmt.Errorf("failed to upsert scan result: %w", err)
	}

	return nil
}

func (s *sqliteStore) Close() error {
	return s.db.Close()
}