package storage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Session locks use a different key from the transactional migration lock.
const writerLeaseKey int64 = 0x4c425f5752495445

type writerLease struct {
	connection *pgxpool.Conn
	exclusive  bool
}

func acquireWriterLease(ctx context.Context, pool *pgxpool.Pool, exclusive bool) (*writerLease, error) {
	connection, err := pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	lease := &writerLease{connection: connection, exclusive: exclusive}
	query := "SELECT pg_try_advisory_lock_shared($1)"
	if exclusive {
		query = "SELECT pg_try_advisory_lock($1)"
	}
	var acquired bool
	if err := connection.QueryRow(ctx, query, writerLeaseKey).Scan(&acquired); err != nil {
		lease.close()
		return nil, err
	}
	if !acquired {
		lease.close()
		return nil, nil
	}
	return lease, nil
}

func (lease *writerLease) share(ctx context.Context) error {
	if !lease.exclusive {
		return nil
	}
	// Acquire shared first on this same session, leaving no recovery lock gap.
	var acquired bool
	if err := lease.connection.QueryRow(ctx,
		"SELECT pg_try_advisory_lock_shared($1)", writerLeaseKey,
	).Scan(&acquired); err != nil {
		return err
	}
	if !acquired {
		return errors.New("storage: could not retain shared writer lease")
	}
	var unlocked bool
	if err := lease.connection.QueryRow(ctx,
		"SELECT pg_advisory_unlock($1)", writerLeaseKey,
	).Scan(&unlocked); err != nil {
		return err
	}
	if !unlocked {
		return errors.New("storage: exclusive writer lease was not held")
	}
	lease.exclusive = false
	return nil
}

func (lease *writerLease) close() {
	// Returning a live session would leave its advisory locks in the pool.
	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	defer cancel()
	_ = lease.connection.Conn().Close(ctx)
	lease.connection.Release()
}

func (s *Store) releaseWriterLease() {
	if s.lease != nil {
		s.lease.close()
		s.lease = nil
	}
}
