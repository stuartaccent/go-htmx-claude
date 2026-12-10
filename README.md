# go-htmx-claude

A web app template built to be worked on with [Claude Code](https://claude.com/claude-code), and
the Claude tooling that comes with it.

The app is ordinary: Go (Echo), templ, htmx, Alpine.js, daisyUI and Postgres. The interesting part
is everything around it that makes Claude a reliable pair on it, and keeps many apps made from
the same template in step.

## What's here

```
template/   a small working app: sign-in, users and permissions, settings,
            business rules, htmx "fragments". New projects are a copy of it.
plugin/     the Claude Code plugin: skills, hooks, and the script that syncs projects.
```

## The Claude parts

### Layered instructions

Claude reads a `CLAUDE.md` for the folder it's working in, so the guidance sits next to the code
it's about:

- [`template/CLAUDE.md`](template/CLAUDE.md): the architecture and the patterns to follow (routes
  as data, handlers, the fragment pattern, permissions, errors), plus a "Decided, not issues" list
  so reviews stop re-raising settled questions.
- [`template/pkg/ui/CLAUDE.md`](template/pkg/ui/CLAUDE.md): how to build UI here: the app's own
  components first, then daisyUI (through daisyUI's official skill), then Tailwind. It also covers
  how text should read and what Alpine's CSP build can't parse.
- [`template/pkg/storage/db/CLAUDE.md`](template/pkg/storage/db/CLAUDE.md): migrations and
  modelling.

### Business rules as a checked record

[`template/support/rules/`](template/support/rules/README.md) lists every business rule, each
tagged with where it's enforced: **[DB]**, **[App]**, **[Seed]** or **[Not enforced]**. Claude
reads the matching file before changing behaviour, and updates it in the same commit. Tests keep
it honest: a constraint, trigger or function the record names must exist in the database, and
every table must be audited or listed as not. Admins read the same files in the app.

### Skills

| Skill | What it does |
|---|---|
| `golang-pair-dev` | Helper-not-lead working style: the developer decides, Claude reuses the project's patterns, justifies any deviation, and runs a self-review checklist before calling code done. |
| `plan-feature` | Plans a feature before code: establishes facts, asks every open question in numbered batches, attacks its own design, saves the plan. |
| `new-fragment` | Builds an htmx fragment the way this repo does: which reference to copy, registry wiring, and the checklist reviews keep catching. |
| `db-rule` | A database-enforced rule with everything that must change with it: migration, rules entry, a test that tries to break it, app error matching, import notes. |
| `new-project` | Starts an app from the template and records which commit it came from. |
| `update` | Brings the template's later changes into a project (see below). |
| `upstream` | Carries a fix made in one project back into the template, stripped of app-specific parts. |

### Hooks

- **Generated code is read-only.** Hand edits to sqlc or templ output are refused; Claude edits
  the source instead.
- **Formatting is automatic.** An edited `.go` file is gofmt'd, and an edited `.templ` file
  regenerates its Go.
- **Commits are checked.** Before Claude commits: gofmt, stale generated code, `go vet` and
  staticcheck. If the commit touches code, it also asks whether to run a security review first.

### One template, many apps

Projects copy the template and own their code; they never import from it. They still get its
improvements:

1. A project records the template commit it last took in `.go-htmx-claude`.
2. At session start, a hook lists template commits since then, by subject. That's why template
   commit subjects are written for the projects reading them.
3. `/go-htmx-claude:update` three-way merges each changed file into the project's copy, so the
   project's own changes stay. New migrations are renumbered after the project's own, and
   generated files are regenerated, not merged. Claude resolves any conflicts with you, then
   tests and commits.
4. `/go-htmx-claude:upstream` goes the other way: a fix made in one app goes into the template,
   then reaches every other app on its next update.

The template is designed for this. Anything each app adds to lives in its own small file (the
nav menu, icons, Alpine components, the skills' per-project notes in `.claude/stack.md`), so
shared files merge cleanly.

## Try it

You need Go 1.26+, [Task](https://taskfile.dev), Docker (Postgres), Node, and Claude Code.

```bash
cd template
task setup:tooling && task setup:config   # then point config.dev.toml at a Postgres database
task migrate:up && task db:seed
go run . user add --admin --name "Your Name" --email you@example.com --config config.dev.toml
npm ci && task air
```

Open the app and sign in. [template/README.md](template/README.md)
has the details.

To try the plugin, start Claude Code in `template/`: its `.claude/settings.json` enables the
plugin from this repo's marketplace. Or load it from a checkout:

```bash
claude --plugin-dir ../plugin
```

Or install it in any project: `/plugin install go-htmx-claude --marketplace stuartaccent/go-htmx-claude`.

Then ask for something: a new page, a fragment, a database rule. Watch which skill and which
`CLAUDE.md` it reaches for.
