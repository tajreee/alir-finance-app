# Spring Boot basics, for someone who has seen the Go services

This explains the frame of `ledger-service`: how it starts, connects to its database, and reports its health. What it does with money is in [the ledger guide](ledger.md).

## The biggest difference from Go

In the Go services, `main.go` creates everything by hand: read the settings, open the database, register the addresses, start the server.

Spring Boot does this for you. Compare the whole `main` of the ledger:

```java
@SpringBootApplication
public class LedgerApplication {
    public static void main(String[] args) {
        SpringApplication.run(LedgerApplication.class, args);
    }
}
```

`@SpringBootApplication` makes Spring look at two things:

1. **Which libraries are in `pom.xml`?** There is a web library, so start a web server. There is a PostgreSQL driver, so prepare a database connection.
2. **What does `application.yaml` say?** Use that port and that database.

This is called **auto-configuration**. It saves work, but you have to know that it happens: in Go you can read every step, in Spring many steps are hidden.

| Job | `user-service` (Go) | `ledger-service` (Java) |
|---|---|---|
| List of libraries | `go.mod` | `pom.xml` |
| Build tool | `go` | Maven, through `mvnw.cmd` |
| Reading settings | `internal/config/config.go` | `application.yaml` |
| Starting everything | `cmd/user-service/main.go` | `LedgerApplication.java` plus auto-configuration |
| Health check | Written by hand | The `actuator` library |
| Result | One program | One `.jar` file, which needs Java to run |

## The files

Read them in this order:

| File in `ledger-service/` | Job |
|---|---|
| `pom.xml` | Libraries. The `parent` part chooses versions that work together, so most libraries have no version number |
| `src/main/resources/application.yaml` | Settings |
| `src/main/java/finance/ledger/LedgerApplication.java` | Starts the service |
| `src/test/java/finance/ledger/HealthTest.java` | Tests of the health check |
| `Dockerfile` | Builds the `.jar` with Maven, then copies it to an image that only has the Java runtime |

`src/main` and `src/test` are Maven's standard folders. The folder `finance/ledger` matches the package name at the top of each file, which Java requires.

## Settings and passwords

`application.yaml` contains no passwords. `${DATABASE_PASSWORD}` means: take the value from an environment variable. `dev.ps1` reads it from `infra/.env`, as in the other services. If the variable is missing, the service does not start.

## The health check

`GET /healthz` asks PostgreSQL whether it answers:

| Answer | Meaning |
|---|---|
| `200` and `{"status":"UP"}` | Everything works |
| `503` and `{"status":"DOWN"}` | The database cannot be reached |

The `actuator` library can show much more, including settings and memory contents. That would be dangerous, so `application.yaml` opens only the health check, and a test makes sure that the rest stays closed.

## Try it

```powershell
cd ledger-service
powershell -ExecutionPolicy Bypass -File dev.ps1 docker
curl.exe -i http://localhost:8002/healthz
```

**Experiments**

1. Run `docker stop postgres` and ask for the health again. Then run `docker start postgres`. Does the ledger recover by itself?
2. Open http://localhost:8000/healthz and then http://localhost:8002/healthz. They come from two different programs. Which ones?
3. Open http://localhost:8002/api/v1/accounts and then http://localhost:8000/api/v1/accounts. Both say `401`. Who refuses you in each case?
