package crdtsync

import (
	"context"

	"theneon.group/umoja/crdt"
	"theneon.group/umoja/storage"
)

type Store struct {
	local *storage.LocalStore
}

func New(local *storage.LocalStore) *Store { return &Store{local: local} }

func (s *Store) Get(ctx context.Context, id string) (storage.Record, error) {
	return s.local.Get(ctx, id)
}

func (s *Store) Merge(ctx context.Context, id string, incoming []byte) (storage.Record, error) {
	existing, err := s.local.Get(ctx, id)
	if err != nil {
		// No prior document — store the incoming one as-is.
		rec := storage.Record{ID: id, Payload: incoming}
		return rec, s.local.Save(ctx, &rec)
	}

	doc, err := crdt.LoadResidentDoc(existing.Payload)
	if err != nil {
		return storage.Record{}, err
	}
	if err := doc.Merge(incoming); err != nil {
		return storage.Record{}, err
	}

	rec := storage.Record{ID: id, Payload: doc.Bytes()}
	return rec, s.local.Save(ctx, &rec)
}

type CRDTStore struct {
	local *storage.LocalStore
}

func (store *CRDTStore) SaveDocument(ctx context.Context, id string, payload []byte) error {
	// Load any existing central doc, merge, save
	existing, err := store.local.Get(ctx, id)
	if err == nil {
		doc, _ := crdt.LoadResidentDoc(existing.Payload)
		if err := doc.Merge(payload); err != nil {
			return err
		}
		payload = doc.Bytes()
	}
	return store.local.Save(ctx, &storage.Record{ID: id, Payload: payload})
}
