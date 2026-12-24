# Finance App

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

Stop Solace and keep its data with `docker compose -f infra/docker-compose.yml --env-file infra/.env stop`. Adding `-v` to `down` deletes the broker configuration.

The PostgreSQL data is in an unnamed Docker volume, so do not remove that container with `docker rm -v`.

## Check the contracts

```powershell
cd contracts
npx @redocly/cli lint openapi/user-service.v1.yaml openapi/ledger-service.v1.yaml
foreach ($s in Get-ChildItem events\*.schema.json) {
    npx -p ajv-cli@5 -p ajv-formats@2 ajv validate --spec=draft2020 --strict=false -c ajv-formats -s $s.FullName -d "events/examples/$($s.Name.Replace('.schema.json', '.json'))"
}
```

## Guides

- [Set up the Solace broker](docs/solace/01-broker-setup.md)
- [Publish to Solace from Go](docs/solace/02-publish-from-go.md)
- [How login, tokens, and Redis work](docs/guides/login-and-redis.md)
- [How the gateway works](docs/guides/gateway.md)
- [Spring Boot basics](docs/guides/spring-boot-basics.md)
