# TODO(solace-1): Set up the broker

You do this one in the Broker Manager UI. Nothing here is automated, on purpose. When you think you are done, run the checker; it only reads the configuration and lists what is missing.

```powershell
powershell -ExecutionPolicy Bypass -File infra\solace\check.ps1
```

Open http://localhost:8081 and log in as `admin`. The password is `SOLACE_ADMIN_PASSWORD` in `infra/.env`.

## Ideas to understand first

- **Message VPN:** an isolated space inside one broker, with its own users, queues, and topics.
- **Topic:** a label on a published message. It is not stored anywhere and does not need to be created.
- **Queue:** storage. It keeps messages until a consumer acknowledges them. A queue *subscribes* to topics to attract messages.
- **Client username:** the login a service uses. It points to two profiles:
  - **ACL profile:** who may connect, and which topics they may publish or subscribe to.
  - **Client profile:** which features are allowed, such as sending guaranteed messages.

## What to create

1. A message VPN named `finance`, able to store guaranteed messages, where clients log in with a password kept on the broker. The `default` user must be disabled.
2. Four client users. Their passwords are in `infra/.env`.

   | User | May publish | Consumes |
   |---|---|---|
   | `user-service` | `finance/user/...` events | nothing |
   | `ledger-service` | `finance/ledger/...` events | `q.ledger.user-events` |
   | `budget-service` | nothing | `q.budget.ledger-events` |
   | `report-service` | nothing | `q.report.ledger-events` |

3. Three queues, each usable only by its consumer, with a redelivery limit and its own dead message queue. The topics are in section 3 of [the plan](../PLAN.md). Budget does not need account events.

## Traps

- If the dead message queue named on a queue does not exist, failed messages are **discarded silently**. This broker version also leaves that field blank by default.
- A redelivery limit of 0 means retry forever, not never.
- `*` matches within one topic level. `>` matches everything below, and only works at the end.

## Try it

Use "Try Me!" in the UI. It connects through port 8008 and logs in as a client user, not as `admin`.

1. Publish a persistent message to `finance/ledger/transaction/created/v1`. It should appear in **two** queues.
2. Publish to `finance/ledger/account/changed/v1`. Which queues receive it, and why?
3. Publish to a topic no queue subscribes to. Where does the message go?
4. Try publishing a ledger event as `budget-service`. What does the broker answer?

Delete the test messages from the queues afterwards, so your consumers do not meet them later.

## Reading

- [Queues and dead message queues](https://docs.solace.com/Messaging/Guaranteed-Msg/Queues.htm)
- [Solace documentation](https://docs.solace.com/)
