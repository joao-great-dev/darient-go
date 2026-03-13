# Credit Decision & Management Service

Backend service for managing clients, banks, and credits. REST API only; no frontend.

## Stack

- **Go 1.22+**
- **PostgreSQL** (primary store)
- **Chi** (HTTP router)
- **pgx** (PostgreSQL driver)
- **Docker + Docker Compose**

## Layout

```
cmd/server/          # Entrypoint
internal/
  domain/            # Entities (Client, Bank, Credit)
  repository/        # Interfaces
  repository/postgres/  # PostgreSQL implementations
  service/            # Application logic
  handler/            # HTTP handlers
  server/             # Router, migrations
migrations/           # SQL migrations
```

## Run locally

**With Docker Compose (recommended):**

```bash
docker compose up --build
```

API: `http://localhost:8080`

**Without Docker:**

1. Start PostgreSQL (e.g. port 5432, user `postgres`, password `postgres`, DB `credits`).
2. From repo root:

```bash
go mod download
go run ./cmd/server
```

Defaults: `DATABASE_URL=postgres://postgres:postgres@localhost:5432/credits?sslmode=disable`, `HTTP_ADDR=:8080`.

## API

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check (DB ping) |
| POST | `/api/v1/clients` | Create client |
| GET | `/api/v1/clients` | List clients (`?limit=&offset=`) |
| GET | `/api/v1/clients/{id}` | Get client |
| PUT | `/api/v1/clients/{id}` | Update client |
| DELETE | `/api/v1/clients/{id}` | Delete client |
| POST | `/api/v1/banks` | Create bank |
| GET | `/api/v1/banks` | List banks |
| GET | `/api/v1/banks/{id}` | Get bank |
| PUT | `/api/v1/banks/{id}` | Update bank |
| DELETE | `/api/v1/banks/{id}` | Delete bank |
| POST | `/api/v1/credits` | Create credit |
| GET | `/api/v1/credits` | List credits |
| GET | `/api/v1/credits/by-client/{clientId}` | List credits by client |
| GET | `/api/v1/credits/{id}` | Get credit |
| PATCH | `/api/v1/credits/{id}/status` | Update credit status (body: `{"status":"APPROVED"}` etc.) |
| DELETE | `/api/v1/credits/{id}` | Delete credit |

**Client:** `full_name`, `email`, `birth_date` (YYYY-MM-DD), `country`.  
**Bank:** `name`, `type` (`PRIVATE` \| `GOVERNMENT`).  
**Credit:** `client_id`, `bank_id`, `min_payment`, `max_payment`, `term_months`, `credit_type` (`AUTO` \| `MORTGAGE` \| `COMMERCIAL`). New credits get `status: "PENDING"`.

## Technical decisions

- **Layered:** handlers → services → repositories → DB. Domain types in `internal/domain`; no HTTP types in domain.
- **Context:** All repository and service calls take `context.Context` for cancellation and timeouts.
- **Errors:** Handlers return appropriate HTTP status; no centralized error type for this minimal scope.
- **Migrations:** Single SQL file applied at startup from `MIGRATIONS_DIR` (default `migrations/`). For production you’d typically use a migration tool (e.g. golang-migrate) and run them in CI or a job.

## Use of AI

This project was implemented with AI assistance for structure, boilerplate (repos, handlers, Docker), and consistency. All design choices (layers, API shape, env config, single migration file) and the final code were reviewed and kept minimal and focused on the required scope.
