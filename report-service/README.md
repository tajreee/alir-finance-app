# Report service

Income statement, spending per category, and net worth. Written in Java with Spring Boot, uses `report_db`, and listens on port 8004. The API is described in [`contracts/openapi/report-service.v1.yaml`](../contracts/openapi/report-service.v1.yaml).

It owns no data. Everything in its database is a copy, built from the events of `ledger-service`.

Guides: [how reports work](../docs/guides/reports.md), [one event, two queues](../docs/solace/06-fan-out.md), [dead messages](../docs/solace/07-dead-messages.md)

## Commands

From this directory. For running it on Windows, install Java as described in the [ledger README](../ledger-service/README.md#requirements).

```powershell
powershell -ExecutionPolicy Bypass -File dev.ps1 run     # start on Windows; Ctrl+C stops it
powershell -ExecutionPolicy Bypass -File dev.ps1 test    # all tests; needs PostgreSQL and Solace
powershell -ExecutionPolicy Bypass -File dev.ps1 docker  # build and start in Docker
curl.exe -i http://localhost:8004/healthz                # 200 when healthy, 503 when the database is down
```

The tests use a temporary database schema and a temporary message VPN, and never touch real data.

## Settings

| Variable | Required | Meaning |
|---|---|---|
| `DATABASE_URL` | yes | Such as `jdbc:postgresql://localhost:5432/report_db`. `dev.ps1` sets all three from `infra/.env`. |
| `DATABASE_USERNAME`, `DATABASE_PASSWORD` | yes | Database login |
| `USER_SERVICE_JWKS_URL` | yes | Public keys of `user-service`, for checking access tokens |
| `SOLACE_HOST` | no | Broker address, such as `tcp://solace:55555`. Without it, events stay in the queue. |
| `SOLACE_VPN`, `SOLACE_USERNAME`, `SOLACE_PASSWORD` | with `SOLACE_HOST` | Broker login |
| `HTTP_HOST` | no | Listen address. Default `127.0.0.1`, reachable only from this computer. |
| `HTTP_PORT` | no | Default `8004` |

## Layout

| Package in `src/main/java/finance/report` | Responsibility |
|---|---|
| `copies` | The copies of the ledger's data, and the events that change them |
| `reports` | Calculates the reports, and the API |
| `solace` | Reads events |
| `security` | Checks access tokens |
| `web` | Error answers |

The tables are in `src/main/resources/db/migration`. Never edit a file that has already run; add a new one.
