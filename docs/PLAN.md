# Finance App: Architecture and Build Plan

Status: approved. Phase 0 is complete. Phase 1 (identity) was completed on 2026-12-23 and phase 2 (gateway) on 2026-12-24. Phase 3 (ledger) was completed on 2026-12-24 too. Phase 4 (recurring transactions) was completed on 2026-12-24. Phase 5 (budgets) was completed on 2026-12-24. Phase 6 (reports) was completed on 2026-12-24, and with it the backend. Phase 7 (frontend) was completed on 2026-12-25, following the [design](../design/README.md). With it, all v1 features work in the browser. The app runs locally with `npm run dev`. The files for a server with HTTPS are ready in `infra/server` ([guide](guides/server.md)); it will run on your Oracle Cloud server, and GitHub Actions brings each change there ([guide](guides/ci-cd.md)).

## 1. Goals

- Track personal finances: accounts, income, expenses, and transfers.
- V1 features: financial reports, budgets with alerts, recurring transactions.
- Multi-user, with every user seeing only their own data.
- Learn microservices in Go and Java/Spring Boot, using REST and Solace.

Not in v1: bank statement import, household sharing, currency conversion, email or push notifications, and account deletion.

## 2. Services

| Service | Language | Port | Owns | Responsibility |
|---|---|---|---|---|
| `gateway` | Go | 8000 | nothing | Single entry point: routing, CORS, rate limiting, first token check |
| `user-service` | Go | 8001 | `user_db` | Registration, login, tokens, profile (currency, timezone) |
| `ledger-service` | Java | 8002 | `ledger_db` | Accounts, categories, transactions, transfers, recurring rules |
| `budget-service` | Go | 8003 | `budget_db` | Monthly limits per category, in-app alerts |
| `report-service` | Java | 8004 | `report_db` | Income statement, category spending, net worth |

`ledger-service` is the source of truth for money. Budget and report keep their own read copies, built from ledger events, so they still answer when the ledger is down.

Recurring transactions live inside `ledger-service`. A separate scheduler service would only need to call back into the ledger for everything it does.

```
             client
               | REST
            gateway
   +-----------+-----------+------------+
   |           |           |            |
 user        ledger      budget       report
   |          ^   |        ^            ^
   |  user    |   | ledger |            |
   +--events--+   +-events-+------------+
            (all events go through Solace)
```

Local infrastructure: your existing PostgreSQL container, with a separate database and credentials per service, and one Redis and one Solace broker run by Docker Compose.

Redis holds only data that may be lost, such as counters that limit login attempts. Anything that must survive a restart is stored in PostgreSQL.

## 3. Communication

**REST** is for anything a client waits on. Paths are versioned (`/api/v1/...`), contracts are OpenAPI files, and errors use the RFC 9457 problem format. Every call has a timeout. Only idempotent calls are retried.

**Solace** is for facts that other services react to. V1 has no synchronous calls between business services, except fetching the token verification keys from `user-service`.

### Topics

Pattern: `finance/{domain}/{entity}/{action}/v{n}`

| Topic | Publisher | Consumers | Purpose |
|---|---|---|---|
| `finance/user/account/registered/v1` | user | ledger | Create default categories |
| `finance/user/account/updated/v1` | user | ledger | Keep the timezone up to date, for recurring transactions |
| `finance/ledger/transaction/{created,updated,deleted}/v1` | ledger | budget, report | Update budget usage and reports |
| `finance/ledger/account/changed/v1` | ledger | report | Net worth |
| `finance/ledger/category/changed/v1` | ledger | budget, report | Names and types |

### Queues

One durable queue per consuming service, with topic subscriptions attached:

- `q.ledger.user-events`
- `q.budget.ledger-events`
- `q.report.ledger-events`

Each queue has a maximum redelivery count and a dead message queue.

### Delivery rules

