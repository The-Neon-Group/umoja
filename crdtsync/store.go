package crdtsync

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"theneon.group/umoja/crdt"
	"theneon.group/umoja/storage"
)

type Store struct {
	local *storage.LocalStore
}

func (store *Store) List(ctx context.Context) ([]*crdt.ResidentDoc, error) {
	records, err := store.local.List(ctx)
	if err != nil {
		return nil, err
	}

	documents := make([]*crdt.ResidentDoc, 0, len(records))
	for _, record := range records {
		document, err := crdt.LoadResidentDoc(record.Payload)
		if err != nil {
			return nil, fmt.Errorf("record %s: %w", record.ID, err)
		}
		documents = append(documents, document)
	}
	return documents, nil
}

func New(local *storage.LocalStore) *Store { return &Store{local: local} }

func (store *Store) Get(ctx context.Context, id string) (storage.Record, error) {
	return store.local.Get(ctx, id)
}

func (store *Store) Merge(ctx context.Context, id string, incoming []byte) (storage.Record, error) {
	existing, err := store.local.Get(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		record := storage.Record{ID: id, Payload: incoming}
		return record, store.local.Save(ctx, &record)
	}
	if err != nil {
		return storage.Record{}, err
	}

	document, err := crdt.LoadResidentDoc(existing.Payload)
	if err != nil {
		return storage.Record{}, err
	}
	if err := document.Merge(incoming); err != nil {
		return storage.Record{}, err
	}

	record := storage.Record{ID: id, Payload: document.Bytes()}
	return record, store.local.Save(ctx, &record)
}
