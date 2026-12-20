package storage_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"theneon.group/umoja/crdt"
	"theneon.group/umoja/crdtsync"
	"theneon.group/umoja/storage"
)

func TestShardOfflineThenReconnect(t *testing.T) {
	// --- central side ---
	var up atomic.Bool
	up.Store(true)

	centralStore, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "central.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer centralStore.Close()
	centralSync := crdtsync.New(centralStore)

	mux := http.NewServeMux()
	mux.HandleFunc("/sync/resident/", func(writer http.ResponseWriter, request *http.Request) {
		fmt.Printf("[handler] path=%q up=%v\n", request.URL.Path, up.Load())
		if !up.Load() {
			http.Error(writer, "down", http.StatusServiceUnavailable)
			return
		}
		id := strings.TrimPrefix(request.URL.Path, "/sync/resident/")
		body, _ := io.ReadAll(request.Body)
		fmt.Printf("[handler] id=%q bodyLen=%d\n", id, len(body))

		record, err := centralSync.Merge(request.Context(), id, body)
		fmt.Printf("[handler] merge err=%v recLen=%d\n", err, len(record.Payload))
		if err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
		writer.Header().Set("Content-Type", "application/octet-stream")
		writer.Write(record.Payload)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	// --- shard side ---
	shardStore, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "shard.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer shardStore.Close()

	remote := storage.NewRemoteStore(server.URL)
	remote.OnMerged = func(id string, merged []byte) {
		shardStore.Save(context.Background(), &storage.Record{ID: id, Payload: merged})
	}
	queue := storage.NewSyncQueue(shardStore, remote)

	ctx := context.Background()
	// NOTE: queue.Run is deliberately NOT started; queueu.Flush is explicitly
	// called so the test is deterministic - a background ticker waking mid-assertion
	// would make this flakey

	router := storage.NewRouter(shardStore, remote, queue, storage.Policy{
		FailureThreshold: 3,
		CooldownPeriod:   50 * time.Millisecond,
	}, nil)

	// --- 1. go offline ---
	up.Store(false)

	// --- 2. shard saves while offline ---
	doc, err := crdt.NewResidentDoc("01", "Ricki Lake", "old address", true)

	if err != nil {
		t.Fatal(err)
	}
	record := storage.Record{ID: "01", Payload: doc.Bytes()}
	if err := router.Save(ctx, record, storage.Meta{}); err != nil {
		t.Fatalf("offline save must succeed: %v", err)
	}

	// --- 3. local persisted, not synced ---
	stored, err := shardStore.Get(ctx, "01")
	if err != nil {
		t.Fatalf("shard missing record: %v", err)
	}
	if stored.SyncedAt != nil {
		t.Errorf("synced_at should be nil offline, got %v", stored.SyncedAt)
	}

	// --- 4. central does not have it ---
	if _, err := centralStore.Get(ctx, "01"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("central should not have record yet, err = %v", err)
	}

	// --- 5. go online, flush the queue ---
	up.Store(true)
	if err := queue.Flush(ctx); err != nil {
		t.Fatalf("flush: %v", err)
	}

	// --- 6. now synced ---
	stored, _ = shardStore.Get(ctx, "01")
	if stored.SyncedAt == nil {
		t.Errorf("synced_at should be set after successful sync")
	}

	// --- 7. central now has it ---
	centralRecord, err := centralStore.Get(ctx, "01")
	if err != nil {
		t.Fatalf("central missing record after sync: %v", err)
	}
	centralDoc, err := crdt.LoadResidentDoc(centralRecord.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if addr, _ := centralDoc.Get("address"); addr != "old address" {
		t.Errorf("central address = %v, want old address", addr)
	}
}

func TestShardConvergesAfterPush(t *testing.T) {
	// Central has {voter: true}. Shard loads it, edits address,
	// pushes. Central merges. ONMerged writes merged bytes back
	// to shard. Both sides agree
	// --- central side ---
	centralStore, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "central.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer centralStore.Close()
	centralSync := crdtsync.New(centralStore)

	mux := http.NewServeMux()
	mux.HandleFunc("/sync/resident/", func(writer http.ResponseWriter, request *http.Request) {
		id := strings.TrimPrefix(request.URL.Path, "/sync/resident/")
		body, _ := io.ReadAll(request.Body)
		record, err := centralSync.Merge(request.Context(), id, body)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
		writer.Header().Set("Content-Type", "application/octet-stream")
		writer.Write(record.Payload)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	// --- 1. seed central with the base document ---
	base, err := crdt.NewResidentDoc("01", "Amy Whinehouse", "old address", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := centralSync.Merge(context.Background(), "01", base.Bytes()); err != nil {
		t.Fatal(err)
	}

	// --- 2. central receives a concurrent change from another shard ---
	// This is what makes the test meaningful: the test shard has NOT seen
	// this voter-false change and will only learn it via the push response
	otherShard, err := base.Fork()
	if err != nil {
		t.Fatal(err)
	}
	if err := otherShard.Set("registeredVoter", false); err != nil {
		t.Fatal(err)
	}
	if _, err := centralSync.Merge(context.Background(), "01", otherShard.Bytes()); err != nil {
		t.Fatal(err)
	}

	// --- 3. test shard: has base, hasn't seen voter=false ---
	shardStore, err := storage.NewLocalStore(filepath.Join(t.TempDir(), "shard.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer shardStore.Close()
	if err := shardStore.Save(context.Background(),
		&storage.Record{ID: "01", Payload: base.Bytes()}); err != nil {
		t.Fatal(err)
	}

	remote := storage.NewRemoteStore(server.URL)
	var onMergedCalled bool
	remote.OnMerged = func(id string, merged []byte) {
		onMergedCalled = true
		if err := shardStore.Save(context.Background(),
			&storage.Record{ID: id, Payload: merged}); err != nil {
			t.Errorf("OnMerged save: %v", err)
		}
	}
	queue := storage.NewSyncQueue(shardStore, remote)
	router := storage.NewRouter(shardStore, remote, queue, storage.Policy{
		FailureThreshold: 3,
		CooldownPeriod:   50 * time.Millisecond,
	}, nil)

	// --- 4. shard makes its own concurrent edit: address changed ---
	localDoc, err := crdt.LoadResidentDoc(base.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if err := localDoc.Set("address", "new address"); err != nil {
		t.Fatal(err)
	}

	// --- 5. shard pushes via Router (exercises the full local-first path) ---
	record := storage.Record{ID: "01", Payload: localDoc.Bytes()}
	if err := router.Save(context.Background(), record, storage.Meta{}); err != nil {
		t.Fatalf("router save: %v", err)
	}
	if !onMergedCalled {
		t.Fatal("OnMerged was not called")
	}

	// --- 6. shard's local doc must now have BOTH changes
	stored, err := shardStore.Get(context.Background(), "01")
	if err != nil {
		t.Fatal(err)
	}
	merged, err := crdt.LoadResidentDoc(stored.Payload)
	if err != nil {
		t.Fatal(err)
	}
	address, _ := merged.Get("address")
	voter, _ := merged.Get("registeredVoter")

	if address != "new address" {
		t.Errorf("shard address = %v, want new address", address)
	}
	if voter != false {
		t.Errorf("shard voter = %v, want false (must be learned via push response)", voter)
	}

	// --- 7. sanity: central also has both ---
	centralRecord, err := centralStore.Get(context.Background(), "01")
	if err != nil {
		t.Fatal(err)
	}
	centralDoc, err := crdt.LoadResidentDoc(centralRecord.Payload)
	if err != nil {
		t.Fatal(err)
	}
	cAddress, _ := centralDoc.Get("address")
	cVoter, _ := centralDoc.Get("registeredVoter")
	if cAddress != "new address" {
		t.Errorf("central address = %v, want new address", cAddress)
	}
	if cVoter != false {
		t.Errorf("central voter = %v, want false", cVoter)
	}
}
