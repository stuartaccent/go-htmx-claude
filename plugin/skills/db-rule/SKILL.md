---
name: db-rule
description: >
  Add, change or remove a business rule enforced in the database (a constraint, trigger or
  function) together with everything that must change with it in the same commit: the
  migration, the support/rules/ entry, a test that tries to break it, app error matching and
  the import notes. Use for any [DB] rule work, or when moving an [App] rule into the database.
---

# DB rule

A rule touches up to six places, and they must all change in the same commit. Work through them in order and report which ones applied. `support/rules/README.md` and `pkg/storage/db/CLAUDE.md` are the source; read them if they aren't in context.

## 0. Read first

- The area's `support/rules/<area>.md`: what the rule says today, its tag, and anything near it.
- `.claude/stack.md` → **DB rules**: any extra record this project keeps (e.g. a list of forced breakages) and what to do with it.

## 1. Migration

- **Until the system goes live,** change a function, trigger or constraint in the migration that created it; a later migration never redefines it. A new feature gets `task migrate:add SEQ="name"`, holding only what's new. Nothing new goes in `000001`/`000002`; shared functions go in `000003_common`.
- **Grep for later redefinitions** of any function you touch (`git grep -n "function_name" pkg/storage/db/migrations`). A later `create or replace` wins.
- A trigger the app will match raises with an errcode and `using constraint = '<name>'`, so there's a name to match.
- A bound read from a settings table is a trigger reading it `for share`, never a CHECK, paired with a `check_*_settings_in_use` trigger on the settings table.
- **Apply locally before editing the down.** Hand-apply the diff with `docker exec -i ... psql` (the `-i` matters), or roll back with the original files first. Keep the down only dropping what the up made.
- Schema only: no `INSERT`/`UPDATE` of rows.

## 2. The rules record

- Add or change the bullet in `support/rules/<area>.md`, tagged `**[DB]** (\`object_name\`, ...)`. Every name in the brackets must exist after migrating: `TestRulesRecordNamesExist` checks it.
- Closing a gap: remove it from the **Known gaps** list in `support/rules/README.md`.

## 3. The test that breaks it

- In `pkg/storage/db/rules/<area>_test.go` (one test file per rules file). Reuse the package's `mk*` fixtures (`helpers_test.go` and the other test files) before writing raw inserts, and add an `mkX` fixture to `helpers_test.go` once a second test needs the same row. Table cases with `runRules(t, tx, args, []ruleCase{...})`; one-offs with `try` + `wantCode`/`wantRejected`. Use `dbtest.Tx(t)` unless it must commit.
- **Attack it from the side:** an update as well as an insert, the other end of the link, a lookup row changed later, a cascade, a value set directly in SQL.
- **Check the test fails without the change** (comment out the trigger or constraint, rerun). A test that passes either way proves nothing.
- `task test -- -run <TestName> -v`. Never two `task test`s at once.

## 4. The app

- Where a fragment saves the data, match the refusal by name, `db.Violates(err, "name")` or `db.ForeignKeyFrom(err, "table")`, and give a message saying why, as a field error or the dialog's toast. Not logged. `TestAppMatchedNamesExist` checks the name exists.
- If the rule replaces an [App] check, remove the Go check unless it's still wanted for a friendlier message before the write.
- A query whose result changes: edit `pkg/storage/db/sqlc/*.sql`, then `task gen:sqlc`.

## 5. The import

- The rule stays **[App]** only: add it to `support/rules/import.md` (the import bypasses the app).
- A new **[DB]** rule that imported or old data may break: check the import source named under **Imports** in `.claude/stack.md` (if any), and say in `import.md` what an import must check or fix first.
- A rule that was [App] and is now [DB]: remove its `import.md` line.

## 6. Finish

- `task test` (whole suite), `go build ./...`, `go vet ./...`, `go tool staticcheck ./...`.
- Dev DB: apply the migration diff to it by hand, or say it's still to do. Leave it alone while the user is reloading it.
- Report: the rule as now worded, each of the places above and whether it changed, and that the test was seen to fail without the change.
- Don't commit; show the change and wait for the go-ahead.
