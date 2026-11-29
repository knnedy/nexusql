package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/knnedy/nexusql/internal/db"
)

type provider struct {
	pool *pgxpool.Pool
}

func init() {
	db.Register(db.ProviderKindPostgres, func(ctx context.Context, uri string, opts db.Options) (db.Provider, error) {
		if opts.CreateFile {
			return nil, db.ErrCannotCreate
		}
		return Connect(ctx, uri) // no local files to confine
	})
	db.RegisterExporter(db.ProviderKindPostgres, exporter{})
}

// Connect opens a pooled connection to a PostgreSQL database and returns
// a db.Provider implementation backed by it.
func Connect(ctx context.Context, uri string) (db.Provider, error) {
	cfg, err := pgxpool.ParseConfig(uri)
	if err != nil {
		return nil, fmt.Errorf("invalid connection URI: %w", err)
	}

	cfg.MaxConns = 5
	cfg.MinConns = 1
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.ConnConfig.ConnectTimeout = 10 * time.Second
	// The pool dials in the background and ignores ctx, so the dial itself
	// must carry the caller's deadline.
	if deadline, ok := ctx.Deadline(); ok {
		cfg.ConnConfig.ConnectTimeout = max(time.Until(deadline), time.Millisecond)
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, &db.ConnectError{Reason: connectReason(err), Err: fmt.Errorf("database unreachable: %w", err)}
	}

	return &provider{pool: pool}, nil
}

func (p *provider) Kind() db.ProviderKind {
	return db.ProviderKindPostgres
}

func (p *provider) Close() {
	if p.pool != nil {
		p.pool.Close()
	}
}

// connectReason reads Postgres's refusal codes, then the shared network failures.
func connectReason(err error) db.ConnectReason {
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		switch pe.Code {
		case "28P01", "28000": // invalid_password, invalid_authorization_specification
			return db.ReasonAuth
		case "3D000": // invalid_catalog_name
			return db.ReasonNoDatabase
		}
	}
	return db.NetReason(err)
}
