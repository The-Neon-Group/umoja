package storage

import (
	"context"
	"sync"
	"time"
)

type Enqueuer interface {
	Enqueue(rec Record)
}

type SyncQueue struct {
	local  *LocalStore
	remote Store
	mu     sync.Mutex
	wake   chan struct{}
}

func (queue *SyncQueue) Enqueue(record Record) {
	// Mark synced_at as nil so the sweeper picks it up
	queue.local.db.Exec(
		`UPDATE records SET synced_at = NULL WHERE id = ?`, record.ID,
	)
	select {
	case queue.wake <- struct{}{}:
	default: // already awake
	}
}

func (queue *SyncQueue) Run(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-queue.wake:
		}

		_ = queue.Flush(ctx)
	}
}

func NewSyncQueue(local *LocalStore, remote Store) *SyncQueue {
	return &SyncQueue{local: local, remote: remote, wake: make(chan struct{}, 1)}
}

func (queue *SyncQueue) Flush(ctx context.Context) error {
	rows, err := queue.local.db.QueryContext(ctx,
		`SELECT id, payload FROM records WHERE synced_at IS NULL LIMIT 100`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var firstErr error
	for rows.Next() {
		var record Record
		if err := rows.Scan(&record.ID, &record.Payload); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if err := queue.remote.Save(ctx, &record); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		queue.local.db.ExecContext(ctx,
			`UPDATE records SET synced_at = ? WHERE id = ?`, time.Now(), record.ID)
	}
	if err := rows.Err(); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}
