# User service

Registration, login, tokens, and profiles. Written in Go, owns `user_db`, and listens on port 8001. The API is described in [`contracts/openapi/user-service.v1.yaml`](../contracts/openapi/user-service.v1.yaml).

## Commands

Run [`infra/setup.ps1`](../README.md) once first. Then, from this directory:

```powershell
powershell -ExecutionPolicy Bypass -File dev.ps1 run    # start; Ctrl+C stops it
powershell -ExecutionPolicy Bypass -File dev.ps1 test   # all tests, including the database ones
curl.exe -i http://localhost:8001/healthz               # 200 when healthy, 503 when the database is down
```

Plain `go test ./...` also works, but skips the database tests. Those tests use a temporary schema and never touch real data.

## Settings

| Variable | Required | Meaning |
|---|---|---|
| `DATABASE_URL` | yes | PostgreSQL connection. `dev.ps1` builds it from `infra/.env`. |
| `HTTP_ADDR` | no | Listen address. Default `127.0.0.1:8001`, reachable only from this computer. |
| `TEST_DATABASE_URL` | no | Enables the database tests. |

## Layout

| Path | Responsibility |
|---|---|
| `cmd/user-service` | Starts and stops everything |
| `internal/config` | Reads settings |
| `internal/httpapi` | HTTP requests and responses |
| `internal/postgres` | Database access and migrations |

Migrations run at startup. Never edit one that has already run; add a new file instead.
