---
name: update
description: >
  Bring go-htmx-claude's template changes made since this project last updated into it: three-way
  merge each changed file, resolve conflicts with the user, regenerate, test and commit. Use when
  the session-start notice says go-htmx-claude has changes, or when asked to update from go-htmx-claude.
argument-hint: "[go-htmx-claude commit, default latest]"
allowed-tools: Bash(${CLAUDE_PLUGIN_ROOT}/scripts/go-htmx-claude *)
---

# Update from go-htmx-claude

The project's `.go-htmx-claude` names the go-htmx-claude commit it last took. An update merges every template change since then into the project's own copies, so the project's changes stay.

1. **Start clean.** The working tree must have nothing uncommitted; if it has, ask the user to commit or stash first. Never stash for them.
2. **See what's coming:** `${CLAUDE_PLUGIN_ROOT}/scripts/go-htmx-claude pending`, and tell the user in a line or two what the changes are before merging.
3. **Merge:** `${CLAUDE_PLUGIN_ROOT}/scripts/go-htmx-claude update $ARGUMENTS`. It prints what it did with each file. Exit 3 means conflicts.
4. **Conflicts** (`<<<<<<< this project` … `>>>>>>> go-htmx-claude new`): read both sides and the go-htmx-claude commit that made the change (`git -C ${GO_HTMX_CLAUDE_DIR:-~/.cache/go-htmx-claude} show <sha>`). Keep the project's own behaviour and take the template's fix. Where it's a real choice, show the user both and ask. `config.toml` keys (`session.key`, `session.enc_key`, `encryption.key`): always keep the project's; taking the template's ends every session and makes its encrypted data unreadable. No markers may remain (`grep -rn '<<<<<<< this project' .`).
5. **Its other notes:**
   - *Template migrations changed:* if this project's databases (staging, live) have already run that migration, the edit does nothing there: put the change in a new migration (`task migrate:add`) and restore the old file. Before go-live, in place is fine.
   - *New template migrations* were numbered after the project's own; check they don't depend on something the project changed.
   - *Kept* and *skipped* files: decide with the user.
   - *Generated:* regenerate rather than merge: `task gen:templ` (any `.templ` changed), `task gen:sqlc` (any `pkg/storage/db/sqlc/*.sql`), `task gen:esbuild` (any `pkg/ui/js`), the Tailwind build (templates or CSS changed), `go mod tidy` (`go.mod` changed; this rebuilds `go.sum`).
6. **Check:** `go build ./...`, `go vet ./...`, `go tool staticcheck ./...`, `task test`. Fix what the merge broke; a test failing because the project changed something the template also changed is a conflict to resolve the same way.
7. **Rules:** a template change to `support/rules/` merges like any file; read the result so the project's rules still read right.
8. **Commit** once the user agrees: everything, `.go-htmx-claude` included, as "chore: go-htmx-claude update to <short sha>", listing the changes taken in the body.

Report: the changes taken, conflicts and how each was settled, anything left for the user.
