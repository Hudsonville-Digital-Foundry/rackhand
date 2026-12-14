# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), middleware, database drivers, migrations, seeders, commands, and services. `bootstrap/modules.go` lists the installed modules.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `actions/` — Everything that changes the lab (sites, racks, devices, cables, services, logins, theme), with the checks that keep it valid, shared by handlers, AI tools, and modules. Each change is audited and announced to open pages (`live/`).
- `core/` — The `Module` interface, the module registry, module on/off state with encrypted settings, and the full AI tool list.
- `modules/<id>/` — One Go package per module (such as `checks`, the status checks).
- `models/` — Database models.
- `tools/` — The AI tools Claude and other MCP clients use. `mcp/` serves them over MCP with OAuth and personal tokens.
- `docker/`, `Dockerfile`, `docker-compose.yml` — The container image and a compose file for self-hosting. See `docs/self-hosting.md`.
- `commands/` — Console commands and scheduled tasks.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.

## Rackhand

This repository is Rackhand, an open-source homelab dashboard: Home shows every service the lab runs, the rack planner lays out racks unit by unit with their devices, power, services, and cabling, and modules connect it to the lab's own systems (Proxmox, TrueNAS, UniFi, Kubernetes) to see and run them. Read `docs/modules.md` before adding or changing a module, and `docs/roadmap.md` for what's planned.

- Sites hold racks, devices, and cables; a device belongs to one site and is in a rack or off the rails. Positions count rack units from 1 at the bottom. `actions/lab.go` keeps a rack consistent (no overlapping devices, a full-depth device takes both faces, cables only within a site); tools and pages never write those tables themselves.
- Modules take runtime actions only. Configuration that lives in Git (OpenTofu, Ansible, Flux) is never edited in place; changes to it will go through pull requests (`docs/roadmap.md`).
- A module's secrets are stored with `crypt.Encrypted` and never sent to the browser or an AI client. A module's routes sit behind `core.RequireEnabled`, its ticks check `core.Enabled`, and its tools are offered only while it's on.
- Every change a person can make in the UI has an AI tool, named `<area>_<verb>` (areas: sites, racks, devices, ports, cables, services, theme, audit, modules, and each module's ID). `tests/feature/tool_coverage_test.go` fails when a route that changes something has no tool listed in `toolsFor` (or a reason in `withoutTools`).
- SQLite is the default database and PostgreSQL is supported. Tests run on both in CI: `DATABASE_URL=sqlite:storage/test.sqlite go test ./...` and `DATABASE_URL=postgres://... go test ./...`. Raw SQL must work on both.
- The look comes from theme tokens in `resources/css/app.css`; a theme overrides them through `/theme.css` (`docs/themes.md`). Pages use tokens only, never raw colours, so a theme restyles everything. Keep artwork Rackhand doesn't own out of this repository.
- Copy rules for anything a person reads: plain words, no em dashes, no "not X, but Y" phrasing.

Docs live in `docs/*.md`; start each with one `# Heading` and link between them as `other.md`. Rackhand is open source under the AGPL-3.0.