- **Transactional outbox:** the publisher saves the event in the same database transaction as the change. A background worker then sends it to Solace and marks it sent once the broker acknowledges it.
- **Idempotent consumers:** delivery is at least once, so duplicates will happen. Each event has an `eventId`. Consumers either record the ones they have handled, or only accept a higher `version` than the one they hold.
- **Ordering:** each event carries the full current state and a `version`. Consumers ignore versions older than the one they hold. Deletes leave a tombstone so a late update cannot bring a record back.
- **Acknowledge last:** a consumer acknowledges only after its own database commit.

## 4. Domain rules

- Money is an integer in minor units plus an ISO 4217 currency code. Never floating point.
- V1 uses one currency per user, chosen at registration.
- A transaction date is a calendar date with no time, so it never shifts month with a timezone.
- Transfers between a user's own accounts are neither income nor expense.
- Accounts are assets (cash, bank, e-wallet) or liabilities (credit card, loan). Net worth is assets minus liabilities.
- Creating a transaction accepts an `Idempotency-Key`, so a retry cannot record it twice.
- A recurring rule can produce only one transaction per date, enforced by a primary key. The day starts at midnight in the user's timezone.
- A budget month starts on the 1st. Budget alerts fire once per month at 80% and once at 100%. A new limit can fire again.

## 5. Security

- Passwords are hashed with Argon2id.
- Access tokens are short-lived RS256 JWTs. Refresh tokens rotate and are stored hashed. Using one twice ends the session.
- The gateway limits requests per IP address. Login, registration, and token refresh have stricter limits in `user-service`. The counters are in Redis.
- Only listed websites may use the API from a browser (CORS). Locally that is the web app on http://localhost:5173.
- Only `user-service` holds the signing key. The others verify using its public keys (JWKS).
- **Every service verifies the token itself** and does not trust the gateway blindly.
- User identity comes only from the token, never from a request body or query. Every query filters by user ID.
- Each service has its own database user and its own Solace user, limited to the topics and queues it needs.
- Secrets live in an untracked `.env`, with a committed `.env.example`.
- Logs never contain tokens, passwords, amounts, or transaction descriptions.
- Local development uses plain HTTP inside Docker. TLS is required before any deployment.

## 6. Solace work

You did tasks 1 and 2 yourself. From task 3 on, the code is written for you, together with a guide that explains the code, the broker configuration, and the message flow.

| # | Where | Task | What you learn |
|---|---|---|---|
| 1 | Broker manager UI ([guide](solace/01-broker-setup.md)) | Create the message VPN, users, queues, and subscriptions. Send a test message with "Try Me!" | VPNs, topics compared with queues, ACLs |
| 2 | `user-service` (Go, [guide](solace/02-publish-from-go.md)) | Connect, and publish `registered` with a persistent publisher | Connections, guaranteed delivery, publish acknowledgement |
| 3 | `ledger-service` (Java, [guide](solace/03-consume-in-java.md)) | Consume `q.ledger.user-events` and create categories | Consumer flows, client acknowledgement, redelivery |
| 4 | `ledger-service` (Java, [guide](solace/04-publish-from-java.md)) | Publish transaction, account, and category events | Publishing from Java, acknowledgement callbacks |
| 5 | `budget-service` (Go, [guide](solace/05-consume-in-go.md)) | Consume `q.budget.ledger-events` | Persistent receivers, wildcard subscriptions |
| 6 | `report-service` (Java, [guide](solace/06-fan-out.md)) | Consume `q.report.ledger-events` | Fan-out: one event reaching two queues |
| 7 | Broker and consumers ([guide](solace/07-dead-messages.md)) | Force a failure, then inspect and recover the message from the dead message queue | Poison messages, operations |

### Constraints found in the Solace docs

- **The Go API is not supported natively on Windows**, only through WSL2. It wraps a C library using cgo. The Go services will therefore run in Linux containers. The Solace adapter sits behind a `solace` build tag, so all other code still builds and tests directly on Windows.
- Use a Debian-based Go image. Solace recommends against Go versions newer than 1.22.4 on Alpine.
- The Solace starters for Spring Boot follow new Spring Boot versions with a delay. We use the plain library `sol-jcsmp` instead, which does not depend on Spring.
- The broker manager normally uses port 8080, but Jenkins already uses it on this machine. It is published on 8081 instead.

