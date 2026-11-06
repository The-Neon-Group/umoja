package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"

	"theneon.group/umoja/crdt"
	"theneon.group/umoja/crdtsync"
	"theneon.group/umoja/storage"
)

func TestCRDTSyncResident(t *testing.T) {
	gin.SetMode(gin.TestMode)

	central, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "central.db"))
	if err != nil {
		t.Fatal(err)
	}
	store := crdtsync.New(central)
	router := newRouter(*store)

	// Seed the central DB with a document where registeredVoter=true.
	seedDoc, err := crdt.NewResidentDoc("01", "Ricki Lake", "old address", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Merge(context.Background(), "01", seedDoc.Bytes()); err != nil {
		t.Fatal(err)
	}

	// The shard pushes a document where only address changed.
	localDoc, err := crdt.NewResidentDoc("01", "Ricki Lake", "new address", true)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/sync/resident/01",
		bytes.NewReader(localDoc.Bytes()))
	req.Header.Set("Content-Type", "application/octet-stream")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("push status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Read back the merged doc from central.
	stored, err := store.Get(context.Background(), "01")
	if err != nil {
		t.Fatal(err)
	}
	merged, err := crdt.LoadResidentDoc(stored.Payload)
	if err != nil {
		t.Fatal(err)
	}

	addr, _ := merged.Get("address")
	voter, _ := merged.Get("registeredVoter")
	if addr != "new address" {
		t.Errorf("address = %v, want new address", addr)
	}
	if voter != true {
		t.Errorf("registeredVoter = %v, want true", voter)
	}
}
