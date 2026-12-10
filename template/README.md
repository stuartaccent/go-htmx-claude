# Boilerplate

A server-rendered Go web app: Echo v5, templ, htmx, Alpine.js, Tailwind/DaisyUI and Postgres (pgx + sqlc). Made from [go-htmx-claude](https://github.com/stuartaccent/go-htmx-claude): `.go-htmx-claude` records the commit it last took (see [Updating from go-htmx-claude](#updating-from-go-htmx-claude)).

How the code is laid out, and the patterns to follow, are in [CLAUDE.md](CLAUDE.md). Business rules are in [support/rules/](support/rules/README.md).

## Run it locally

You need Go 1.26+, [Task](https://taskfile.dev) (`go install github.com/go-task/task/v3/cmd/task@latest`), Docker (Postgres, and `task gen:sqlc`), Node (`npm ci`), and the [Tailwind standalone CLI](https://github.com/tailwindlabs/tailwindcss/releases) at `tmp/tailwindcss`:

```bash
# pick the binary for your OS (this one is macOS on Apple silicon)
mkdir -p tmp
curl -sL -o tmp/tailwindcss https://github.com/tailwindlabs/tailwindcss/releases/download/v4.3.3/tailwindcss-macos-arm64
chmod +x tmp/tailwindcss
```

templ, air, migrate, esbuild, staticcheck and govulncheck are Go tools in `go.mod` (`go tool <name>`); nothing else to install.

```bash
task setup:tooling     # go mod download && tidy
task setup:config      # config.toml -> config.dev.toml
```

In `config.dev.toml`, set `[server] debug = true` and check `[database]` (Postgres isn't always on 5432: `docker ps`). Create the database it names. If Postgres isn't on 5432, also put `PG_PORT=<port>` in `.env` (gitignored; `task` reads it) for `task test`. Then:

```bash
task migrate:up && task db:seed
npm ci
task air               # live reload: rebuilds Go, regenerates templ
task gen:tailwind      # in another terminal: rebuilds CSS on change
```

### Signing in

Add yourself as the first admin; it asks for a password (12+ characters):

```bash
go run . user add --admin --name "Your Name" --email you@example.com --config config.dev.toml
```

Then sign in at `/auth/getting-started`. Add everyone else from Users → Add User.

## Day to day

| Task | Does |
|---|---|
| `task air` | run the server with live reload |
| `task gen:templ` | `.templ` → `_templ.go` |
| `task gen:sqlc` | `pkg/storage/db/sqlc/*.sql` → `pkg/storage/db/dbx` (Docker) |
| `task gen:tailwind` | build and watch the CSS |
| `task gen:esbuild` | bundle the vendored JS (htmx, alpine, lucide) |
| `task migrate:add SEQ="name"` | new migration in `pkg/storage/db/migrations` |
| `task migrate:up` / `migrate:down` | apply / roll back **all** migrations |
| `task db:seed` | load `pkg/storage/db/seed` (idempotent) |
| `task db:reset` | wipe, migrate and seed |
| `task test` | `go test ./...` against a local `boilerplate_test` database (`task test -- -run TestX -v`) |
| `task dev:fmt` | templ fmt and gofmt |
| `task check` | `go vet`, staticcheck and govulncheck |

Also: `go fix -diff ./...`. `go run . help` lists the app's own commands.

### When Claude commits

The `go-htmx-claude` plugin checks every commit Claude makes (not ones you make yourself):

1. **It stops the commit** if Go code isn't gofmt-clean, a `.templ` file's `_templ.go` is stale, `sqlc/*.sql` changed without `dbx`, or `go vet` or staticcheck finds a problem. Fix it and commit again.
2. **It asks about a security review** if the commit changes code (`.go`, `.templ`, `.sql`, `.js`). Yes commits as is; No stops it, so Claude can run `/security-review` on the change first. Commits with only docs or notes don't ask.

Reviews leave alone what [CLAUDE.md](CLAUDE.md) lists under "Decided, not issues". Add to that list anything a review keeps raising that's been decided.

## Updating from go-htmx-claude

When go-htmx-claude's template has changed since `.go-htmx-claude`, Claude says so at session start. Run `/go-htmx-claude:update` to merge the changes in; it resolves conflicts with you, regenerates, tests and commits. Don't edit `.go-htmx-claude` by hand. A fix here that every app would want goes back with `/go-htmx-claude:upstream`.

## Docker

Postgres for local use (an example; use it if you have none running):

```bash
docker compose --file support/docker/compose.yml up --detach
```

Build and run the app:

```bash
docker build --build-arg EXPOSE_PORT=80 -t boilerplate:latest .

docker run \
--rm \
--name boilerplate \
--publish "80:80" \
--env "DATABASE_HOST=host.docker.internal" \
--env "SERVER_DEBUG=false" \
--env "SERVER_PORT=80" \
boilerplate:latest \
server --config config.toml
```

## Links

* [Golang](https://go.dev)
* [Task](https://taskfile.dev)
* [Templ](https://templ.guide)
* [Air](https://github.com/air-verse/air)
* [Lucide](https://lucide.dev/icons)
* [Tailwind](https://tailwindcss.com)
* [DaisyUI](https://daisyui.com)
* [Htmx](https://htmx.org)
* [Writing secure Go code](https://jarosz.dev/article/writing-secure-go-code)
