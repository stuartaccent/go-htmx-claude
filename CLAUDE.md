# CLAUDE.md

Guidance for working on go-htmx-claude itself. `template/CLAUDE.md` is the guide for the app (and for
every project made from it); read it before changing anything under `template/`.

## What this is

The one source for Echo + templ + htmx + Postgres apps. A change made here once reaches every
project; projects never import anything from here.

- `template/`: a small, working app (sign-in, users and permissions, settings, business
  rules, fragments). New projects are a copy of it. Its module path is `echo.go.dev`, and stays
  that in every project, so files line up.
- `plugin/`: the Claude Code plugin `go-htmx-claude` (marketplace in `.claude-plugin/`): skills, hooks,
  and `plugin/scripts/go-htmx-claude`.
- `README.md`: the overview for people; keep it in step with this file.

## How changes reach projects

- A project's `.go-htmx-claude` holds the go-htmx-claude commit it last took (first line), then
  `<template path> <project path>` for template migrations it renumbered.
- `scripts/go-htmx-claude status` (SessionStart hook) lists template commits since then:
  `git log base..origin/main -- template/`. Only commits touching `template/` count; plugin changes
  reach projects through `/plugin update`.
- `scripts/go-htmx-claude update` three-way merges each changed template file into the project's copy
  (`git merge-file`), adds new files, removes deleted ones the project didn't change, numbers new
  template migrations after the project's own, and leaves generated files (`_templ.go`, `dbx`,
  `pkg/static/public/css` and `js`, `go.sum`) to be regenerated. The `update` skill resolves conflicts with the
  user, regenerates, tests and commits.
- The script reads go-htmx-claude from `$GO_HTMX_CLAUDE_DIR`, else `~/.cache/go-htmx-claude` (cloned on first use),
  and only ever its `origin/main`: unpushed commits here reach nobody.

## Changing the template

- **The commit subject is the notice.** Every project's session-start notice lists template
  commits by subject, so say what changed for a project ("fix(template): …", "feat(template): …").
  One concern per commit.
- **Shared files hold no per-app lists.** Anything every app adds to lives in its own file, which
  the template ships nearly empty and projects own:
  - `pkg/ui/pages/nav.go` (`NavMenu`) and `nav_icons.go` (`navIcons`), not `page.templ`
  - `pkg/ui/js/icons.js`, not `lucide.js`; `pkg/ui/js/app.js`, not `alpine.js`
  - `format.Plural(n, one, many)`, not a function per noun
  - `.claude/stack.md` for the skills' per-project references

  Lists that are the app by nature (`actions.go`, `router.go`, `permissions.go`,
  `fragments/register.go`, `config.go`) stay where they are; they merge fine.
- **Nothing app-specific.** The template gains only what any app on this stack would want.
  Taking something from a project: strip its tables, routes, permissions, wording and look.
- **Migrations:** projects may already have run the template's. A schema change to an existing
  template table is a new migration, not an edit to an old one (an edited one is flagged on
  update, but does nothing to a database that already ran it).
- **The name placeholder is "boilerplate"** (config `db`, the Taskfile's test database, the page
  title). `new-project` replaces every case-insensitive match; keep new occurrences findable the
  same way.
- **Check before committing**, from `template/`:
  - `go tool templ generate`, `go build ./...`, `go vet ./...`, `go tool staticcheck ./...`
  - `APP_TEST_DB='postgres://postgres:password@localhost:5432/boilerplate_test?sslmode=disable' go test ./...`
    (the database is dropped and rebuilt; its name must end in `_test`)
  - after JS changes: `npm ci` once, then `go tool esbuild pkg/ui/js/<f>.js --bundle --outfile=pkg/static/public/js/<f>.js --minify` for htmx, alpine, lucide
  - after template or CSS changes: the Tailwind standalone CLI (`task gen:tailwind` expects it at
    `template/tmp/tailwindcss`): `-i pkg/ui/css/global.css -o pkg/static/public/css/global.css --minify`
  - for a real run: a scratch database, `go run . migrate up` / `seed` with a config pointing at
    it, `go run . user add --admin …`, then sign in.
- **Then try it in a project before pushing.** The template's tests are thin; a project's catch
  what they miss. Clone a project to a scratch folder (never update the real one) and take the
  unpushed commits into it:
  `git clone <project> /tmp/try && cd /tmp/try && GO_HTMX_CLAUDE_DIR=<this checkout> <this checkout>/plugin/scripts/go-htmx-claude update main`.
  Regenerate what it lists (templ, `task gen:sqlc`, Tailwind), then build, vet and test.
  A conflict there is one every project will meet: smooth it in the template if it can be.
  Remove the scratch clone after.
- A sizeable feature is better built in a project and brought here with `/go-htmx-claude:upstream`:
  it gets used in a real app first.
- The plugin's hooks run here too: they find the nearest `go.mod`, so `.templ` edits under
  `template/` regenerate.

## Changing the plugin

Edit `plugin/` and **always raise `version`** in `plugin/.claude-plugin/plugin.json`: projects
only install a new copy when the version changes, so a change pushed without a raise reaches
nobody. Validate with `claude plugin validate .`. Projects then get it on their own: their
`.claude/settings.json` (from the template) sets `"autoUpdate": true` on the marketplace, so
Claude Code refreshes it in the background after startup. A project without that setting runs
`/plugin update`. Test the script against scratch copies (a clone of this repo as
`GO_HTMX_CLAUDE_DIR`, a project made with `init`), never a real project. Test skills with
`claude -p --plugin-dir ./plugin "…"`.

## Decisions

- **No Go module.** The code that could be shared without redesign barely changes; the code that
  drifts (middleware, core, errs, fragment, the page shell) is tied to each app's types. A module
  would also cost private-module setup in every Dockerfile and CI.
- **No identical-file lists.** Projects may change any file; changes travel as merges, and a clash
  is a conflict, nothing worse. The core is never made generic to cover every app.

## Working with the user

- A question gets an answer, not edits; wait for the go-ahead before changing files.
- Commit only when asked; the user pushes, or says to.
- Prefer the smallest complete change, and say what was skipped.
