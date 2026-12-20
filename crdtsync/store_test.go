package crdtsync_test

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"theneon.group/umoja/crdt"
	"theneon.group/umoja/crdtsync"
	"theneon.group/umoja/internal/crypto"
	"theneon.group/umoja/storage"
)

func TestEncryptedStoreRoundTrip(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	cipher, err := crypto.New(key)
	if err != nil {
		t.Fatal(err)
	}

	local, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "end.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()
	store := crdtsync.NewEncrypted(local, cipher)

	// Save a document with a ditinctive name we can grep for
	document, err := crdt.NewResidentDoc("01", "SECRET NAME", "SECRET ADDRESS", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Merge(context.Background(), "01", document.Bytes()); err != nil {
		t.Fatal(err)
	}

	// Raw DB payload must be ciphertext - it should not contain plaintext bytes
	raw, err := local.Get(context.Background(), "01")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw.Payload, []byte("SECRET NAME")) {
		t.Error("DB payload contains palintext 'SECRET NAME' - encryption not applied")
	}

	// Store.Get must return decrypted payload
	record, err := store.Get(context.Background(), "01")
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := crdt.LoadResidentDoc(record.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if name, _ := loaded.Get("name"); name != "SECRET NAME" {
		t.Errorf("name = %v, want SECRET NAME", name)
	}
}

func TestEncryptedStoreWrongKeyFails(t *testing.T) {
	key1 := make([]byte, 32)
	key2 := make([]byte, 32)
	key2[0] = 1 

	cipher1, _ := crypto.New(key1)
	cipher2, _ := crypto.New(key2)

	local, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "enc.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()

	document, _ := crdt.NewResidentDoc("01", "Alice Lovelace", "address", true)
	if _, err := crdtsync.NewEncrypted(local, cipher1).
			Merge(context.Background(), "01", document.Bytes()); err != nil {
			t.Fatal(err)
	}

	if _, err := crdtsync.NewEncrypted(local, cipher2).
			Get(context.Background(), "01"); err == nil {
				t.Error("Get with wrong key should fail")
			}
}

func TestEncryptedStoreConcurrentMergeMerge(t *testing.T) {
	/* Encruption is transparent to merge - same setup as the plaintext
	** concurrent-merge test, but assert it still works with cipher
	*/
	key := make([]byte, 32)
	cipher, _ := crypto.New(key)

	local, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "enc.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()
	store := crdtsync.NewEncrypted(local, cipher)

	base, _ := crdt.NewResidentDoc("01", "Alice Lovelace", "old address", true)
	if _, err := store.Merge(context.Background(), "01", base.Bytes()); err != nil {
		t.Fatal(err)
	}

	baseA, _ := base.Fork()
	baseB, _ := base.Fork()
	baseA.Set("address", "new address")
	baseB.Set("registeredVoter", false)

	if _, err := store.Merge(context.Background(), "01", baseA.Bytes()); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Merge(context.Background(), "01", baseB.Bytes()); err != nil {
		t.Fatal(err)
	}

	record, _ := store.Get(context.Background(), "01")
	document, _ := crdt.LoadResidentDoc(record.Payload)
	address, _ := document.Get("address")
	voter, _ := document.Get("registeredVoter")
	if address != "new address" {
		t.Errorf("address = %v, want new", address)
	}
	if voter != false {
		t.Errorf("voter = %v, want false", voter)
	}
}
