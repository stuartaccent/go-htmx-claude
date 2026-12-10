# Database conventions

Read with the root `CLAUDE.md` (migrations are schema only, seeds, sqlc) and `support/rules/`.

## Migrations

- **Edit in place while a feature is unshipped.** A schema change to work that hasn't reached production goes into its existing migration, not a new `task migrate:add`. A new, unrelated feature still gets its own migration.
  - Migrations are embedded in the binary, so a deploy that rolls back with the old app runs the old down files, and an in-place edit is safe there. It only bites the local DB.
  - **Locally, apply before you edit the down.** Don't edit `up.sql` and `down.sql` and then run `migrate:goto`/`down`: the live schema came from the old up, the edited down no longer matches it, and the replay aborts. Either roll back with the original files first and then edit, or hand-apply the `ALTER`/`DROP` diff with `psql` to match the edited up.
  - If it happens anyway: the failed version rolled back cleanly. Fix `schema_migrations` by hand (`version = <actual>, dirty = false`), hand-apply the diff, then `task migrate:up`.
- **Check for later redefinitions.** A function redefined with `create or replace` in a later migration makes a fix to the first definition do nothing, so grep the migrations for the function name before editing.
- **Every table is audited** (`select audit.audit_table('x');` in its migration), or added to `unaudited` in `rules/platform_test.go` with the reason.
- **`docker exec` piping SQL needs `-i`.** Without it, a heredoc or `< file` silently does nothing and the empty output looks like success. Check the resulting state with a query, not the output.

## Modelling

- **Side effects of a table change:** a cheap one that must be consistent with the write is a plain row-level trigger. An expensive one, or one that mustn't run in the writing transaction, needs a durable job queue in the database (River is a good fit), queued in the same transaction; the template doesn't ship one. Don't add a NOTIFY channel, ticker or goroutine instead.
- **A single config row** is a table with `id smallint primary key default 1 check (id = 1)`, its row seeded in `001_reference.sql` and kept by a delete/truncate guard trigger (see `app_settings`).
