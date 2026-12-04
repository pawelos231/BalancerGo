package storage_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"load-balancer/internal/results/storage"
)

func startAttachedStorageForTest(t *testing.T, databaseURL string) (*storage.Store, func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	store, err := storage.OpenAttached(ctx, databaseURL)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	go store.Run()
	stop := func() {
		done := make(chan struct{})
		go func() {
			cancel()
			store.Close()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(4 * time.Second):
			t.Error("attached storage did not release its writer lease")
		}
	}
	t.Cleanup(stop)
	return store, stop
}

func TestAttachedWritersPreserveBackendAndCLIHistory(t *testing.T) {
	// A ready backend and attached CLI writers share protection against recovery.
	databaseURL := isolatedStorageDatabase(t)
	backend, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, backend, storageReady)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	backendID, err := backend.CreateRun(ctx, resultMetadata("active-backend"))
	if err != nil {
		t.Fatal(err)
	}

	first, _ := startAttachedStorageForTest(t, databaseURL)
	awaitStorageStatus(t, first, storageReady)
	cliID, err := first.CreateRun(ctx, resultMetadata("active-cli"))
	if err != nil {
		t.Fatal(err)
	}
	second, _ := startAttachedStorageForTest(t, databaseURL)
	awaitStorageStatus(t, second, storageReady)

	// Joining writers must never run the backend's process-restart cleanup.
	for _, id := range []int64{backendID, cliID} {
		if _, err := second.GetRun(ctx, id); err != nil {
			t.Fatalf("attached startup deleted active run %d: %v", id, err)
		}
	}
	if backend.Status().State != "ready" || first.Status().State != "ready" {
		t.Fatal("compatible writers prevented each other from staying ready")
	}
}

func TestBackendRecoveryWaitsForActiveAttachedWriter(t *testing.T) {
	// A restarting backend must not recover across a CLI writer that stayed alive.
	databaseURL := isolatedStorageDatabase(t)
	backend, stopBackend := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, backend, storageReady)
	attached, stopAttached := startAttachedStorageForTest(t, databaseURL)
	awaitStorageStatus(t, attached, storageReady)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	id, err := attached.CreateRun(ctx, resultMetadata("still-recording"))
	if err != nil {
		t.Fatal(err)
	}
	stopBackend()

	recovery, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, recovery, func(status storage.Status) bool {
		return status.State == "unavailable" && strings.Contains(status.Message, "writers")
	})
	if _, err := recovery.CreateRun(ctx, resultMetadata("must-wait")); !errors.Is(err, storage.ErrUnavailable) {
		t.Fatalf("recovery admitted a run without a writer lease: %v", err)
	}
	if _, err := attached.GetRun(ctx, id); err != nil {
		t.Fatalf("waiting recovery deleted an active CLI run: %v", err)
	}

	// Only after all writers leave may a new backend clean abandoned history.
	stopAttached()
	awaitStorageStatus(t, recovery, storageReady)
	if _, err := recovery.GetRun(ctx, id); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("abandoned run survived exclusive recovery: %v", err)
	}
}

func TestWriterLeaseReconnectDoesNotRepeatStartupCleanup(t *testing.T) {
	databaseURL := isolatedStorageDatabase(t)
	store, stop := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	connection := storageTestConnection(t, databaseURL)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	id, err := store.CreateRun(ctx, resultMetadata("local-active-run"))
	if err != nil {
		t.Fatal(err)
	}
	pid := storageWriterLeasePID(t, ctx, connection)
	var terminated bool
	if err := connection.QueryRow(ctx, "SELECT pg_terminate_backend($1)", pid).Scan(&terminated); err != nil || !terminated {
		t.Fatalf("terminate writer lease session: %v, %v", terminated, err)
	}

	// A lost lease makes storage unavailable until a fresh protected session exists.
	awaitStorageStatus(t, store, func(status storage.Status) bool { return status.State == "unavailable" })
	awaitStorageStatus(t, store, storageReady)
	if _, err := store.GetRun(ctx, id); err != nil {
		t.Fatalf("lease reconnection cleaned the process's active run: %v", err)
	}
	if replacement := storageWriterLeasePID(t, ctx, connection); replacement == pid {
		t.Fatal("storage reused its terminated writer session")
	}

	// Closing the store must retire the physical session before closing its pool.
	stop()
	var locks int
	if err := connection.QueryRow(ctx, `
		SELECT count(*) FROM pg_locks
		WHERE locktype = 'advisory' AND mode = 'ShareLock' AND granted
		AND database = (SELECT oid FROM pg_database WHERE datname = current_database())
	`).Scan(&locks); err != nil || locks != 0 {
		t.Fatalf("closed store left %d shared session locks: %v", locks, err)
	}
}

func storageWriterLeasePID(t *testing.T, ctx context.Context, connection *pgx.Conn) int32 {
	t.Helper()
	var pid int32
	if err := connection.QueryRow(ctx, `
		SELECT pid FROM pg_locks
		WHERE locktype = 'advisory' AND mode = 'ShareLock' AND granted
		AND database = (SELECT oid FROM pg_database WHERE datname = current_database())
	`).Scan(&pid); err != nil {
		t.Fatalf("find dedicated writer lease session: %v", err)
	}
	return pid
}
