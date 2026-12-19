package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

type RemoteStore struct {
	client *http.Client
	base   string

	// OnMerged, if set, is called after a successful Save with the merged
	// document returned by the central server. Wire this to local.Save to
	// make the shard converge with any changes central had that the shard
	// was missing - this is the "pull" half of the round-trip.
	OnMerged func(id string, merged []byte)
}

func NewRemoteStore(base string) *RemoteStore {
	return &RemoteStore{
		client: &http.Client{Timeout: 10 * time.Second},
		base:   base,
	}
}

func (store *RemoteStore) Save(ctx context.Context, rec *Record) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		store.base+"/sync/resident/"+rec.ID, bytes.NewReader(rec.Payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := store.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("remote save failed: %d %s", resp.StatusCode, body)
	}

	if store.OnMerged != nil {
		merged, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		store.OnMerged(rec.ID, merged)
	}
	return nil
}
