# iam box

**Single entrypoint for application access rights management**

Lightweight, self-contained authorization service with REST API and CLI interfaces.

## Features

- ✅ Role-Based Access Control (RBAC)
- ✅ Wildcard permissions (e.g. "user can delete ANY invoice")
- ✅ Audit logging of every decision
- ✅ REST API + CLI interface (same binary)
- ✅ API-key authentication with separate read/write roles
- ✅ PostgreSQL storage
- ✅ Docker-ready

## Quick Start

### Docker Compose

The service refuses to start without an API key, so set one first:

```bash
git clone https://github.com/awayneff/iam-box
cd iam-box
export IAM_API_KEY="$(openssl rand -hex 32)"
docker compose up -d --build
```

The API is then available at `http://localhost:8080`. The key you exported is
required on every request except `/_core/health`.

### Build and run the binary

```bash
cd iam-box/go
go build -o iam-box main.go
IAM_API_KEY=dev-secret ./iam-box server --port 8080
```

## Authentication

Every API request except the health check must present a key, either as a
bearer token or as the `X-API-Key` header:

```bash
curl -H "Authorization: Bearer $IAM_API_KEY" ...
# or
curl -H "X-API-Key: $IAM_API_KEY" ...
```

Two roles are supported:

| Role | Configuration | Can do |
|------|---------------|--------|
| **admin** | `--api-key` / `IAM_API_KEY` (required) | Read and write: grant, revoke, check, list |
| **read** | `--read-api-key` / `IAM_READ_API_KEY` (optional) | Read only: check, list permissions, list decisions |

Writes (grant/revoke) always require the admin key. Reads accept either key.
If no read key is configured, the admin key is required for reads too. Keys are
compared in constant time, and an empty admin key makes the server refuse to
start.

## Usage

### Start API Server

```bash
IAM_API_KEY=secret ./iam-box server --port 8080 --db-host localhost
```

### CLI Commands

The CLI talks directly to PostgreSQL and does not use the HTTP API, so it does
not need an API key.

```bash
# Grant permission on a specific invoice
./iam-box grant alice delete invoice 123

# Grant permission on ALL invoices (wildcard)
./iam-box grant alice delete invoice
# or: ./iam-box grant alice delete invoice null

# Check permission
./iam-box check alice delete invoice 123

# Revoke a specific permission
./iam-box revoke alice delete invoice 123

# Revoke a wildcard permission
./iam-box revoke alice delete invoice

# List all permissions with pagination
./iam-box list --limit 20 --offset 0

# List a user's permissions
./iam-box list-user alice --limit 20 --offset 0

# [not implemented] View audit log from the CLI
./iam-box audit alice
```

`grant` is idempotent: granting a permission the user already has reports
"Permission already exists" instead of creating a duplicate.

## API Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/api/v1/permissions/grant` | admin | Grant permission |
| POST | `/api/v1/permissions/can` | read | Check permission |
| DELETE | `/api/v1/permissions/revoke` | admin | Revoke permission |
| GET | `/api/v1/permissions/{user_id}` | read | List user permissions |
| GET | `/api/v1/decisions/` | read | List audit log |
| GET | `/_core/health` | public | Health check |

### Response shapes

```jsonc
// POST /permissions/can
{ "allowed": true }

// POST /permissions/grant
// 201 when created, 200 when the permission already existed
{ "message": "permission created" }

// GET /permissions/{user_id}
{ "permissions": [ /* ... */ ], "count": 1 }

// GET /decisions/
{ "decisions": [ /* ... */ ], "count": 1 }
```

Pagination uses `limit` (1-1000, default 100) and `offset` (>= 0). Out-of-range
values return `400 Bad Request`.

## Configuration

### Flags

```bash
--db-host      Database host (default: localhost)
--db-user      Database user (default: iam_user)
--db-password  Database password (default: iam_password)
--db-name      Database name (default: iam_db)
--db-port      Database port (default: 5432)
--db-sslmode   Database ssl mode (default: disable)
--api-key      Admin API key (required by the server)
--read-api-key Read-only API key (optional)
--port         API port (default: 8080)
```

### Environment Variables

Every flag has a matching environment variable. Flags take precedence.

```bash
export IAM_DB_HOST=postgres.example.com
export IAM_DB_PASSWORD=secret
export IAM_DB_SSLMODE=require
export IAM_API_KEY=admin-secret
export IAM_READ_API_KEY=read-secret
export IAM_PORT=9090
./iam-box server
```

## Database Schema

```sql
CREATE TABLE permissions (
    id SERIAL PRIMARY KEY,
    user_id TEXT NOT NULL,
    action TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id TEXT,              -- NULL means "all resources"
    granted_at TIMESTAMP DEFAULT NOW(),
    created_by TEXT
);

CREATE TABLE decisions (
    id SERIAL PRIMARY KEY,
    user_id TEXT NOT NULL,
    action TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id TEXT,
    allowed BOOLEAN NOT NULL,
    reason TEXT,
    timestamp TIMESTAMP DEFAULT NOW()
);

-- NULL resource_id is treated as its own distinct value so duplicate wildcard
-- grants (including concurrent ones) cannot be inserted.
CREATE UNIQUE INDEX idx_permissions_unique
    ON permissions (user_id, action, resource_type, COALESCE(resource_id, ''));
```

The schema is applied automatically on startup through GORM; `init.sql` only
runs when Docker initialises a fresh database volume.

## Examples

### Grant and check via API

```bash
KEY=dev-secret

# Grant
curl -X POST http://localhost:8080/api/v1/permissions/grant \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d '{"user_id":"alice","action":"delete","resource_type":"invoice","resource_id":"123"}'

# Check
curl -X POST http://localhost:8080/api/v1/permissions/can \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d '{"user_id":"alice","action":"delete","resource_type":"invoice","resource_id":"123"}'

# Response: {"allowed":true}
```

### Wildcard permissions

Omit `resource_id` (or send `null`) to grant access to every resource of that
type:

```bash
curl -X POST http://localhost:8080/api/v1/permissions/grant \
  -H "Authorization: Bearer $KEY" \
  -H "Content-Type: application/json" \
  -d '{"user_id":"alice","action":"delete","resource_type":"invoice"}'
```

A wildcard grant satisfies both specific and wildcard checks.

## Testing

```bash
cd go
go test ./...
```

Tests run against an in-memory SQLite database and cover wildcard/exact
matching, idempotent grants, the unique index, revoke, audit logging, API-key
guards, and pagination bounds.

## Tech Stack

- **Go** — core language
- **Cobra** — CLI framework
- **Chi** — HTTP router
- **GORM** — ORM
- **PostgreSQL** — database
- **SQLite (test only)** — in-memory test database

## Note

This project is in an early stage of development.
