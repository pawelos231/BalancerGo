package storage_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"load-balancer/internal/results/storage"
)

func TestStorageWithoutDatabaseIsDisabledAndDetached(t *testing.T) {
	// No database configuration is required to create or stop the store.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store, err := storage.Open(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	status := store.Status()
	if status.State != "disabled" || status.SchemaVersion != 0 || status.Message == "" {
		t.Fatalf("disabled status = %+v", status)
	}

	// Published status values must not allow callers to mutate the store.
	status.State = "ready"
	if store.Status().State != "disabled" {
		t.Fatal("modifying a snapshot changed storage state")
	}

	done := make(chan struct{})
	go func() {
		store.Run()
		close(done)
	}()
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("disabled monitor did not stop on cancellation")
	}
}

func TestStorageInvalidURLDoesNotExposeCredentials(t *testing.T) {
	const secret = "private-database-password"

	store, err := storage.Open(context.Background(), "postgres://alice:"+secret+"@localhost:invalid/database")
	if err == nil {
		store.Close()
		t.Fatal("invalid database URL was accepted")
	}

	// Configuration diagnostics must not repeat any part of the supplied URL.
	if store != nil || err.Error() != "storage: invalid database URL" || strings.Contains(err.Error(), secret) {
		t.Fatalf("unexpected sanitized configuration error: %v", err)
	}
}

func TestStorageConfiguredPoolStartsUnavailableAndClosesWithoutRunning(t *testing.T) {
	// Creating a configured pool must not require a running PostgreSQL server.
	store, err := storage.Open(context.Background(), "postgres://example:unused@127.0.0.1:1/database?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	if status := store.Status(); status.State != "unavailable" || status.SchemaVersion != 0 {
		t.Fatalf("initial status = %+v", status)
	}

	store.Close()
	store.Close()

	// Closing before Run must prevent it from starting a monitor afterwards.
	done := make(chan struct{})
	go func() {
		store.Run()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("closed storage started a monitor")
	}
}
