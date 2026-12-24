# Budget service

Monthly limits per category, and alerts at 80% and 100%. Written in Go, owns `budget_db`, and listens on port 8003. The API is described in [`contracts/openapi/budget-service.v1.yaml`](../contracts/openapi/budget-service.v1.yaml).

Guides: [how budgets work](../docs/guides/budgets.md), [reading Solace events in Go](../docs/solace/05-consume-in-go.md)

## Commands

From this directory:

```powershell
powershell -ExecutionPolicy Bypass -File dev.ps1 docker       # build and start in Linux, with Solace
powershell -ExecutionPolicy Bypass -File dev.ps1 test         # all tests except the Solace ones; needs PostgreSQL
powershell -ExecutionPolicy Bypass -File dev.ps1 test-solace  # Solace tests, in Linux
powershell -ExecutionPolicy Bypass -File dev.ps1 run          # start on Windows, without Solace
curl.exe -i http://localhost:8003/healthz                     # 200 when healthy, 503 when the database is down
```

The tests use a temporary database schema and a temporary message VPN, and never touch real data.

## Settings

| Variable | Required | Meaning |
|---|---|---|
| `DATABASE_URL` | yes | PostgreSQL connection. `dev.ps1` builds it from `infra/.env`. |
| `USER_SERVICE_JWKS_URL` | yes | Public keys of `user-service`, for checking access tokens |
| `HTTP_ADDR` | no | Listen address. Default `127.0.0.1:8003`, reachable only from this computer. |
| `SOLACE_HOST` | no | Broker address, such as `tcp://solace:55555`. Without it, events stay in the queue. |
| `SOLACE_VPN`, `SOLACE_USERNAME`, `SOLACE_PASSWORD` | with `SOLACE_HOST` | Broker login |
| `TEST_DATABASE_URL` | no | Enables the PostgreSQL tests |

## Layout

| Path | Responsibility |
|---|---|
| `cmd/budget-service` | Starts and stops everything |
| `internal/budgets` | Rules for budgets, independent of HTTP and the database |
| `internal/events` | Reads the ledger's events, and decides what happens to each message |
| `internal/solace` | Receives messages. Compiled only in Linux, with the `solace` build tag |
| `internal/postgres` | Database access and migrations |
| `internal/httpapi` | HTTP requests and responses |
| `internal/token` | Checks access tokens |
| `internal/config` | Reads settings |

Migrations run at startup. Never edit one that has already run; add a new file instead.
