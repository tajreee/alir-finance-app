# Finance App

A personal finance tracker built as Go and Java microservices. See [the plan](docs/PLAN.md) for the architecture and build order.

## Local setup

You need Docker Desktop running and a PostgreSQL container. Its name is set by `POSTGRES_CONTAINER` in `infra/.env` and defaults to `postgres`.

```powershell
powershell -ExecutionPolicy Bypass -File infra\setup.ps1
```

This is safe to repeat. It generates passwords in `infra/.env`, starts PostgreSQL, creates one database per service, and starts Solace.

| What | From Windows | From a container |
|---|---|---|
| PostgreSQL | `localhost:5432` | `host.docker.internal:5432` |
| Solace messaging | `localhost:55554` | `solace:55555` on network `finance` |
| Solace manager UI | http://localhost:8081 | |

Stop Solace and keep its data with `docker compose -f infra/docker-compose.yml --env-file infra/.env stop`. Adding `-v` to `down` deletes the broker configuration.

The PostgreSQL data is in an unnamed Docker volume, so do not remove that container with `docker rm -v`.

## Check the contracts

```powershell
cd contracts
npx @redocly/cli lint openapi/user-service.v1.yaml
npx -p ajv-cli@5 -p ajv-formats@2 ajv validate --spec=draft2020 -c ajv-formats -s events/user.account.registered.v1.schema.json -d events/examples/user.account.registered.v1.json
```

## Solace tasks

Search the repository for `TODO(solace` to see what is left. Start with [solace-1](docs/solace/01-broker-setup.md).
