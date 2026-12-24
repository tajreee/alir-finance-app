# Ledger service

Accounts, categories, transactions, transfers, and recurring rules. Written in Java with Spring Boot, owns `ledger_db`, and listens on port 8002. It is the source of truth for money. The API is described in [`contracts/openapi/ledger-service.v1.yaml`](../contracts/openapi/ledger-service.v1.yaml).

Guides: [how the ledger works](../docs/guides/ledger.md), [Spring Boot basics](../docs/guides/spring-boot-basics.md), [reading events](../docs/solace/03-consume-in-java.md), [publishing events](../docs/solace/04-publish-from-java.md)

## Requirements

Java 25, for running it on Windows. In Docker, nothing needs to be installed:

```powershell
winget install --exact --id EclipseAdoptium.Temurin.25.JDK --custom "ADDLOCAL=FeatureMain,FeatureEnvironment,FeatureJavaHome"
```

Maven, the build tool, does not need to be installed. `mvnw.cmd` downloads the right version by itself.

## Commands

From this directory:

```powershell
powershell -ExecutionPolicy Bypass -File dev.ps1 run     # start on Windows; Ctrl+C stops it
powershell -ExecutionPolicy Bypass -File dev.ps1 test    # all tests; needs PostgreSQL and Solace
powershell -ExecutionPolicy Bypass -File dev.ps1 docker  # build and start in Docker
curl.exe -i http://localhost:8002/healthz                # 200 when healthy, 503 when the database is down
```

## Settings

| Variable | Required | Meaning |
|---|---|---|
| `DATABASE_URL` | yes | Such as `jdbc:postgresql://localhost:5432/ledger_db`. `dev.ps1` sets all three from `infra/.env`. |
| `DATABASE_USERNAME`, `DATABASE_PASSWORD` | yes | Database login |
| `USER_SERVICE_JWKS_URL` | yes | Public keys of `user-service`, for checking access tokens |
| `SOLACE_HOST` | no | Broker address, such as `tcp://solace:55555`. Without it, events stay in the outbox. |
| `SOLACE_VPN`, `SOLACE_USERNAME`, `SOLACE_PASSWORD` | with `SOLACE_HOST` | Broker login |
| `HTTP_HOST` | no | Listen address. Default `127.0.0.1`, reachable only from this computer. |
| `HTTP_PORT` | no | Default `8002` |

The tests use a temporary database schema and a temporary message VPN, and never touch real data.

## Layout

| Package in `src/main/java/finance/ledger` | Responsibility |
|---|---|
| `account`, `category`, `transaction` | The API and its rules |
| `recurring` | Recurring rules, and the job that carries them out. [Guide](../docs/guides/recurring.md) |
| `user` | What the ledger knows about users, from events |
| `outbox` | Events waiting to be published |
| `solace` | Reads and sends events |
| `security` | Checks access tokens |
| `web` | Error answers and shared input rules |

The tables are in `src/main/resources/db/migration`. Never edit a file that has already run; add a new one.

## Versions

| What | Version | Security updates until |
|---|---|---|
| Java | 25 (LTS) | At least September 2033 |
| Spring Boot | 4.2 | December 2027 |

Both get fixes regularly. Raise the Spring Boot version in `pom.xml` when a new 4.2.x appears.
