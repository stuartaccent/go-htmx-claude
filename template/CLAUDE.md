# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A Go server-rendered web app boilerplate (Echo v5 + templ + htmx + Alpine.js + Tailwind/DaisyUI): sign-in, users and permissions, an app-wide settings page, the business rules record and the fragment pattern, ready for a new project's features. Module path: `echo.go.dev`. Postgres via pgx/v5, queries generated with sqlc.

## Commands

All commands are run via [Task](https://taskfile.dev) (`Taskfile.yml`). Install task and dev tooling first:

```bash
go install github.com/go-task/task/v3/cmd/task@latest
task setup:tooling      # go mod download && go mod tidy
task setup:config       # copy config.toml -> config.dev.toml
```

Run the dev server with live reload (rebuilds Go, regenerates templ on `.templ` change):

```bash
task air
```

Run directly:

```bash
go run . server --config config.dev.toml
go run . help
```

Database:

```bash
task migrate:add SEQ="migration_name"   # new migration in pkg/storage/db/migrations
task migrate:up
task migrate:down
task migrate:goto V="1"
task db:seed                             # load reference data from pkg/storage/db/seed (idempotent)
task db:reset                            # migrate:down + migrate:up + db:seed (wipes the DB)
task gen:sqlc                            # regenerate pkg/storage/db/dbx from pkg/storage/db/sqlc/*.sql (requires docker, sqlc.yaml)
```

Frontend/templates:

```bash
task gen:templ       # go tool templ generate (*.templ -> *_templ.go)
task gen:tailwind     # watch+build CSS via standalone tailwind CLI at tmp/tailwindcss
task gen:esbuild      # bundle vendored JS (htmx, alpine, lucide) via esbuild
```

Formatting / modernization / static analysis:

```bash
task dev:fmt          # go tool templ fmt . && gofmt -l -w .
task check            # all three below
go vet ./...
go tool staticcheck ./...
go tool govulncheck ./...   # known vulnerabilities in code paths actually called
go fix ./...          # (go fix -diff ./... to preview)
```

Tests: `task test` runs `go test ./...` with `APP_TEST_DB` pointing at a local `boilerplate_test` database; pass go test flags after `--` (`task test -- -run TestXxx -v`). Plain `go test ./...` works too, but skips the database tests.

- `pkg/storage/db/rules/` tests the [DB] rules in `support/rules/`, one test file per rules file (`settings_test.go` for `settings.md` …), with shared fixtures in `helpers_test.go`. A [DB] rule added or changed gets its test there. `record_test.go` checks that every constraint/trigger/function named next to a **[DB]** tag in `support/rules/` exists after migrating.
- `pkg/storage/db/dbtest` is the harness: it drops and recreates the `APP_TEST_DB` database (its name must end in `_test`) once per test binary, migrates up and loads only `seed/001_reference.sql`. `dbtest.Tx(t)` is rolled back after the test; `dbtest.Pool(t)` is for tests that must commit (e.g. concurrency), which clean up after themselves. Only one package uses it so far: packages run in parallel, so a second package needs its own database.
- Elsewhere, coverage is thin (a few pure-Go unit tests) — do not assume broad test scaffolding exists to lean on when changing behavior.

Docker (supporting services — Postgres):

```bash
docker compose --file support/docker/compose.yml up --detach
```

`support/docker/compose.yml` is only an example/reference file — it is not what's actually running. In practice Postgres is already running locally in its own docker container on port 5432, started independently of this compose file. Don't assume `docker compose up` against this file is needed or will do anything; check for an existing container (e.g. `docker ps | grep postgres`) before trying to start one.

Signing in: email and password (`/auth/getting-started`). Add the first admin with `go run . user add --admin --name … --email …` (it asks for the password); admins add the rest from Users → Add User. For automated browser testing, add a user the same way and sign in through the form. The session cookie holds the user's id and when their password last changed, so a password change ends their other sessions (`middleware.SaveSessionUser`).

Optional features follow this pattern: shipped in the template, switched on by data or config, never stripped from a project (an update would then conflict).

## Architecture

### Request flow

`main.go` → `cmd.Execute()` (cobra). `cmd/server.go` builds a `core.Application` (`pkg/core/application.go`): opens the pgx pool, configures Sentry, creates the `echo.Echo` instance with a custom validator/error handler/IP extractor, and wires middleware in `setupMiddleware` (recover, logger, sentry, secure headers, CSRF, CORS, gzip, session, then the app's own `Context` middleware). `pkg/router/router.go` is the single place all routes are registered — it instantiates every handler and binds `openRoutes` (no auth) and `protectedRoutes` (wrapped with `middleware.Authenticated()` and, if set, `middleware.HasPermission(...)`).

### Route definitions live apart from routing

`pkg/actions/actions.go` declares every route as its own flat, package-level `SiteAction{Method, Path, Permission}` var, named feature-then-verb (e.g. `UsersList`, `UserPermissions`, `OrderCopy`). Never group routes into nested struct vars (`XActions.Y`), and paths have no `/actions/` segment: a mutation's path is just its resource path plus the verb (`/orders/:id/copy`). Handlers in `pkg/router/router.go` bind these actions to handler methods via `.Bind(handlerFunc)`. Templates and handlers reference the same `actions.X` values to build URLs (`action.Reverse(args...)` / `action.SafeURL(ctx, args...)`), so the path string exists in exactly one place. When adding a new route: add the `SiteAction` in `actions.go`, add the handler method, then bind it in `router.go`. Routes are for pages (and the few page-level mutations and lookup endpoints listed below). Anything loaded or submitted from inside a fragment goes through the shared `FragmentLoad`/`FragmentSubmit` routes, never a new `SiteAction`.

### Handler patterns

Every feature has a `*Handler` struct wrapping `*core.Application` (e.g. `pkg/handlers/user.go`). Its methods are plain `echo.HandlerFunc`s, and there are only two kinds of endpoint: pages and fragments (below). There is no generic action/response wrapper: a handler fetches what it needs with a small loader method (`h.getX(c)`, which binds the path params and returns `utils.Found(cc.Queries.GetX(ctx, id))`: no row is a 404, any other database error a 500), binds its own form with `utils.Bind`, and answers through `CustomContext`'s htmx helpers (`cc.HTMXTrigger`, `cc.HTMXRefresh`, `cc.HTMXRedirect`, `cc.HTMXLocation`) plus `cc.NoContent(http.StatusOK)` or `cc.RenderComponent(...)` — e.g. `components.AlertError(msg)` for a failure toast.

A plain handler that mutates is only for an action fired from a page itself, outside any fragment (e.g. a Copy button in a page header, answering with `cc.HTMXRedirect` to the copy). The other non-page GET routes are small lookups (`*Options`, returning `components.Options`). Don't introduce a generic `Action`/`EntityAction`-style wrapper or an `Action*` handler method for something a fragment fires: an earlier version of this design had one, and it was deliberately removed.

Page GET handlers pull `*middleware.CustomContext` from the echo context (`c.Get("custom_context").(*middleware.CustomContext)`) and call `cc.RenderComponent(ctx, status, someTemplComponent)`. Pages are always real, individually-routed GET handlers like this — never dispatched through the fragment mechanism below, even when they render only a small piece of a layout.

### Fragment pattern (self-loading/self-rendering htmx components)

For htmx-loaded pieces *within* a page (tab content, dialogs, anything that reloads itself in response to an event) use a fragment instead of a one-off handler method. A fragment is a Go type that is the renderable component, not a handler that renders one:

- `fragment.Component` (`pkg/ui/fragment/fragment.go`): `Load(ctx, *middleware.CustomContext) error` + `templ.Component`'s `Render`. `fragment.MutableComponent` adds `Submit(*echo.Context, *middleware.CustomContext) (fragment.SubmitResult, error)` for fragments that also handle a form post — on `SubmitInvalid` the same struct re-renders itself with errors, since it already knows how; there's no separate "reload the data needed to redisplay this" step to keep in sync by hand the way a many-action handler file would need.
- Every fragment type registers itself once, by string name, via `fragment.Register` (panics on duplicate names) into one shared in-memory registry (`fragment.Lookup`). Two shared routes — `actions.FragmentLoad` / `actions.FragmentSubmit`, dispatched by `handlers.FragmentHandler` (`pkg/handlers/fragment.go`) — look up and drive whichever fragment a request names, instead of each fragment needing its own route.
- A fragment's top-level template is a method component on the fragment itself, `templ (f *XFragment) view()`, reading its fields directly (a bare reload piece is another method: `f.list()`, `f.results()` …). `Render` only picks between `f.view()`, that bare piece and `components.AlertError` (a dialog's `dbErr` joins it to `f.view()` via `fragment.WithError(f.view(), f.dbErr)`). No Props/Params structs passed into the template, no pre-built `rendered` component stored by `Load`: `Load`/`Submit` fill private fields, `view()` reads them. Per-request `hx-vals` helpers are methods too (`f.vals(op, extra)`). Row-level sub-templates stay plain functions with parameters.
- A fragment element carries its own `hx-post`/`hx-vals`/`hx-trigger` via a `LoadAttrs(ctx) templ.Attributes` method defined directly on the fragment's own struct, spread onto the element with templ's `{ someFragment.LoadAttrs(ctx)... }` syntax — e.g. `<button { (settings.GeneralFragment{}).LoadAttrs(ctx)... } hx-target="#dialog">` (`pkg/ui/pages/settings.templ`), or `<div { (orders.LinesFragment{OrderID: id}).LoadAttrs(ctx)... }></div>` for one with identity fields. The method returns `fragment.LoadAttrs(ctx, Name, f, trigger)`, whose trigger is required so every fragment states when it loads: `fragment.OnClick` (a button or link opening a dialog), `fragment.OnLoad(events...)` (loads itself on render, and again on each event) or `fragment.OnEvent(event...)` (a fragment's own rendered root reloading in place). A fragment loaded more than one way takes the trigger as a `LoadAttrs` parameter instead. Its `hx-vals` JSON-encodes the fragment's own fields; those fields are populated by `json.Unmarshal` in `FragmentHandler.Load`, never by echo's form binder.
- Finding a fragment from the browser: with `debug = true`, every fragment response carries an `X-Fragment` header naming the registered name and Go type (e.g. `SettingsGeneral (pkg/ui/fragments/settings.GeneralFragment)`), and the same text is written as an HTML comment just inside the fragment's first element (inside the partial for dialogs). Outside debug there's neither, so Go type names never reach production. `FragmentHandler.marked` in `pkg/handlers/fragment.go` does both, so fragments need nothing of their own.
- Fragments live under `pkg/ui/fragments/<domain>/` (e.g. `settings`, `user`), one subpackage per domain, each with its own `register.go` calling `fragment.Register` for every fragment in that package; `pkg/ui/fragments/register.go`'s `fragments.Register()` calls each domain's `Register()`, and `router.go` calls that once at startup — add a new domain package there. Within a domain package, fragment type names drop the domain word as a stutter against the package name (`settings.GeneralFragment`, not `settings.SettingsGeneralFragment`) — but the *registered string* name keeps a domain prefix (e.g. `"SettingsGeneral"`) since `fragment.Register`'s map is shared flat across every domain and collisions there are a real risk once several domains' fragments coexist.
- A create/edit dialog that fails on a database write keeps itself open alongside an error toast: `f.dbErr = fragment.LogError(ctx, messages.Failed("save the settings"), err)`, which logs `err` and returns the friendly message, and `Render` returns `fragment.WithError(f.view(), f.dbErr)`. Never put `err.Error()` in front of users. User-facing wording shared by several dialogs (the `messages.Failed` toast, and field errors several forms share) lives in `pkg/ui/messages`, so it changes in one place: look there before writing a new one; a message specific to one dialog stays in that dialog. Fetch a posted id with `utils.Found(cc.Queries.GetX(...))`, so a missing row is a 404 but a failing database is a 500 (never 404 on every error); a record that can no longer be edited (e.g. a locked, signed-off record) is `echo.ErrForbidden`. Before saving, check every id posted from a dialog against what that dialog offers (its loaded choices, or the parent it belongs to), since the database rarely ties them together.
- Use a fragment when the endpoint renders something (including re-rendering itself on a failed submit). A mutation fired from a fragment is always one of that fragment's own ops (see the next point) — a fragment never posts to another fragment or to a separate route, so everything it does can be read in the fragment. Only a mutation fired from a page itself (not from inside a fragment) — e.g. a page header's Copy — is a plain handler method on its own route (see Handler patterns).
- A fragment with several actions inside it (add/update/remove rows, approve, …) is one `MutableComponent` that owns all of them (there's no example in the boilerplate yet; the first one becomes the reference). `Submit` binds `op` (a package-private string enum, e.g. `linesOp` with `linesOpAdd` …, used in both the switch and the templ `hx-vals`) + the identity fields, then `switch op` (unknown op → `echo.ErrBadRequest`) dispatching to one private method per op (`f.add(c, cc)`, `f.updateQty(c, cc)` …) that binds its own small form and returns `(SubmitResult, error)`; `Submit` fires the success triggers once, after the switch (`cc.HTMXTrigger(actions.Triggers(a, b))`). Before dispatching, `Submit` runs only the cheap ownership check its IDs need (a successful op renders nothing, so it never needs the full `load`). An action's result is only ever "reload the list / the page / whatever opened it", so success = `cc.HTMXTrigger(events…)` + `SubmitOK` with no body; failure — validation, a DB error, or a row that no longer exists — goes through `f.fail(ctx, msg, err)`: it logs `err` (never shown: DB text isn't for users), records the user-facing `msg`, returns `SubmitInvalid`, and `Render` outputs *only* `components.AlertError` — never the dialog. `echo` errors are for malformed requests only (missing op/IDs, unknown op, IDs that don't belong together). The dialog's inner list reloads itself via the same fragment with a form-only `Reload` flag that renders it *bare*: htmx v4 applies a response wrapped in the dialog's `<template hx type="partial">` to `#dialog` regardless of the requester's `hx-target`/`hx-swap`, re-rendering (and re-opening) the whole dialog. Closing a `components.Dialog` removes it from the DOM (client-side only, no server call), so a closed dialog's self-reloading pieces never fire; the bare reload is still needed while it's open. Every element inside posts with `hx-swap="none"` and a flat `hx-vals` of `component`, `op` and the identity fields (so identity fields carry both `json` and `form` tags).
- Pages don't update live. Data changed elsewhere (another user, an import) shows as it was when the page loaded, and as it is now once the page is next loaded. There's no live-update channel.
- No `pkg/ui/fragments` package may import `pkg/ui/partials`, even transitively: `partials` and `pages` import fragments, never the reverse. Shared UI goes in `components`; domain helpers go in their fragment package. Enforced by `TestFragmentsDoNotImportPartials` (`pkg/ui/fragments/imports_test.go`).

### CustomContext

`pkg/middleware/context.go` defines `CustomContext` (embeds `*echo.Context`, plus `Postgres`, `Queries *dbx.Queries`, `Session`). It's injected once per request by the `Context` middleware and fetched everywhere with the `c.Get("custom_context")` cast shown above. It also carries the htmx response helpers (`HTMXRedirect`, `HTMXTrigger`, etc.) and `RenderComponent`, which stashes `Path` and a `HasPerm` closure into the templ render context so templates can check permissions and current path without extra plumbing.

### Auth & permissions

`pkg/auth/permissions.go` defines `Permission` as a bitmask (`PermSystemAdmin`, ...; add new ones at the end, since the bits are stored). `SiteAction.Permission` gates a route; `middleware.HasPermission` enforces it server-side. Inside templates/handlers, check permissions via `auth.CtxHasPerm(ctx, perm)`, which reads the `HasPerm` closure stashed in context by `RenderComponent`/`CustomContext.HasPerm` — don't try to read the user object directly in templates.

Every edit needs a permission: a fragment registered with no `LoadPermission`/`SubmitPermission` needs System Admin to submit (`fragment.Register`). `FragmentHandler.Load` decides whether the user may edit the fragment it renders, and templates render edit controls only `if fragment.Editable(ctx)`: add/edit/remove buttons, drag handles, inline editors and their toggles, a dialog's footer, and a dialog form's own `hx-post` (`<form if fragment.Editable(ctx) { hx-post=… }>`). A read-only user's HTML has none; never hide them with CSS. A button that opens a mutable fragment from somewhere that isn't itself mutable (a page, a plain list) renders only `if fragment.CanOpen(ctx, XFragmentName)`. On a page about one record, the page's loader can call `cc.SetEditable(...)`, and `CanOpen` then also needs that record to be editable. When the right to edit depends on the record itself, the fragment implements `fragment.Guarded` and makes the same check in its `Submit`. References: `pkg/ui/fragments/settings`, `pkg/ui/fragments/user`.

### Database layer

- Schema migrations: `pkg/storage/db/migrations/*.up.sql` / `*.down.sql`, applied via `golang-migrate` (`go run . migrate ...`, wrapped by `task migrate:*`).
- Migrations are schema only — never `INSERT`/`UPDATE` rows in them (not even lookup/config rows), since real data comes from users or an import, never from a migration. Dev/staging get wiped, migrated clean, then seeded from `pkg/storage/db/seed/*.sql` (embedded, run in name order by `go run . seed`): `001_reference.sql` holds only rows the app needs to work: rows the code depends on by name or key, and single config rows like `app_settings`. It never grows into data an import brings. Example business data goes in its own `00N_example.sql`, and `003_auth.sql` (from `support/auth/tenant.example.sql`) the real OAuth tenants. Seed files must stay idempotent (`on conflict do nothing` / `where not exists`). Down migrations only delete rows that would otherwise dangle once their schema is dropped.
- Hand-written queries: `pkg/storage/db/sqlc/*.sql`.
- Generated code: `pkg/storage/db/dbx` (via `sqlc`, config in `sqlc.yaml`) — never edit the generated files by hand, edit the `.sql` and re-run `task gen:sqlc`; `methods.go` is hand-written.
- `sqlc.yaml` has per-column/type Go type overrides (decimal.Decimal for numeric, regclass as string, etc.) — when a query touches one of those columns, check the overrides list to know what Go type to expect.
- `pkg/storage/db/conn.go` and `tx.go` hold pool setup and transaction helpers.
- `pkg/storage/db/CLAUDE.md` covers editing migrations and modelling (triggers, single config rows).

### UI / templates

`pkg/ui` holds `templ` sources (`.templ` + generated `_templ.go`), organized as `layouts/`, `pages/` (one file per feature, often paired `.templ` + a plain `.go` for view-model/props types like `pages/defs.go`), `partials/`, `components/` (small reusable pieces: alert, dialog, list row), `forms/` (form struct definitions bound via `utils.Bind`), `css/` (Tailwind input), `js/` (vendored htmx/alpine/lucide entry points bundled by esbuild), `format/` (display formatting: date layouts, money, plurals). Regenerate `_templ.go` files with `task gen:templ` after editing any `.templ` file — never hand-edit generated `_templ.go`. `pkg/ui/CLAUDE.md` covers markup, disabled controls and Alpine's CSP limits.

The frontend stack is htmx-driven (server returns HTML fragments; `CustomContext`'s helpers set `HX-*` response headers to trigger client-side behavior) with Alpine.js for local interactivity and DaisyUI/Tailwind for styling — there is no SPA/JS framework and no client-side routing.

### Errors

`pkg/errs/handler.go` provides the app's `echo.HTTPErrorHandler`. Handlers and fragments return errors rather than writing error responses: `echo.ErrXxx.Wrap(fmt.Errorf(...))` for a 4xx (bad request, forbidden, not found), and a plain `fmt.Errorf("...: %w", err)` for anything else, which the error handler reports as a 500 (and sends to Sentry). `utils.Found` is the one place that labels its 500 explicitly, next to its 404.

#### Expected database errors are handled, not 500s

Every 5xx goes to Sentry, so a 500 means something is broken. A database refusal we can expect (a clash with another row, a record locked or changed since the page opened, a stale choice) is caught where it happens and answered as a form error or a toast, never returned as an error.

- A failed write in a fragment goes to `f.dbErr = fragment.LogError(ctx, messages.Failed("save the X"), err)` (or the op's `f.fail(...)`), never `return fragment.SubmitInvalid, err`. `LogError` only writes to the log, not Sentry.
- A refusal with its own meaning gets its own message: match it with `db.Violates(err, "constraint_name")` (a constraint, unique index or trigger refusal) or `db.ForeignKeyFrom(err, "referencing_table")` (`pkg/storage/db/errors.go`) and say why, as `settings.GeneralFragment` does. Match by name, never by error code alone. An expected refusal like that isn't logged. A trigger the app maps must raise with an errcode and `constraint = '...'`, so there's a name to match. `TestAppMatchedNamesExist` checks every name matched exists.
- Check posted ids before a transaction, not inside it, so a forged request stays a 4xx and the transaction can only fail on the database.
- A failing read can stay a 500: that's an outage, not something a user caused.

## Business rules

`support/rules/` is the one place that lists the system's business rules, one file per area, each tagged with where it's enforced ([DB] / [App] / [Seed] / [Not enforced]). System Admins can read it in the app (Admin → Business Rules). Read the matching file before changing behaviour in that area. Any change that adds, changes or removes a rule updates the matching file in the same commit. That includes a new constraint, trigger, validation, permission check or lock, and a gap that gets closed or opened. See `support/rules/README.md`.

- A rule that stays **[App]** only gets a line in `support/rules/import.md` in the same commit, since an import bypasses every app check.
- A save changes only its own record. If it would clash with another, refuse with a form error naming the other one; never adjust sibling records unasked (an auto-close of a sibling record is how data gets lost).
- Working notes for a feature while it's built (e.g. `support/plan/`) are not a source of truth. Don't update them alongside a change; only `support/rules/` has to be right.

## Working in this repo

- Use Edit/Write for repo files; a script only for a sweep across many files. The format and generated-file hooks don't see a script's edits. The `go-htmx-claude` plugin's commit hook checks formatting and generated code again at commit. Its skills read `.claude/stack.md` for this project's references.
- Where a plugin's style (e.g. Ponytail) differs from this file or the user's feedback, this file and the feedback win: sweep a pattern everywhere it applies, and suggest small usability wins before building them.
- Generate templ from the repo root only (`task gen:templ`, or `-f <file>` as the hooks do), never `-path <subdir>`: that rewrites the paths in every `_templ.go`. Run `templ fmt` only on the files you changed.
- When committing, stage `pkg/static/public/css/global.css` whenever it's modified, without checking its diff: the Tailwind watcher rebuilds it constantly and it should just follow along.

## Decided, not issues

Reviews and audits keep raising these. They're decided: don't report them or change them. When the user rules a review or audit finding not an issue, add it here in the same session, with the reason, so the next review doesn't raise it again.

- `CF-Connecting-IP` is trusted on purpose (`pkg/core/application.go`): apps are only reached through Cloudflare.
- `config.toml` holds dev values. Its keys aren't live secrets; production sets its own through env vars.

## Conventions from project rules

- When the user asks a question (how does X work, should we do X or Y, what's required to...), answer directly first and stop — do not start editing files or running commands unless they explicitly asked for the change in the same message. Wait for confirmation before implementing.
