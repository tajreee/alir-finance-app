# User service

Registration, login, tokens, and profiles. Written in Go, owns `user_db`, and listens on port 8001. The API is described in [`contracts/openapi/user-service.v1.yaml`](../contracts/openapi/user-service.v1.yaml).

## Commands

Run [`infra/setup.ps1`](../README.md) once first. Then, from this directory:

```powershell
powershell -ExecutionPolicy Bypass -File dev.ps1 run    # start; Ctrl+C stops it
powershell -ExecutionPolicy Bypass -File dev.ps1 test   # all tests, including the database ones
powershell -ExecutionPolicy Bypass -File dev.ps1 docker       # build and start in Linux, with Solace
powershell -ExecutionPolicy Bypass -File dev.ps1 test-solace  # Solace tests, in Linux
curl.exe -i http://localhost:8001/healthz               # 200 when healthy, 503 when the database is down
```

To register a user while the service runs, from a second terminal:

```powershell
$user = @{ email = 'ana@example.com'; password = 'a long password'; displayName = 'Ana'; currency = 'IDR'; timezone = 'Asia/Jakarta' }
Invoke-RestMethod -Method Post http://127.0.0.1:8001/api/v1/auth/register -ContentType application/json -Body ($user | ConvertTo-Json)
```

Plain `go test ./...` also works, but skips the PostgreSQL and Redis tests. Those use a temporary schema and temporary keys, and never touch real data.

## Settings

| Variable | Required | Meaning |
|---|---|---|
| `DATABASE_URL` | yes | PostgreSQL connection. `dev.ps1` builds it from `infra/.env`. |
| `REDIS_URL` | yes | Redis connection, for counting attempts |
| `JWT_PRIVATE_KEY_FILE` | yes | Private key that signs access tokens. `dev.ps1` creates it. |
| `HTTP_ADDR` | no | Listen address. Default `127.0.0.1:8001`, reachable only from this computer. |
| `REGISTRATION` | no | `open` or `closed`. Closed refuses new users. Default `open`. |
| `TRUSTED_PROXY` | no | Host name or IP address of the gateway. Only its `X-Forwarded-For` header is believed. |
| `SOLACE_HOST` | no | Broker address, such as `tcp://solace:55555`. Without it, events stay in the outbox. |
| `SOLACE_VPN`, `SOLACE_USERNAME`, `SOLACE_PASSWORD` | with `SOLACE_HOST` | Broker login |
| `TEST_DATABASE_URL`, `TEST_REDIS_URL` | no | Enable the PostgreSQL and Redis tests. |

## Layout

| Path | Responsibility |
|---|---|
| `cmd/user-service` | Starts and stops everything |
| `internal/config` | Reads settings |
| `internal/httpapi` | HTTP requests and responses |
| `internal/users` | Rules for user accounts and profiles, independent of HTTP and the database |
| `internal/auth` | Login, refresh, logout, and making and checking access tokens. [Guide](../docs/guides/login-and-redis.md) |
| `internal/ratelimit` | Counts attempts in Redis |
| `internal/password` | Password hashing with Argon2id |
| `internal/outbox` | Events waiting to be published, and the worker that sends them |
| `internal/solace` | Sends events to Solace. Compiled only in Linux, with the `solace` build tag. [Guide](../docs/solace/02-publish-from-go.md) |
| `internal/postgres` | Database access and migrations |

Migrations run at startup. Never edit one that has already run; add a new file instead.
