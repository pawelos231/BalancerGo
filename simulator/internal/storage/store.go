// Package storage owns the PostgreSQL pool and schema readiness outside simulations.
package storage

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	checkInterval = 2 * time.Second
	checkTimeout  = 3 * time.Second
)

// Status is a detached snapshot without connection details or driver errors.
type Status struct {
	State         string
	SchemaVersion int
	Message       string
}

// Store owns one pool and one readiness monitor. Run may be called once.
type Store struct {
	pool           *pgxpool.Pool
	migrations     []migration
	ctx            context.Context
	cancel         context.CancelFunc
	done           chan struct{}
	closeOnce      sync.Once
	startupCleaned bool // Cleanup runs once before the first ready state, never during an active run.

	mu      sync.RWMutex
	status  Status
	started bool
	closed  bool
}

// Open configures a bounded pool without waiting for a database connection.
// An empty URL disables storage; invalid configuration returns a sanitized error.
func Open(ctx context.Context, databaseURL string) (*Store, error) {
	store := &Store{done: make(chan struct{})}
	store.ctx, store.cancel = context.WithCancel(ctx)
	if strings.TrimSpace(databaseURL) == "" {
		store.status = Status{State: "disabled", Message: "Database storage is not configured."}
		return store, nil
	}
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		store.cancel()
		return nil, errors.New("storage: invalid database URL")
	}
	config.MaxConns = 4
	config.MinConns = 0
	config.MaxConnIdleTime = 5 * time.Minute
	config.MaxConnLifetime = 30 * time.Minute
	config.ConnConfig.ConnectTimeout = checkTimeout
	store.migrations, err = loadMigrations()
	if err != nil {
		store.cancel()
		return nil, errors.New("storage: invalid embedded migrations")
	}
	store.pool, err = pgxpool.NewWithConfig(store.ctx, config)
	if err != nil {
		store.cancel()
		return nil, errors.New("storage: could not configure database pool")
	}
	store.status = Status{State: "unavailable", Message: "Database connection has not been checked."}
	return store, nil
}

// Run checks connectivity and migrations immediately, then retries until canceled.
// Database failures update Status and never stop an interactive simulation.
func (s *Store) Run() {
	s.mu.Lock()
	if s.started || s.closed {
		s.mu.Unlock()
		return
	}
	s.started = true
	s.mu.Unlock()
	defer close(s.done)

	if s.pool == nil {
		<-s.ctx.Done()
		return
	}
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()
	for {
		if s.ctx.Err() != nil {
			return
		}
		s.check(s.ctx)
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Store) check(ctx context.Context) {
	checkCtx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	if err := s.pool.Ping(checkCtx); err != nil {
		s.setStatus(Status{State: "unavailable", Message: "Database connection is unavailable."})
		return
	}
	version, err := migrate(checkCtx, s.pool, s.migrations)
	if err != nil {
		s.setStatus(Status{State: "unavailable", Message: "Database schema initialization is unavailable."})
		return
	}
	if !s.startupCleaned {
		if _, err := s.CleanupIncomplete(checkCtx); err != nil {
			s.setStatus(Status{State: "unavailable", Message: "Incomplete result cleanup is unavailable."})
			return
		}
		s.startupCleaned = true
	}
	if ctx.Err() == nil {
		s.setStatus(Status{State: "ready", SchemaVersion: version, Message: "Database storage is ready."})
	}
}

// Status reads cached state; it never performs network I/O.
func (s *Store) Status() Status {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.status
}

func (s *Store) setStatus(status Status) {
	s.mu.Lock()
	s.status = status
	s.mu.Unlock()
}

// Close cancels and joins the monitor before closing its pool. It is idempotent.
func (s *Store) Close() {
	s.closeOnce.Do(func() {
		s.mu.Lock()
		s.closed = true
		started := s.started
		s.cancel()
		s.mu.Unlock()
		if started {
			<-s.done
		}
		if s.pool != nil {
			s.pool.Close()
			s.setStatus(Status{State: "unavailable", Message: "Database storage is closed."})
		}
	})
}
