package crdtsync

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"theneon.group/umoja/crdt"
	"theneon.group/umoja/internal/crypto"
	"theneon.group/umoja/storage"
)

type Store struct {
	local  *storage.LocalStore
	cipher *crypto.Cipher // nil = no encryption (tests, dev)
}

func New(local *storage.LocalStore) *Store {
	return &Store{local: local}
}

func NewEncrypted(local *storage.LocalStore, cipher *crypto.Cipher) *Store {
	return &Store{local: local, cipher: cipher}
}

func (store *Store) Get(ctx context.Context, id string) (storage.Record, error) {
	record, err := store.local.Get(ctx, id)
	if err != nil {
		return record, err
	}
	if store.cipher != nil {
		plain, err := store.cipher.Open(record.Payload)
		if err != nil {
			return storage.Record{}, fmt.Errorf("decrypt %s: %w", id, err)
		}
		record.Payload = plain
	}
	return record, nil
}

func (store *Store) List(ctx context.Context) ([]*crdt.ResidentDoc, error) {
	records, err := store.local.List(ctx)
	if err != nil {
		return nil, err
	}

	documents := make([]*crdt.ResidentDoc, 0, len(records))
	for _, record := range records {
		payload := record.Payload
		if store.cipher != nil {
			payload, err = store.cipher.Open(payload)
			if err != nil {
				return nil, fmt.Errorf("decrypt %s: %w", record.ID, err)
			}
		}
		document, err := crdt.LoadResidentDoc(payload)
		if err != nil {
			return nil, fmt.Errorf("record %s: %w", record.ID, err)
		}
		documents = append(documents, document)
	}
	return documents, nil
}

/* Merge merges incoming plaintext bytes into the stored document and returns
** the merged document as PLAINTEXT (for the HTTP handler to send to the shard)
** The DB stores ciphertext when a cipher is configured
 */
func (store *Store) Merge(ctx context.Context, id string, incoming []byte) (storage.Record, error) {
	existing, err := store.local.Get(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return store.saveMerged(ctx, id, incoming)
	}
	if err != nil {
		return storage.Record{}, err
	}

	existingPlain := existing.Payload
	if store.cipher != nil {
		existingPlain, err = store.cipher.Open(existing.Payload)
		if err != nil {
			return storage.Record{}, fmt.Errorf("decrypt existing %s: %w", id, err)
		}
	}

	document, err := crdt.LoadResidentDoc(existingPlain)
	if err != nil {
		return storage.Record{}, err
	}
	if err := document.Merge(incoming); err != nil {
		return storage.Record{}, err
	}
	return store.saveMerged(ctx, id, document.Bytes())
}

// saveMerged encrypts (if configured), stores, and returns the PLAINTEXT record
func (store *Store) saveMerged(ctx context.Context, id string, plaintext []byte) (storage.Record, error) {
	stored := plaintext
	if store.cipher != nil {
		var err error
		stored, err = store.cipher.Seal(plaintext)
		if err != nil {
			return storage.Record{}, fmt.Errorf("encrypt %s: %w", id, err)
		}
	}
	if err := store.local.Save(ctx, &storage.Record{ID: id, Payload: stored}); err != nil {
		return storage.Record{}, err
	}
	return storage.Record{ID: id, Payload: plaintext}, nil
}
