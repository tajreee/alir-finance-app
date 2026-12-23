# Gateway

The single entry point for clients. Written in Go, owns no data, and listens on port 8000. It checks access tokens and passes each request on to the service that is responsible for it. [How it works](../docs/guides/gateway.md)

## Commands

From this directory:

```powershell
powershell -ExecutionPolicy Bypass -File dev.ps1 docker  # build and start in Docker
powershell -ExecutionPolicy Bypass -File dev.ps1 run     # start on Windows; Ctrl+C stops it
powershell -ExecutionPolicy Bypass -File dev.ps1 test    # all tests
```

Start `user-service` too, with its own `dev.ps1 docker`. Run both the same way: a gateway on Windows with `user-service` in Docker works, but the login limits then count all callers as one.

## Settings

| Variable | Required | Meaning |
|---|---|---|
| `USER_SERVICE_URL` | yes | Address of `user-service`, such as `http://user-service:8001` |
| `HTTP_ADDR` | no | Listen address. Default `127.0.0.1:8000`, reachable only from this computer. |

## Layout

| Path | Responsibility |
|---|---|
| `cmd/gateway` | Starts and stops everything |
| `internal/config` | Reads settings |
| `internal/proxy` | Which address goes to which service, which ones need a token, and how requests are passed on |
| `internal/token` | Checks access tokens with the public keys of `user-service` |
