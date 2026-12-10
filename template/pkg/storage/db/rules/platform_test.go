package rules_test

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"echo.go.dev/pkg/storage/db/dbtest"
)

// Every table is audited: audit.audit_table(...) in its migration, or a
// place on this list.
var unaudited = []string{
	"schema_migrations", // golang-migrate's own bookkeeping
}

func TestAuditCoverage(t *testing.T) {
	tx := dbtest.Tx(t)
	ctx := context.Background()

	rows, err := tx.Query(ctx, `
		select c.relname from pg_class c
		join pg_namespace n on n.oid = c.relnamespace
		where n.nspname = 'public' and c.relkind in ('r', 'p')
		  and not exists (
		      select 1 from pg_trigger tg join pg_proc p on p.oid = tg.tgfoid
		      where tg.tgrelid = c.oid and p.proname = 'if_modified_func')
		order by 1`)
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	want := slices.Sorted(slices.Values(unaudited))
	if !slices.Equal(got, want) {
		t.Errorf("unaudited tables = %v, want %v", got, want)
	}

	// And the trigger records what changed.
	if _, err = tx.Exec(ctx, `update app_settings set site_name = 'renamed'`); err != nil {
		t.Fatalf("update app settings: %v", err)
	}
	var changed string
	if err = tx.QueryRow(ctx, `select changed_fields -> 'site_name' from audit.logged_actions
		where table_name = 'app_settings' and action = 'U'
		order by event_id desc limit 1`).Scan(&changed); err != nil {
		t.Fatalf("read audit: %v", err)
	}
	if changed != "renamed" {
		t.Errorf("audited site name change = %q, want renamed", changed)
	}
}

// Users are made inactive, never deleted: no foreign key to auth_user
// cascades or sets null, so a delete can't lose what they did.
func TestUserReferencesBlockDelete(t *testing.T) {
	tx := dbtest.Tx(t)
	rows, err := tx.Query(context.Background(), `
		select conrelid::regclass || '.' || conname from pg_constraint
		where contype = 'f' and confrelid = 'auth_user'::regclass
		  and confdeltype not in ('r', 'a')
		order by 1`)
	if err != nil {
		t.Fatalf("list foreign keys: %v", err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("list foreign keys: %v", err)
	}
	if len(got) > 0 {
		t.Errorf("foreign keys to auth_user that don't block a delete: %v", got)
	}
}

// Codes and names that mix numbers and text sort naturally with the numeric
// collation (a column declared collate numeric).
func TestNaturalSort(t *testing.T) {
	tx := dbtest.Tx(t)
	rows, err := tx.Query(context.Background(), `
		select v from unnest(array['T6001', 'T700', 'T24/410', 'T24/415', 'T100']) v
		order by v collate numeric`)
	if err != nil {
		t.Fatalf("sort: %v", err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("sort: %v", err)
	}
	if want := []string{"T24/410", "T24/415", "T100", "T700", "T6001"}; !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

// One user per email whatever its case, names aren't blank, and the audit
// log never keeps a password hash or logs a password change alone.
func TestUsers(t *testing.T) {
	tx := dbtest.Tx(t)
	ctx := context.Background()
	insert := `insert into auth_user (name, email, password_hash) values ($1, $2, 'hash-1')`

	if err := try(t, tx, insert, "Ann Lee", "ann@example.com"); err != nil {
		t.Fatalf("insert: %v", err)
	}
	wantCode(t, try(t, tx, insert, "Ann Again", "ANN@Example.com"), "23505")
	wantCode(t, try(t, tx, insert, "", "blank@example.com"), "23514")
	wantCode(t, try(t, tx, insert, " Ann", "padded@example.com"), "23514")

	if err := try(t, tx, `update auth_user set password_hash = 'hash-2', password_changed_at = clock_timestamp()
		where email = 'ann@example.com'`); err != nil {
		t.Fatalf("change password: %v", err)
	}
	var inserts int
	if err := tx.QueryRow(ctx, `select count(*) from audit.logged_actions
		where table_name = 'auth_user' and action = 'I' and row_data -> 'email' = 'ann@example.com'`).Scan(&inserts); err != nil {
		t.Fatalf("read audit: %v", err)
	}
	if inserts != 1 {
		t.Fatalf("audit rows for adding Ann = %d, want 1", inserts)
	}
	var logged int
	if err := tx.QueryRow(ctx, `
		select count(*) from audit.logged_actions
		where table_name = 'auth_user'
		  and row_data -> 'email' = 'ann@example.com'
		  and (row_data ? 'password_hash' or changed_fields ? 'password_hash' or action = 'U')`).Scan(&logged); err != nil {
		t.Fatalf("read audit: %v", err)
	}
	if logged != 0 {
		t.Errorf("audit rows with a password hash, or for a password-only change = %d, want 0", logged)
	}
}
