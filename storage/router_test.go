package storage

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeStore struct {
	saves int
	err   error
}

func (s *fakeStore) Save(ctx context.Context, r *Record) error {
	s.saves++
	return s.err
}

type fakeQueue struct{ enqueued []Record }

func (q *fakeQueue) Enqueue(r Record) {
	q.enqueued = append(q.enqueued, r)
}

func newTestRouter(local, remote Store, queue Enqueuer, healthy bool) *Router {
	return NewRouter(local, remote, queue,
		Policy{
			FailureThreshold: 3,
			CooldownPeriod:   time.Minute},
		func(context.Context) (bool, error) { return healthy, nil },
	)
}

func TestRouterSavePolicy(t *testing.T) {
	tests := []struct {
		name        string
		meta        Meta
		remoteFails bool
		wantLocal   bool
		wantRemote  bool
		wantQueued  bool
		wantErr     bool
	}{
		{
			name:       "local-only never goes remote",
			meta:       Meta{LocalOnly: true},
			wantLocal:  true,
			wantRemote: false,
			wantQueued: false,
		},
		{
			name:        "non-critical remote failure swallows error",
			meta:        Meta{Critical: false},
			remoteFails: true,
			wantLocal:   true,
			wantRemote:  true,
			wantQueued:  true,
			wantErr:     false,
		},
		{
			name:        "critical remote failure returns error",
			meta:        Meta{Critical: true},
			remoteFails: true,
			wantLocal:   true,
			wantRemote:  true,
			wantQueued:  true,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			local := &fakeStore{}
			remote := &fakeStore{}
			if tt.remoteFails {
				remote.err = errors.New("remote down")
			}
			queue := &fakeQueue{}
			router := newTestRouter(local, remote, queue, true)

			err := router.Save(context.Background(), Record{ID: "1", Payload: []byte("x")}, tt.meta)
			if (err != nil) != tt.wantErr {
				t.Errorf("Save() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got := local.saves > 0; got != tt.wantLocal {
				t.Errorf("local saves = %v, wantLocal %v", got, tt.wantLocal)
			}
			if got := remote.saves > 0; got != tt.wantRemote {
				t.Errorf("remote saves = %v, wantRemote %v", got, tt.wantRemote)
			}
			if got := len(queue.enqueued) > 0; got != tt.wantQueued {
				t.Errorf("queued = %v, want %v", got, tt.wantQueued)
			}
		})
	}
}
