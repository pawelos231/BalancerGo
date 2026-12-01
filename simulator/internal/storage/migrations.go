package storage

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"io/fs"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

type migration struct {
	name     string
	script   string
	checksum string
	version  int
}

func loadMigrations() ([]migration, error) {
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return nil, err
	}

	migrations := make([]migration, 0, len(entries))
	for _, entry := range entries {
		fileName := entry.Name()
		prefix, _, named := strings.Cut(fileName, "_")
		version, err := strconv.Atoi(prefix)

		// Numbered SQL files must follow one another without gaps.
		validFile := named && !entry.IsDir() && strings.HasSuffix(fileName, ".sql")
		validVersion := err == nil && version == len(migrations)+1
		if !validFile || !validVersion {
			return nil, errors.New("migration versions must be consecutive and start at one")
		}

		contents, err := migrationFiles.ReadFile("migrations/" + fileName)
		if err != nil {
			return nil, err
		}
		// Git may check out SQL with CRLF on Windows; preserve the same checksum.
		script := strings.ReplaceAll(string(contents), "\r\n", "\n")
		if strings.TrimSpace(script) == "" {
			return nil, errors.New("migration script is empty")
		}

		checksum := sha256.Sum256([]byte(script))
		migrations = append(migrations, migration{
			version:  version,
			name:     fileName,
			script:   script,
			checksum: hex.EncodeToString(checksum[:]),
		})
	}

	if len(migrations) == 0 {
		return nil, errors.New("no migrations found")
	}
	return migrations, nil
}

func migrate(ctx context.Context, pool *pgxpool.Pool, migrations []migration) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	// Serialize schema checks and changes across application instances in this DB.
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(0x4c425f534348454d)); err != nil {
		return 0, err
	}
	var exists bool
	if err := tx.QueryRow(ctx, "SELECT to_regclass('lb_schema_migrations') IS NOT NULL").Scan(&exists); err != nil {
		return 0, err
	}
	if !exists {
		// The first script creates the ledger, so it runs before ledger queries.
		if err := applyMigration(ctx, tx, migrations[0]); err != nil {
			return 0, err
		}
	}

	// Verify the applied scripts before adding any later migrations.
	rows, err := tx.Query(ctx,
		"SELECT version, name, checksum FROM lb_schema_migrations ORDER BY version",
	)
	if err != nil {
		return 0, err
	}
	applied := 0
	for rows.Next() {
		var version int
		var name, checksum string
		if err := rows.Scan(&version, &name, &checksum); err != nil {
			rows.Close()
			return 0, err
		}
		validVersion := version == applied+1 && version <= len(migrations)
		if !validVersion {
			rows.Close()
			return 0, errors.New("database migration ledger has an unsupported version")
		}

		expected := migrations[version-1]
		if name != expected.name || checksum != expected.checksum {
			rows.Close()
			return 0, errors.New("database migration ledger is incompatible with this application")
		}
		applied++
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if applied == 0 {
		return 0, errors.New("database migration ledger is missing its initial version")
	}

	for _, migration := range migrations[applied:] {
		if err := applyMigration(ctx, tx, migration); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(migrations), nil
}

func applyMigration(ctx context.Context, tx pgx.Tx, migration migration) error {
	if _, err := tx.Exec(ctx, migration.script); err != nil {
		return err
	}
	_, err := tx.Exec(ctx,
		"INSERT INTO lb_schema_migrations (version, name, checksum) VALUES ($1, $2, $3)",
		migration.version,
		migration.name,
		migration.checksum,
	)
	return err
}
