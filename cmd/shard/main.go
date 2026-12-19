package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"theneon.group/umoja/crdt"
	"theneon.group/umoja/storage"
)

func main() {
	dbPath := flag.String("db", "./shard.db", "path to shard SQLite file")
	base := flag.String("server", "http://localhost:8080", "central server base URL")
	id := flag.String("id", "", "resident ID (required)")
	name := flag.String("name", "", "resident name")
	address := flag.String("address", "", "resident address")
	voter := flag.Bool("voter", false, "registered voter")
	critical := flag.Bool("critical", false, "fail if remote save fails")
	localOnly := flag.Bool("local-only", false, "never send to remote")
	flush := flag.Bool("flush", false, "flush the sync queue before exiting")
	flag.Parse()

	if *id == "" {
		flag.Usage()
		os.Exit(1)
	}

	local, err := storage.NewLocalStore(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer local.Close()

	remote := storage.NewRemoteStore(*base)
	remote.OnMerged = func(id string, merged []byte) {
		// Use Background: the request context may be cancelled by the time
		// the response lands, but we still want the merged bytes persisted
		if err := local.Save(context.Background(),
			&storage.Record{ID: id, Payload: merged}); err != nil {
			log.Printf("warning: failed to write merged doc back: %v", err)
		}
	}

	queue := storage.NewSyncQueue(local, remote)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go queue.Run(ctx)

	router := storage.NewRouter(local, remote, queue, storage.Policy{
		FailureThreshold:   3,
		CooldownPeriod:     30 * time.Second,
		HealthCheckTimeout: 2 * time.Second,
	}, nil)

	doc, err := crdt.NewResidentDoc(*id, *name, *address, *voter)
	if err != nil {
		log.Fatal(err)
	}

	rec := storage.Record{ID: *id, Payload: doc.Bytes()}
	meta := storage.Meta{
		Critical:    *critical,
		ForceRemote: false,
		LocalOnly:   *localOnly,
	}

	if err := router.Save(ctx, rec, meta); err != nil {
		fmt.Fprintf(os.Stderr, "save failed: %v\n", err)
		os.Exit(1)
	}

	if *flush {
		if err := queue.Flush(ctx); err != nil {
			log.Printf("flush failed: %v", err)
		}
	}

	// Report where the record landed
	stored, err := local.Get(ctx, *id)
	if err != nil {
		log.Fatal(err)
	}
	if stored.SyncedAt != nil {
		fmt.Printf("resident %s: saved locally and synced to central\n", *id)
	} else {
		fmt.Printf("resident %s: saved locally, queued for sync\n", *id)
	}
}
