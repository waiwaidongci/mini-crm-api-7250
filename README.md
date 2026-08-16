# Mini CRM API

A small CRM API built with Go 1.26, Gin, and PostgreSQL. It manages users, roles,
customers, contacts, follow-up records, tags, and sales stages.

## Quick Start

```bash
go mod tidy
go test ./...
go run ./cmd/migrate
go run ./cmd/api
```

The API listens on `:18104` by default.

## Default Users

The migration command creates these users with password `password123`:

| Username | Role |
| --- | --- |
| `manager` | manager |
| `alice` | sales |
| `bob` | sales |

## Configuration

| Environment variable | Default |
| --- | --- |
| `DB_URL` | `postgres://postgres:postgres@127.0.0.1:55432/mini_crm?sslmode=disable` |
| `HTTP_ADDR` | `:18104` |
| `JWT_SECRET` | `mini-crm-local-secret` |
| `TOKEN_TTL` | `24h` |
| `GIN_MODE` | `debug` |

## Main Endpoints

All endpoints except login and health require a bearer token:

```text
GET    /healthz
POST   /api/v1/auth/login
GET    /api/v1/auth/me
GET    /api/v1/stages
GET    /api/v1/tags
GET    /api/v1/customers
POST   /api/v1/customers
GET    /api/v1/customers/:id
PATCH  /api/v1/customers/:id
POST   /api/v1/customers/:id/contacts
GET    /api/v1/customers/:id/contacts
POST   /api/v1/customers/:id/followups
GET    /api/v1/customers/:id/followups
GET    /api/v1/stats/stages
GET    /api/v1/users
POST   /api/v1/tags
POST   /api/v1/customers/:id/assign
```

Manager-only endpoints are `GET /api/v1/users`, `POST /api/v1/tags`, and
`POST /api/v1/customers/:id/assign`.

## Authorization Model

- Sales users can list and read only customers where they are the owner.
- Managers can list and read all customers.
- Manager-only operations are checked by Gin middleware and checked again in the
  service layer.
- Customer-specific contact and follow-up operations repeat the owner check in
  the service layer.
