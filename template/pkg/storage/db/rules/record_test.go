package rules_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"echo.go.dev/pkg/storage/db"
	"echo.go.dev/pkg/storage/db/dbtest"
)

var (
	// **[DB]** (`name`, ...): the database objects a rule cites.
	dbRuleRef = regexp.MustCompile(`\*\*\[DB\]\*\*\s*\(([^)]*)\)`)
	sqlName   = regexp.MustCompile("`([a-z_][a-z0-9_]*)`")

	// db.Violates(err, "name") / db.ForeignKeyFrom(err, "table") in app code.
	appMatch = regexp.MustCompile(`db\.(Violates|ForeignKeyFrom)\(err, "([a-z0-9_]+)"\)`)
)

// Every constraint, trigger, function, table or index that support/rules/
// names as enforcing a [DB] rule exists once the migrations have run, so a
// rename or a dropped object can't leave the rules record pointing at nothing.
func TestRulesRecordNamesExist(t *testing.T) {
	pool := dbtest.Pool(t)
	ctx := context.Background()

	files, err := filepath.Glob("../../../../support/rules/*.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("find rules files: %v (found %d)", err, len(files))
	}

	for _, file := range files {
		md, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		for _, ref := range dbRuleRef.FindAllSubmatch(md, -1) {
			for _, m := range sqlName.FindAllSubmatch(ref[1], -1) {
				name := string(m[1])
				var exists bool
				if err = pool.QueryRow(ctx, `
					select exists (select 1 from pg_constraint where conname = $1)
					    or exists (select 1 from pg_trigger where tgname = $1 and not tgisinternal)
					    or exists (select 1 from pg_proc p join pg_namespace n on n.oid = p.pronamespace
					               where p.proname = $1 and n.nspname not in ('pg_catalog', 'information_schema'))
					    or exists (select 1 from pg_class c join pg_namespace n on n.oid = c.relnamespace
					               where c.relname = $1 and n.nspname not in ('pg_catalog', 'information_schema'))`,
					name).Scan(&exists); err != nil {
					t.Fatalf("look up %s: %v", name, err)
				}
				if !exists {
					t.Errorf("%s cites `%s` as a [DB] rule, but nothing by that name exists in the database", filepath.Base(file), name)
				}
			}
		}
	}
}

// Every name the app matches a refusal by (db.Violates, db.ForeignKeyFrom)
// exists: a constraint or unique index, a name a trigger raises with
// (constraint = '...'), or for a foreign key the referencing table. A typo
// would otherwise fail silently, the save falling back to "Couldn't save".
func TestAppMatchedNamesExist(t *testing.T) {
	pool := dbtest.Pool(t)
	ctx := context.Background()

	var upSQL strings.Builder
	ups, err := fs.Glob(db.Migrations, "migrations/*.up.sql")
	if err != nil || len(ups) == 0 {
		t.Fatalf("find migrations: %v (found %d)", err, len(ups))
	}
	for _, up := range ups {
		sql, err := fs.ReadFile(db.Migrations, up)
		if err != nil {
			t.Fatalf("read %s: %v", up, err)
		}
		upSQL.Write(sql)
	}
	migrations := strings.ToLower(upSQL.String())

	found := 0
	for _, dir := range []string{"../../../ui", "../../../handlers"} {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, m := range appMatch.FindAllSubmatch(src, -1) {
				found++
				kind, name := string(m[1]), string(m[2])
				var exists bool
				query := `select exists (select 1 from pg_constraint where conname = $1)
				              or exists (select 1 from pg_indexes where indexname = $1)`
				if kind == "ForeignKeyFrom" {
					query = `select exists (select 1 from pg_tables where tablename = $1)`
				}
				if err := pool.QueryRow(ctx, query, name).Scan(&exists); err != nil {
					t.Fatalf("look up %s: %v", name, err)
				}
				if !exists && kind == "Violates" {
					exists = strings.Contains(migrations, "constraint = '"+name+"'")
				}
				if !exists {
					t.Errorf("%s matches db.%s(err, %q), but nothing by that name exists", path, kind, name)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", dir, err)
		}
	}
	if found == 0 {
		t.Fatal("found no db.Violates or db.ForeignKeyFrom calls: has the pattern changed?")
	}
}
