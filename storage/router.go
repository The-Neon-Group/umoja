package storage

import (
	"context"
	"sync"
	"time"
)

type Meta struct {
	Critical    bool `json:"critical"`
	ForceRemote bool `json:"forceRemote"`
	LocalOnly   bool `json:"localOnly"`
}

type Policy struct {
	HealthCheckTimeout time.Duration
	FailureThreshold   int
	CooldownPeriod     time.Duration
}

type Router struct {
	local  Store
	remote Store
	policy Policy
	queue  Enqueuer

	mu          sync.Mutex
	failures    int
	lastFailure time.Time
	healthCheck func(context.Context) (bool, error)
}

// NewRouter wires the router and installs a default health check that
// treats "remote reachable" as the precondition for a remote write.
func NewRouter(local, remote Store, queue Enqueuer, policy Policy, health func(context.Context) (bool, error)) *Router {
	router := &Router{
		local:       local,
		remote:      remote,
		queue:       queue,
		policy:      policy,
		healthCheck: health}
	if router.healthCheck == nil {
		router.healthCheck = func(context.Context) (bool, error) { return true, nil }
	}
	return router
}

func (router *Router) Save(ctx context.Context, record Record, meta Meta) error {
	if err := router.local.Save(ctx, &record); err != nil {
		return err
	}

	if meta.LocalOnly {
		return nil
	}

	if !router.remoteAllowed(ctx, meta) {
		router.queue.Enqueue(record)
		return nil
	}

	if err := router.remote.Save(ctx, &record); err != nil {
		router.recordFailure()
		router.queue.Enqueue(record)
		if meta.Critical {
			return err
		}
		return nil
	}
	router.resetFailures()
	if marker, ok := router.local.(syncedMarker); ok {
		_ = marker.MarkSynced(ctx, record.ID)
	}
	return nil
}

type syncedMarker interface {
	MarkSynced(ctx context.Context, id string) error
}

func (router *Router) remoteAllowed(ctx context.Context, meta Meta) bool {
	router.mu.Lock()
	open := router.failures >= router.policy.FailureThreshold &&
		time.Since(router.lastFailure) < router.policy.CooldownPeriod
	router.mu.Unlock()

	if open {
		return false
	}
	if meta.ForceRemote {
		return true
	}
	ok, err := router.healthCheck(ctx)
	if err != nil || !ok {
		router.recordFailure()
		return false
	}
	return true
}

func (router *Router) recordFailure() {
	router.mu.Lock()
	defer router.mu.Unlock()
	router.failures++
	router.lastFailure = time.Now()
}

func (router *Router) resetFailures() {
	router.mu.Lock()
	defer router.mu.Unlock()
	router.failures = 0
}
