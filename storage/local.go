package storage

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type LocalStore struct {
	db *sql.DB
}

func (store *LocalStore) Close() error { return store.db.Close() }

func (store *LocalStore) Get(ctx context.Context, id string) (Record, error) {
	var record Record
	record.ID = id
	err := store.db.QueryRowContext(ctx,
		`SELECT payload, synced_at FROM records WHERE id = ?`, id,
	).Scan(&record.Payload, &record.SyncedAt)
	return record, err
}

func (store *LocalStore) List(ctx context.Context) ([]Record, error) {
	rows, err := store.db.QueryContext(ctx,
		`SELECT id, payload, synced_at FROM records ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []Record
	for rows.Next() {
		var r Record
		if err := rows.Scan(&r.ID, &r.Payload, &r.SyncedAt); err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, rows.Err()
}

func (store *LocalStore) MarkSynced(ctx context.Context, id string) error {
	_, err := store.db.ExecContext(ctx,
		`UPDATE records SET synced_at = ? WHERE id = ?`, time.Now(), id)
	return err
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
