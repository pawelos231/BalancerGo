package storage_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"load-balancer/internal/results/storage"
)

func isolatedStorageDatabase(t *testing.T) string {
	t.Helper()
	adminURL := os.Getenv("LB_TEST_DATABASE_URL")
	if adminURL == "" {
		t.Skip("set LB_TEST_DATABASE_URL to a PostgreSQL URL with permission to create test databases")
	}
	databaseURL, err := url.Parse(adminURL)
	if err != nil || (databaseURL.Scheme != "postgres" && databaseURL.Scheme != "postgresql") {
		t.Fatal("LB_TEST_DATABASE_URL must be a PostgreSQL URL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	defer admin.Close(ctx)
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		t.Fatal(err)
	}
	const prefix = "lb_storage_test_"
	database := prefix + hex.EncodeToString(random[:])
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{database}.Sanitize()); err != nil {
		t.Fatalf("create isolated test database: %v", err)
	}
	t.Cleanup(func() {
		// Drop only the uniquely generated database owned by this test.
		if !strings.HasPrefix(database, prefix) || len(database) != len(prefix)+16 {
			t.Error("refusing to drop a database outside the storage test prefix")
			return
		}
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		connection, err := pgx.Connect(cleanupCtx, adminURL)
		if err != nil {
			t.Errorf("connect for test database cleanup: %v", err)
			return
		}
		defer connection.Close(cleanupCtx)
		if _, err := connection.Exec(cleanupCtx, "DROP DATABASE "+pgx.Identifier{database}.Sanitize()+" WITH (FORCE)"); err != nil {
			t.Errorf("drop isolated test database: %v", err)
		}
	})
	databaseURL.Path = "/" + database
	databaseURL.RawPath = ""

	// pgx applies these query options after the path; keep all work in our test DB.
	query := databaseURL.Query()
	query.Del("dbname")
	query.Del("database")
	databaseURL.RawQuery = query.Encode()
	return databaseURL.String()
}

// Database aliases in an admin URL must not redirect tests into the original DB.
func TestStorageDatabaseIsolationIgnoresQueryDatabaseOverrides(t *testing.T) {
	adminURL := os.Getenv("LB_TEST_DATABASE_URL")
	if adminURL == "" {
		t.Skip("set LB_TEST_DATABASE_URL to test database isolation")
	}
	config, err := pgx.ParseConfig(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	input, err := url.Parse(adminURL)
	if err != nil {
		t.Fatal(err)
	}

	query := input.Query()
	query.Set("dbname", config.Database)
	query.Set("database", config.Database)
	input.RawQuery = query.Encode()
	t.Setenv("LB_TEST_DATABASE_URL", input.String())

	isolatedURL := isolatedStorageDatabase(t)
	isolated, err := pgx.ParseConfig(isolatedURL)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(isolated.Database, "lb_storage_test_") || isolated.Database == config.Database {
		t.Fatal("database query options bypassed test database isolation")
	}
}

func startStorageForTest(t *testing.T, databaseURL string) (*storage.Store, func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	store, err := storage.Open(ctx, databaseURL)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	go store.Run()

	stop := func() {
		// Time the whole shutdown, including Close's wait for the monitor.
		done := make(chan struct{})
		go func() {
			cancel()
			store.Close()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(4 * time.Second):
			t.Error("storage monitor did not stop")
		}
	}
	t.Cleanup(stop)
	return store, stop
}

func awaitStorageStatus(t *testing.T, store *storage.Store, matches func(storage.Status) bool) storage.Status {
	t.Helper()
	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		if status := store.Status(); matches(status) {
			return status
		}
		select {
		case <-deadline.C:
			t.Fatalf("storage did not reach expected status: %+v", store.Status())
		case <-ticker.C:
		}
	}
}

func storageReady(status storage.Status) bool { return status.State == "ready" }

func storageSchemaUnavailable(status storage.Status) bool {
	return status.State == "unavailable" && strings.Contains(status.Message, "schema")
}

func storageTestConnection(t *testing.T, databaseURL string) *pgx.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	connection, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		connection.Close(ctx)
	})
	return connection
}

