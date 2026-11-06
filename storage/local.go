package storage

import (
	"context"
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

type LocalStore struct {
	db *sql.DB
}

func NewLocalStore(dbPath string) (*LocalStore, error) {
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_synchronous=NORMAL&_busy_timeout=5000")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS records (
			id TEXT PRIMARY KEY,
			payload BLOB NOT NULL,
			synced_at DATETIME
		)
	`)
	if err != nil {
		return nil, err
	}
	return &LocalStore{db: db}, nil
}

func (s *LocalStore) Save(ctx context.Context, record *Record) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT OR REPLACE INTO records (id, payload, synced_at) VALUES (?, ?, ?)`,
		record.ID, record.Payload, record.SyncedAt,
	)
	return err
}

func (store *LocalStore) Get(ctx context.Context, id string) (Record, error) {
	var record Record
	record.ID = id
	err := store.db.QueryRowContext(ctx,
		`SELECT payload, synced_at FROM records WHERE id = ?`, id,
	).Scan(&record.Payload, &record.SyncedAt)
	return record, err
}
