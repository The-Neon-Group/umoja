package storage

import (
	"context"
	"time"
)

type Record struct {
	ID       string
	Payload  []byte
	SyncedAt *time.Time // nil until remote acknowledges
}

type Store interface {
	// Save a record to the store. Returns an error if the record already exists.
	Save(ctx context.Context, record *Record) error
}