func TestStorageMigrationReplayPreservesLedger(t *testing.T) {
	// Each test owns its database, including the result tables and migration ledger.
	databaseURL := isolatedStorageDatabase(t)
	store, stop := startStorageForTest(t, databaseURL)
	if status := awaitStorageStatus(t, store, storageReady); status.SchemaVersion != 3 {
		t.Fatalf("schema version = %d, want 3", status.SchemaVersion)
	}
	connection := storageTestConnection(t, databaseURL)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var checksum, appliedAt string
	row := connection.QueryRow(ctx,
		"SELECT checksum, applied_at::text FROM lb_schema_migrations WHERE version = 1",
	)
	if err := row.Scan(&checksum, &appliedAt); err != nil {
		t.Fatal(err)
	}
	if len(checksum) != 64 {
		t.Fatalf("migration checksum length = %d", len(checksum))
	}
	var tableCount int
	row = connection.QueryRow(ctx, `
		SELECT count(*) FROM information_schema.tables
		WHERE table_schema = 'public' AND table_type = 'BASE TABLE'
	`)
	if err := row.Scan(&tableCount); err != nil {
		t.Fatal(err)
	}
	if tableCount != 5 {
		t.Fatalf("created %d application tables; want four result tables and the migration ledger", tableCount)
	}

	// Restarting storage must verify existing migrations without rewriting them.
	stop()
	reopened, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, reopened, storageReady)
	var replayedChecksum, replayedAt string
	row = connection.QueryRow(ctx,
		"SELECT checksum, applied_at::text FROM lb_schema_migrations WHERE version = 1",
	)
	if err := row.Scan(&replayedChecksum, &replayedAt); err != nil {
		t.Fatal(err)
	}
	if replayedChecksum != checksum || replayedAt != appliedAt {
		t.Fatal("restarting storage rewrote an applied migration")
	}
}

func TestStorageFailedMigrationDoesNotBecomeReady(t *testing.T) {
	// A read-only session can ping successfully but cannot create the ledger.
	databaseURL := isolatedStorageDatabase(t)
	readOnlyURL, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	query := readOnlyURL.Query()
	query.Set("default_transaction_read_only", "on")
	readOnlyURL.RawQuery = query.Encode()
	store, stop := startStorageForTest(t, readOnlyURL.String())
	if status := awaitStorageStatus(t, store, storageSchemaUnavailable); status.SchemaVersion != 0 {
		t.Fatalf("failed migration exposed schema version %d", status.SchemaVersion)
	}
	connection := storageTestConnection(t, databaseURL)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var ledgerExists bool
	if err := connection.QueryRow(ctx, "SELECT to_regclass('lb_schema_migrations') IS NOT NULL").Scan(&ledgerExists); err != nil {
		t.Fatal(err)
	}
	if ledgerExists {
		t.Fatal("failed initial migration left a migration ledger behind")
	}

	// A corrected connection can initialize the same untouched database.
	stop()
	recovered, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, recovered, storageReady)
}

func TestStorageIncompatibleLedgerBecomesUnavailableAndRecovers(t *testing.T) {
	// Start from an initialized database, then simulate incompatible migration history.
	databaseURL := isolatedStorageDatabase(t)
	store, _ := startStorageForTest(t, databaseURL)
	awaitStorageStatus(t, store, storageReady)
	connection := storageTestConnection(t, databaseURL)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var checksum string
	if err := connection.QueryRow(ctx, "SELECT checksum FROM lb_schema_migrations WHERE version = 1").Scan(&checksum); err != nil {
		t.Fatal(err)
	}
	if _, err := connection.Exec(ctx, "UPDATE lb_schema_migrations SET checksum = 'incompatible' WHERE version = 1"); err != nil {
		t.Fatal(err)
	}

	// A successful ping must never hide schema incompatibility; retry after repair.
	awaitStorageStatus(t, store, storageSchemaUnavailable)
	if _, err := connection.Exec(ctx, "UPDATE lb_schema_migrations SET checksum = $1 WHERE version = 1", checksum); err != nil {
		t.Fatal(err)
	}
	awaitStorageStatus(t, store, storageReady)
}
