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
