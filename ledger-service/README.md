# Ledger service

Accounts, categories, transactions, and transfers. Written in Java with Spring Boot, owns `ledger_db`, and listens on port 8002. It is the source of truth for money. [How a Spring Boot service works](../docs/guides/spring-boot-basics.md)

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
powershell -ExecutionPolicy Bypass -File dev.ps1 test    # all tests; needs PostgreSQL
powershell -ExecutionPolicy Bypass -File dev.ps1 docker  # build and start in Docker
curl.exe -i http://localhost:8002/healthz                # 200 when healthy, 503 when the database is down
```

## Settings

| Variable | Required | Meaning |
|---|---|---|
| `DATABASE_URL` | yes | Such as `jdbc:postgresql://localhost:5432/ledger_db`. `dev.ps1` sets all three from `infra/.env`. |
| `DATABASE_USERNAME`, `DATABASE_PASSWORD` | yes | Database login |
| `HTTP_HOST` | no | Listen address. Default `127.0.0.1`, reachable only from this computer. |
| `HTTP_PORT` | no | Default `8002` |

## Versions

| What | Version | Security updates until |
|---|---|---|
| Java | 25 (LTS) | At least September 2033 |
| Spring Boot | 4.2 | December 2027 |

Both get fixes regularly. Raise the Spring Boot version in `pom.xml` when a new 4.2.x appears.
