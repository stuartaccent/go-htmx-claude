// Package dbtest runs tests against a real Postgres, built fresh from the
// migrations and the reference seed.
//
// Set APP_TEST_DB to a database URL whose name ends in _test, e.g.
//
//	APP_TEST_DB=postgres://postgres:password@localhost:5432/boilerplate_test?sslmode=disable
//
// The database is dropped and recreated once per test binary, so migrations
// edited in place are always picked up. Without the variable, tests skip.
package dbtest

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"echo.go.dev/pkg/storage/db"
)

const envURL = "APP_TEST_DB"

var (
	once    sync.Once
	pool    *pgxpool.Pool
	initErr error
)

// Pool returns the shared pool for the test database. Writes made through it
// are committed and outlive the test, so clean them up with t.Cleanup.
func Pool(t testing.TB) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv(envURL)
	if dsn == "" {
		t.Skipf("%s not set", envURL)
	}
	once.Do(func() { pool, initErr = setup(context.Background(), dsn) })
	if initErr != nil {
		t.Fatalf("dbtest: %v", initErr)
	}
	return pool
}

// Tx returns a transaction that is rolled back when the test ends.
func Tx(t testing.TB) pgx.Tx {
	t.Helper()
	ctx := context.Background()
	tx, err := Pool(t).Begin(ctx)
	if err != nil {
		t.Fatalf("dbtest: begin: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })
	return tx
}

func setup(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	if err := recreate(ctx, dsn); err != nil {
		return nil, err
	}

	src, err := iofs.New(db.Migrations, "migrations")
	if err != nil {
		return nil, fmt.Errorf("migrations fs: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		return nil, fmt.Errorf("create migrator: %w", err)
	}
	if err = m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return nil, fmt.Errorf("migrate up: %w", err)
	}
	if srcErr, dbErr := m.Close(); srcErr != nil || dbErr != nil {
		return nil, fmt.Errorf("close migrator: %w", errors.Join(srcErr, dbErr))
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", envURL, err)
	}
	// JIT off, as the app's pool has it (db.runtimeParams): a fresh database
	// has no statistics, so the planner's guesses cross jit_above_cost and
	// short queries spend tens of milliseconds compiling.
	cfg.ConnConfig.RuntimeParams["jit"] = "off"
	// Unnamed statements, planned for each run's values, as the app's pool
	// sends them (db.execMode).
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeCacheDescribe
	p, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	// Reference rows only: tests build the business data they need.
	sql, err := fs.ReadFile(db.Seed, "seed/001_reference.sql")
	if err != nil {
		p.Close()
		return nil, fmt.Errorf("read reference seed: %w", err)
	}
	if _, err = p.Exec(ctx, string(sql)); err != nil {
		p.Close()
		return nil, fmt.Errorf("run reference seed: %w", err)
	}
	return p, nil
}

// recreate drops and creates the test database, connecting to the server's
// postgres database to do it.
func recreate(ctx context.Context, dsn string) error {
	u, err := url.Parse(dsn)
	if err != nil {
		return fmt.Errorf("parse %s: %w", envURL, err)
	}
	name := strings.TrimPrefix(u.Path, "/")
	if !strings.HasSuffix(name, "_test") {
		return fmt.Errorf("%s database %q must end in _test: it is dropped on every run", envURL, name)
	}

	admin := *u
	admin.Path = "/postgres"
	conn, err := pgx.Connect(ctx, admin.String())
	if err != nil {
		return fmt.Errorf("connect to postgres database: %w", err)
	}
	defer conn.Close(ctx)

	ident := pgx.Identifier{name}.Sanitize()
	if _, err = conn.Exec(ctx, "drop database if exists "+ident+" with (force)"); err != nil {
		return fmt.Errorf("drop %s: %w", name, err)
	}
	if _, err = conn.Exec(ctx, "create database "+ident); err != nil {
		return fmt.Errorf("create %s: %w", name, err)
	}
	return nil
}
