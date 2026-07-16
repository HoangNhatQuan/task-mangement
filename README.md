# Task Management

A small full-stack task manager: create tasks, track them through a strict
`Todo → In Progress → Done` lifecycle, filter, and search.

- **Backend** — Go 1.25, standard-library HTTP router, `pgx/v5`
- **Frontend** — React 18 + TypeScript + Vite, a small hand-rolled design system
- **Database** — PostgreSQL (local; uses `gen_random_uuid()`, built into PostgreSQL 13+)

---

## Features

| Requirement | Where it lives |
|---|---|
| Create a task | `POST /api/tasks` → form dialog |
| View all tasks | `GET /api/tasks` → board grid |
| View task details | `GET /api/tasks/{id}` → detail dialog |
| Update task info | `PATCH /api/tasks/{id}` → edit dialog |
| Change task status | `POST /api/tasks/{id}/status` → status control |
| Filter by status & priority | `GET /api/tasks?status=&priority=` |
| Search by title | `GET /api/tasks?q=` |

### Business rules (enforced)

- **Title is required** — validated on the client and server; empty/whitespace rejected.
- **New tasks start at `Todo`** — status is never accepted on create; the DB column defaults to `todo`.
- **Forward-only lifecycle** — `Todo → In Progress → Done`, one step at a time. A completed
  task can never move back. Enforced in a row-locking transaction (race-safe) **and** by a DB
  `CHECK` constraint, with the same rule mirrored in the UI so only legal moves are shown.
- **Invalid input is handled** — typed errors with per-field messages (`422`), invalid
  transitions return `409`, unknown ids `404`.
- **Every UI state is handled** — loading, empty (first-run vs. filtered), success, and a
  retryable error state.
- **Consistency after writes** — every create/update/status change refetches from the server,
  which is the single source of truth.

---

## Quick start

Requires Go 1.25+, Node 20+, pnpm, and a local PostgreSQL (on `localhost:5432`).

```bash
# 1. Database
createdb taskapp

# 2. API (terminal 1) — applies the schema migration and seeds sample data on start
cd backend
go run ./cmd/server            # http://localhost:8080

# 3. Web (terminal 2)
cd frontend
pnpm install
pnpm dev                       # http://localhost:5173, proxies /api → :8080
```

Then open **http://localhost:5173**.

Default DSN omits a user so `pgx` falls back to the OS user (matches a stock Homebrew
Postgres trust setup). Override with `DATABASE_URL` if needed.

---

## API

Base path `/api`. Responses wrap data as `{ "data": ... }`; errors as
`{ "error": { "code", "message", "fields"? } }`.

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/health` | Liveness probe |
| `GET` | `/tasks` | List; query: `status`, `priority`, `q` (title search) |
| `POST` | `/tasks` | Create `{ title, description?, priority? }` — status forced to `todo` |
| `GET` | `/tasks/{id}` | Fetch one |
| `PATCH` | `/tasks/{id}` | Partial update `{ title?, description?, priority? }` |
| `POST` | `/tasks/{id}/status` | Transition `{ status }` — validates the state machine |

**Error codes** → HTTP status: `validation` → 422, `bad_request` → 400, `not_found` → 404,
`invalid_transition` → 409, `internal` → 500.

```bash
curl -X POST localhost:8080/api/tasks -H 'content-type: application/json' \
  -d '{"title":"Ship it","priority":"high"}'
```

---

## Project structure

```
backend/
  cmd/server/main.go              # entrypoint: config, migrate, seed, graceful shutdown
  internal/
    config/                       # env configuration
    domain/                       # Task, status state machine, validation, typed errors (pure)
    store/                        # pgx pool, queries, embedded SQL migration
    httpapi/                      # router, handlers, DTOs, error mapping, middleware
frontend/
  src/
    domain/task.ts                # types + status rules + validation (mirror of backend)
    shared/ui/                    # design system: tokens + Button, Field, Badge, Dialog, Toast, feedback
    lib/                          # Result type, async-query/mutation hooks, formatters
    features/tasks/
      api/task-service.ts         # HTTP → Result<T>
      hooks/use-task-queries.ts   # list/detail queries + mutations
      components/                 # board page, list, card, filters, form/detail dialogs, status control
```

The status state machine is the one invariant that matters most, so it is enforced in three
places: the database (`CHECK` + column default), the Go domain layer (inside a `SELECT … FOR
UPDATE` transaction), and the client (only legal transitions are rendered). The server is
always the authority; the client copy exists for instant UX.

---

## Testing

```bash
# Backend — unit (state machine, validation) + HTTP integration
cd backend
createdb taskapp_test           # one-time; integration tests skip if unreachable
go test ./...

# Frontend — domain rules + the four list states
cd frontend
pnpm test
```

---

## Configuration

| Variable | Default | Notes |
|---|---|---|
| `DATABASE_URL` | `postgres://localhost:5432/taskapp?sslmode=disable` | pgx DSN |
| `PORT` | `8080` | API port |
| `CORS_ORIGIN` | `*` | Set the exact origin in production |
| `API_DELAY_MS` | `0` | Demo aid to make loading states visible; leave at 0 |
