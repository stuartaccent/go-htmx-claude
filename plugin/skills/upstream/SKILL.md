---
name: upstream
description: >
  Carry a fix or improvement made in this project into go-htmx-claude's template, so every other
  project gets it through /go-htmx-claude:update. Use when a change here is to shared code (fragment,
  middleware, components, errors, hooks, conventions) rather than this app's own
  features, or when asked to upstream, share or port a change to go-htmx-claude.
argument-hint: "[commit or files]"
---

# Upstream to go-htmx-claude

Shared fixes are made once, in go-htmx-claude, then every project takes them with `/go-htmx-claude:update`. This skill carries one from here.

1. **What:** the commit(s) or files in `$ARGUMENTS`, or ask. Only the shared part goes: strip anything that names this app's tables, routes, permissions, wording or features. If the fix only makes sense with this app's features, say so and stop.
2. **Where:** go-htmx-claude's working checkout, `$GO_HTMX_CLAUDE_DIR`, else ask for its path (`~/.cache/go-htmx-claude` is a cache, not for editing). Check it's on `main`, clean and pulled.
3. **Apply:** `git show <commit> -- <paths> | git -C <go-htmx-claude> apply --directory=template --reject` (or edit by hand), then remove this app's specifics. A path the template doesn't have means the change sits in app code: carry it by hand into the matching template file, or stop.
4. **Keep the template whole:** update its `CLAUDE.md`, `pkg/ui/CLAUDE.md`, `support/rules/` and the plugin's skills where the change affects them. Shared files must not gain per-app lists (nouns, events, permissions).
5. **Check in the template:** `cd template && go build ./... && go vet ./... && go tool staticcheck ./... && go test ./...` (with `APP_TEST_DB` set for the database tests), templ and bundles regenerated.
6. **Commit and push** in go-htmx-claude once the user agrees, as a normal conventional commit; its subject is what every project's notice will list, so make it say what the fix is.

This project already has the change: its next `/go-htmx-claude:update` merges the same lines cleanly. Report what went up, what was left out as app-specific, and the go-htmx-claude commit.
