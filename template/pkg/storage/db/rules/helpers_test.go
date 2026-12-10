package rules_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// try runs one statement in a savepoint, so a rejected write leaves the
// test's transaction usable.
func try(t *testing.T, tx pgx.Tx, sql string, args ...any) error {
	t.Helper()
	ctx := context.Background()
	sp, err := tx.Begin(ctx)
	if err != nil {
		t.Fatalf("savepoint: %v", err)
	}
	_, err = sp.Exec(ctx, sql, args...)
	if err != nil {
		_ = sp.Rollback(ctx)
		return err
	}
	if cerr := sp.Commit(ctx); cerr != nil {
		t.Fatalf("release savepoint: %v", cerr)
	}
	return nil
}

// wantCode fails unless err is a Postgres error with the given SQLSTATE.
func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != code {
		t.Errorf("got %v, want SQLSTATE %s", err, code)
	}
}

// runRules runs each statement in a savepoint and checks its SQLSTATE ("" =
// succeeds).
func runRules(t *testing.T, tx pgx.Tx, args pgx.NamedArgs, tests []ruleCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := try(t, tx, tt.sql, args)
			if tt.code == "" {
				if err != nil {
					t.Errorf("rejected: %v", err)
				}
				return
			}
			wantCode(t, err, tt.code)
		})
	}
}

type ruleCase struct {
	name string
	sql  string
	code string // SQLSTATE, or "" when the statement succeeds
}
