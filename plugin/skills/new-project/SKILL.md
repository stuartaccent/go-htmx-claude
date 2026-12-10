---
name: new-project
description: >
  Start a new app from go-htmx-claude's template: copy it into a new folder, record which go-htmx-claude
  commit it came from (.go-htmx-claude), name it, and get it running. Use when asked to start, create
  or scaffold a new project or app on this stack.
argument-hint: "[folder] [app name]"
allowed-tools: Bash(${CLAUDE_PLUGIN_ROOT}/scripts/go-htmx-claude *)
---

# New project

Arguments: `$ARGUMENTS` (folder, then the app's name). Ask for whichever is missing; the folder must be new or empty.

1. **Copy the template:** `${CLAUDE_PLUGIN_ROOT}/scripts/go-htmx-claude init <folder>`. It copies go-htmx-claude's `template/` at its latest commit and writes `.go-htmx-claude`, which later updates start from, and gives `config.toml` its own session and encryption keys. Never copy go-htmx-claude or another app instead.
2. **Name it.** The module path stays `echo.go.dev` (updates rely on it). Replace the template's name where it stands for the app: `grep -rIni boilerplate --exclude-dir=node_modules .` in the new folder (config.toml's `db`, the Taskfile's `boilerplate_test`, the page title and description in `layouts/base.templ`, the README title). Use a lowercase, underscore name for databases.
3. **Git:** `git init`, then show the user the first commit ("Start from go-htmx-claude <short sha>") and make it once they say so.
4. **Run it** with the user, following the README: `task setup:tooling`, `task setup:config`, create the database, `task migrate:up`, `task db:seed`, the first admin (`go run . user add --admin --name … --email …`, which asks for the password), `npm ci`, `task air`. Check Postgres's port first (`docker ps`); it isn't always 5432.
5. **Claude:** the project's `.claude/settings.json` already enables this plugin. Fill `.claude/stack.md` as the app gains its first reference fragment, old system, or other readers.

Report the folder, the go-htmx-claude commit it started from, and anything not done yet.
