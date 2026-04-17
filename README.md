# AI Task Manager

Intelligent To-Do application with an LLM assistant powered by **Ollama** (local, no cloud API key required).

## Features

| ID | Feature |
|----|---------|
| US-1 | Full CRUD — create, read, update, delete tasks |
| US-2 | Server-side filtering by status, priority, due date + full-text search |
| US-3 | LLM: auto-suggest category/tag for a task |
| US-4 | LLM: decompose a complex task into subtasks |
| US-5 | LLM: suggest priority based on description and deadline |
| US-6 | LLM: streaming workload summary with overdue / deadline overview |

Beyond the required user stories:
- **JWT authentication** — register / login, superadmin + user roles
- **Multi-user** — each user sees only their own tasks; superadmin sees all
- **Gantt chart** — timeline view of all tasks grouped by status
- **Tests** — unit + integration tests for backend services, handlers, and frontend components

## Stack

- **Backend** — Go 1.25, Chi router, pgx/v5 (PostgreSQL), Goose migrations
- **Frontend** — Next.js 14, React 18, TypeScript, TailwindCSS, TanStack Query
- **Database** — PostgreSQL 16
- **LLM** — Ollama (`qwen2.5:0.5b` by default, configurable)
- **Infrastructure** — Docker Compose

---

## Quick start (Docker)

```bash
# 1. Clone and start containers
git clone <repo-url> ai-taskmanager
cd ai-taskmanager
docker compose up -d

# 2. Pull the LLM model (one-time, ~400 MB)
./scripts/pull-model.sh

# App is now at http://localhost:3001
# API at http://localhost:8082
```

> To use a different model: `OLLAMA_MODEL=llama3.2:1b docker compose up -d`

On first visit you will be redirected to `/setup` to create the superadmin account.
If you forget the superadmin password:
```bash
docker exec ai-taskmanager-backend-1 ./server --reset-admin <new_password>
```

---

## Local development (without Docker)

### Prerequisites

- Go 1.25+
- Node.js 20+
- PostgreSQL 16 running locally
- [Ollama](https://ollama.com) installed and running

### Backend

```bash
cd backend

# Install dependencies (offline proxy disabled)
GOPROXY=direct go mod tidy

# Run (migrations run automatically on startup)
go run ./cmd/server
```

### Frontend

```bash
cd frontend
npm install
npm run dev
# Open http://localhost:3000
```

### Pull the Ollama model

```bash
ollama pull qwen2.5:0.5b
```

---

## Environment variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | Backend listen port |
| `DATABASE_URL` | `postgres://…` | PostgreSQL connection string |
| `OLLAMA_URL` | `http://localhost:11434` | Ollama base URL |
| `OLLAMA_MODEL` | `qwen2.5:0.5b` | Model name for all LLM calls |
| `JWT_SECRET` | *(random at startup)* | HS256 signing secret — set a stable value in production |
| `NEXT_PUBLIC_API_URL` | `http://localhost:8080` | Frontend → backend base URL |

---

## API

All endpoints are versioned under `/api/v1`.

### Auth

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/auth/status` | `{ initialized: bool }` — whether superadmin exists |
| `POST` | `/auth/setup` | Create superadmin (first-run only) |
| `POST` | `/auth/register` | Register a new user |
| `POST` | `/auth/login` | Login, returns JWT |
| `GET` | `/auth/me` | Current user info (protected) |

### Tasks

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/tasks?status=&priority=&q=&due_before=` | List with filters |
| `POST` | `/tasks` | Create task |
| `GET` | `/tasks/:id` | Get task |
| `PATCH` | `/tasks/:id` | Update task |
| `DELETE` | `/tasks/:id` | Delete task |

### LLM

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/tasks/:id/llm/categorize` | Suggest category (US-3) |
| `POST` | `/tasks/:id/llm/decompose` | Decompose into subtasks (US-4) |
| `POST` | `/tasks/:id/llm/suggest-priority` | Suggest priority (US-5) |
| `GET` | `/llm/summary` | SSE stream workload summary (US-6) |

All task and LLM endpoints require `Authorization: Bearer <token>`.

---

## Architecture decisions

**Clean layered architecture:** `handler → service → repository`. Business logic lives only in `service/`, HTTP concerns only in `handler/`, SQL only in `repository/postgres/`.

**No ORM.** Raw `pgx/v5` queries for full control and no reflection magic. Dynamic query building for filters uses parameterised `$N` placeholders — no string interpolation, no SQL injection risk.

**Migrations embedded.** `//go:embed` + Goose means the binary is self-contained; migrations run automatically on startup.

**JWT authentication.** Tokens are HS256-signed with a configurable secret. Claims carry `user_id` and `role`. Middleware injects claims into the request context; handlers read them via typed helpers (`UserIDFromCtx`, `RoleFromCtx`).

**Role-based data isolation.** `user` role gets `WHERE user_id = $N` injected into every task query. `superadmin` has no filter and sees all tasks. Enforced at the repository call site in the handler, not in the DB schema, so the logic is easy to audit.

**SSE token delivery.** `EventSource` (used for the workload summary stream) cannot send custom headers, so the JWT is passed as a `?token=` query parameter and extracted by the same `extractBearer` middleware helper.

**Ollama via plain HTTP.** No third-party LLM SDK — direct calls to the Ollama `/api/chat` endpoint. Non-streaming for structured JSON responses (US-3, US-4, US-5); newline-delimited JSON streaming for the free-text summary (US-6), forwarded to the browser via SSE.

**React Query cache isolation.** Task query keys include `user.id` so switching accounts never leaks cached data. `queryClient.clear()` is called on login and logout for the same reason.

---

## Known limitations / trade-offs

- **LLM quality.** `qwen2.5:0.5b` is very lightweight; decompose / categorise quality is adequate but not exceptional. Swap to `llama3.2:3b` or `gemma2:2b` for better results.
- **Subtask storage.** Accepted decompose suggestions are appended to the task description rather than stored as first-class subtask entities. A proper subtask table would be the next step.
- **No pagination.** Task list returns all matching rows. Fine for personal use; a cursor/offset endpoint is needed at scale.
- **Password recovery is CLI-only.** Resetting a forgotten password requires shell access to the backend container (`./server --reset-admin <new_password>`). An email-based reset flow would be needed for a production deployment.

## What I'd add with more time

1. First-class subtask entities (separate table, parent FK) with their own CRUD.
2. Drag-and-drop Kanban board view.
3. Pagination / infinite scroll.
4. Background model pull on Ollama container startup via a Docker entrypoint script.

---

## License

[MIT](LICENSE)
