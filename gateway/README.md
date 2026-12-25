# Gateway

The single entry point for clients. Written in Go, owns no data, and listens on port 8000. It limits requests, checks access tokens, and passes each request on to the service that is responsible for it. [How it works](../docs/guides/gateway.md)

## Commands

From this directory:

```powershell
powershell -ExecutionPolicy Bypass -File dev.ps1 docker  # build and start in Docker
powershell -ExecutionPolicy Bypass -File dev.ps1 run     # start on Windows; Ctrl+C stops it
powershell -ExecutionPolicy Bypass -File dev.ps1 test    # all tests; needs Redis
```

Start the other services too, each with its own `dev.ps1 docker`. Run `user-service` the same way as the gateway: a gateway on Windows with `user-service` in Docker works, but the login limits then count all callers as one.

## Settings

| Variable | Required | Meaning |
|---|---|---|
| `USER_SERVICE_URL` | yes | Address of `user-service`, such as `http://user-service:8001` |
| `REDIS_URL` | yes | Redis connection, for counting requests |
| `CORS_ALLOWED_ORIGINS` | no | Websites that may use the API from a browser, separated by commas. Empty means none. |
| `TRUSTED_PROXY` | no | Host name or IP address of the web server in front of the gateway. Only its `X-Forwarded-For` header is believed. |
| `LEDGER_SERVICE_URL` | yes | Address of `ledger-service`, such as `http://ledger-service:8002` |
| `BUDGET_SERVICE_URL` | yes | Address of `budget-service`, such as `http://budget-service:8003` |
| `REPORT_SERVICE_URL` | yes | Address of `report-service`, such as `http://report-service:8004` |
| `HTTP_ADDR` | no | Listen address. Default `127.0.0.1:8000`, reachable only from this computer. |

## Layout

| Path | Responsibility |
|---|---|
| `cmd/gateway` | Starts and stops everything |
| `internal/config` | Reads settings |
| `internal/proxy` | Which address goes to which service, which ones need a token, and how requests are passed on |
| `internal/ratelimit` | Counts requests in Redis |
| `internal/token` | Checks access tokens with the public keys of `user-service` |
