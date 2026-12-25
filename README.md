# Alir

A personal finance tracker built as Go and Java microservices. See [the plan](docs/PLAN.md) for the architecture and build order.

## Local setup

You need Docker Desktop running and a PostgreSQL container. Its name is set by `POSTGRES_CONTAINER` in `infra/.env` and defaults to `postgres`.

```powershell
powershell -ExecutionPolicy Bypass -File infra\setup.ps1
```

This is safe to repeat. It generates passwords in `infra/.env`, starts PostgreSQL, creates one database per service, and starts Redis and Solace. Run it again after pulling changes, because it also adds new settings.

| What | From Windows | From a container |
|---|---|---|
| PostgreSQL | `localhost:5432` | `host.docker.internal:5432` |
| Redis | `localhost:6379` | `redis:6379` on network `finance` |
| Solace messaging | `localhost:55554` | `solace:55555` on network `finance` |
| Gateway, for all API requests | http://localhost:8000 | `gateway:8000` on network `finance` |
| Solace manager UI | http://localhost:8081 | |

After you have set up the broker with the [first Solace guide](docs/solace/01-broker-setup.md), add what later phases need. This is safe to repeat:

```powershell
powershell -ExecutionPolicy Bypass -File infra\solace\update.ps1
```

Stop Solace and keep its data with `docker compose -f infra/docker-compose.yml --env-file infra/.env stop`. Adding `-v` to `down` deletes the broker configuration.

The PostgreSQL data is in an unnamed Docker volume, so do not remove that container with `docker rm -v`.

## Start the services

After the setup, build and start each service. The first time takes a few minutes:

```powershell
powershell -ExecutionPolicy Bypass -File user-service\dev.ps1 docker
powershell -ExecutionPolicy Bypass -File ledger-service\dev.ps1 docker
powershell -ExecutionPolicy Bypass -File budget-service\dev.ps1 docker
powershell -ExecutionPolicy Bypass -File report-service\dev.ps1 docker
powershell -ExecutionPolicy Bypass -File gateway\dev.ps1 docker
```

Clients use only the gateway, on http://localhost:8000. After a restart of the computer, this is enough:

```powershell
docker start postgres finance-redis finance-solace finance-user-service finance-ledger-service finance-budget-service finance-report-service finance-gateway
```

## Start the web app

See [web/README.md](web/README.md). In short, in the folder `web`: `npm.cmd install`, then `npm.cmd run dev`, then open http://localhost:5173.

## Run it on a server

The files are in `infra/server` ([guide](docs/guides/server.md)). GitHub tests every change and brings it to the server ([guide](docs/guides/ci-cd.md)).

## Check the contracts

```powershell
cd contracts
npx @redocly/cli lint openapi/user-service.v1.yaml openapi/ledger-service.v1.yaml openapi/budget-service.v1.yaml openapi/report-service.v1.yaml
foreach ($s in Get-ChildItem events\*.schema.json) {
    npx -p ajv-cli@5 -p ajv-formats@2 ajv validate --spec=draft2020 --strict=false -c ajv-formats -s $s.FullName -d "events/examples/$($s.Name.Replace('.schema.json', '.json'))"
}
```

## Guides

- [Set up the Solace broker](docs/solace/01-broker-setup.md)
- [Publish to Solace from Go](docs/solace/02-publish-from-go.md)
- [Read Solace events in Java](docs/solace/03-consume-in-java.md)
- [Publish to Solace from Java](docs/solace/04-publish-from-java.md)
- [Read Solace events in Go](docs/solace/05-consume-in-go.md)
- [One event, two queues](docs/solace/06-fan-out.md)
- [Dead messages: find, fix, send again](docs/solace/07-dead-messages.md)
- [Add a new event to a running system](docs/solace/adding-an-event.md)
- [How login, tokens, and Redis work](docs/guides/login-and-redis.md)
- [How the gateway works](docs/guides/gateway.md)
- [Spring Boot basics](docs/guides/spring-boot-basics.md)
- [How the ledger works](docs/guides/ledger.md)
- [How recurring transactions work](docs/guides/recurring.md)
- [How budgets work](docs/guides/budgets.md)
- [How reports work](docs/guides/reports.md)
- [How the web app works](docs/guides/frontend.md)
- [Accounts and transactions in the web app](docs/guides/frontend-accounts-and-transactions.md)
- [The overview and budgets in the web app](docs/guides/frontend-overview-and-budgets.md)
- [Recurring payments, reports and settings in the web app](docs/guides/frontend-recurring-reports-settings.md)
- [Running Alir on a server](docs/guides/server.md)
- [From a push to the server: tests and deployment](docs/guides/ci-cd.md)
