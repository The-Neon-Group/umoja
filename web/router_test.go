package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"

	"theneon.group/umoja/crdt"
	"theneon.group/umoja/crdtsync"
	"theneon.group/umoja/storage"
	"theneon.group/umoja/web/dto"
)

func TestCRDTSyncResident(t *testing.T) {
	gin.SetMode(gin.TestMode)

	central, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "central.db"))
	if err != nil {
		t.Fatal(err)
	}
	store := crdtsync.New(central)
	defer central.Close()
	router := newRouter(store)

	// Seed the central DB with a document where registeredVoter=true.
	seedDoc, err := crdt.NewResidentDoc("01", "Ricki Lake", "old address", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Merge(context.Background(), "01", seedDoc.Bytes()); err != nil {
		t.Fatal(err)
	}

	// The shard loads the current doc, changes only address, and pushes
	stored, err := store.Get(context.Background(), "01")
	if err != nil {
		t.Fatal(err)
	}

	// The shard pushes a document where only address changed.
	localDoc, err := crdt.LoadResidentDoc(stored.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := localDoc.Set("address", "new address"); err != nil {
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
	stored, err = store.Get(context.Background(), "01")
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

func TestCRDTMergeEmptyDB(t *testing.T) {
	gin.SetMode(gin.TestMode)

	central, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "central.db"))
	if err != nil {
		t.Fatal(err)
	}
	store := crdtsync.New(central)
	defer central.Close()
	router := newRouter(store)

	// the shard pushes a document where the table is empty
	doc, _ := crdt.NewResidentDoc("99", "Fresh Resident", "123 Main Street", false)

	req := httptest.NewRequest(http.MethodPost, "/sync/resident/99",
		bytes.NewReader(doc.Bytes()))
	req.Header.Set("Content-Type", "application/octet-stream")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("push status = %d, body = %s", rec.Code, rec.Body.String())
	}

	// Read back the merged doc from central.
	stored, err := store.Get(context.Background(), "99")
	if err != nil {
		t.Fatal(err)
	}
	merged, err := crdt.LoadResidentDoc(stored.Payload)
	if err != nil {
		t.Fatal(err)
	}

	addr, _ := merged.Get("address")
	voter, _ := merged.Get("registeredVoter")
	if addr != "123 Main Street" {
		t.Errorf("address = %v, want new address", addr)
	}
	if voter != false {
		t.Errorf("registeredVoter = %v, want false", voter)
	}
}

func TestCRDTConcurrentFieldMerge(t *testing.T) {
	gin.SetMode(gin.TestMode)
	central, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "c.db"))
	if err != nil {
		t.Fatal(err)
	}
	store := crdtsync.New(central)

	// Seed the central DB
	base, err := crdt.NewResidentDoc("01", "Ricki Lake", "old address", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Merge(context.Background(), "01", base.Bytes()); err != nil {
		t.Fatal(err)
	}

	// Two independent forks of the same base - each gets a new actor ID
	shardA, err := base.Fork()
	if err != nil {
		t.Fatal(err)
	}

	shardB, err := base.Fork()
	if err != nil {
		t.Fatal(err)
	}

	// Concurrent edits to different fields
	if err := shardA.Set("address", "new address"); err != nil {
		t.Fatal(err)
	} // A changes address
	if err := shardB.Set("registeredVoter", false); err != nil {
		t.Fatal(err)
	} // B changes voter

	// Merge both back into central.
	if _, err := store.Merge(context.Background(), "01", shardA.Bytes()); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Merge(context.Background(), "01", shardB.Bytes()); err != nil {
		t.Fatal(err)
	}

	// Both changes must survive - they touched different keys
	rec, err := store.Get(context.Background(), "01")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := crdt.LoadResidentDoc(rec.Payload)
	if err != nil {
		t.Fatal(err)
	}

	addr, _ := doc.Get("address")
	voter, _ := doc.Get("registeredVoter")
	if addr != "new address" {
		t.Errorf("address = %v, want new address", addr)
	}
	if voter != false {
		t.Errorf("registeredVoter = %v, want false", voter)
	}
}

func TestListResidents(t *testing.T) {
	gin.SetMode(gin.TestMode)

	central, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "central.db"))
	if err != nil {
		t.Fatal(err)
	}
	store := crdtsync.New(central)
	defer central.Close()
	router := newRouter(store)

	// Seed two docs in non-sorted order to prove ORDER BY works.
	for _, args := range [][4]any{
		{"02", "Marge Simpson", "5375 Carolwood Dr", false},
		{"01", "Ricki Lake", "44 Autumn Park", true},
	} {
		doc, err := crdt.NewResidentDoc(
			args[0].(string), args[1].(string), args[2].(string), args[3].(bool))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.Merge(context.Background(), args[0].(string), doc.Bytes()); err != nil {
			t.Fatal(err)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/residents", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var got []dto.Resident
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v (body = %s)", err, rec.Body.String())
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].ID != "01" || got[1].ID != "02" {
		t.Errorf("order = %s,%s; want 01,02", got[0].ID, got[1].ID)
	}

	// The empty-table case belongs here too — or its own test.
}