For Java we use JCSMP, the plain Java API, because it shows how Solace works. JMS is the standard API that also works with other brokers, and the Spring Cloud Stream binder hides most of the concepts. To find out what your job uses, look in a `pom.xml` or `build.gradle` there for `sol-jcsmp` or `solace-java-spring-boot-starter` (JCSMP), `sol-jms` or `solace-jms-spring-boot-starter` (JMS), or `spring-cloud-starter-stream-solace` (Spring Cloud Stream).

References:
- [Go API guide](https://docs.solace.com/API/API-Developer-Guide-Go/Go-API-Dev-Guide.htm)
- [Go supported environments](https://docs.solace.com/API/API-Developer-Guide-Go/Go-API-supported-Environments.htm)
- [Solace Spring Boot](https://github.com/SolaceProducts/solace-spring-boot)
- [Broker on Docker for Windows](https://docs.solace.com/Software-Broker/SW-Broker-Set-Up/Containers/Set-Up-Docker-Container-Windows.htm)

## 7. Repository layout

```
finance-web/
  contracts/
    openapi/          one file per service
    events/           JSON Schema per event and version
  infra/              setup script, Compose file for Solace, database init
  docs/
  gateway/
  user-service/
  ledger-service/
  budget-service/
  report-service/
```

Services share contracts only, never code.

## 8. Build order

Each phase ends with something that runs.

| Phase | Work | Done when |
|---|---|---|
| 0. Foundation | Git, service databases, Solace, first contracts | PostgreSQL and Solace are both ready (solace-1) |
| 1. Identity | `user-service`: register, login, refresh, profile, JWKS, outbox | A user can register, log in, and read their profile. Events reach Solace (solace-2) |
| 2. Gateway | Routing, token check, rate limiting, CORS | The phase 1 flow works through port 8000 |
| 3. Ledger | Accounts, categories, transactions, transfers, outbox | Balances are correct, and a user cannot reach another user's data. Events flow both ways (solace-3, solace-4) |
| 4. Recurring | Rules and a job that runs every few minutes | Running the job twice creates no duplicates |
| 5. Budgets | Limits, usage, alerts | A new expense raises an alert (solace-5) |
| 6. Reports | Income statement, category spending, net worth | Totals match the ledger (solace-6, solace-7) |
| 7. Frontend | Prototype in FigCraft, then build it with Vue | All v1 features work in the browser |

Testing: unit tests for domain rules, integration tests against a real PostgreSQL container, and contract tests against `contracts/`. From phase 3 on, each service also tests that one user cannot read another's data.

## 9. Open decisions

None at the moment.

### Decided

- **Where the app runs (2026-12-25):** your own server at Oracle Cloud, with tests and deployment by GitHub Actions.
- **Savings and category icons (2026-12-25):** stored in the ledger, so every device shows the same.
- **Name (2026-12-25):** Alir, Indonesian for "flow". The repository and the services keep their names.
- **Design (2026-12-25):** version B of the prototype, with both themes.
- **Frontend (2026-12-25):** Vue, in English, designed for a computer first, with a light and a dark theme.
- **Budget month (2026-12-24):** starts on the 1st, not on payday.
- **Database access in `budget-service` (2026-12-24):** pgx, like `user-service`.
- **Currency (2026-12-24):** rupiah only. Every user keeps one currency, and v1 has no second one for dollars.
- **Java (2026-12-24):** Java 25, the newest version with long-term support. Java 27 is newer, but its updates end in March 2027.
- **Spring Boot (2026-12-24):** 4.2, supported until December 2027.
- **Timezone changes (2026-12-24):** `user-service` publishes `updated` when a profile changes ([guide](solace/adding-an-event.md)).
- **Database access from Java (2026-12-24):** JPA with Hibernate. The Go services stay on pgx.
- **Solace from Java (2026-12-24):** JCSMP, the plain Java API, used directly. It is not known which API your job uses. The ideas (queues, acknowledgement, redelivery) are the same in all of them.
