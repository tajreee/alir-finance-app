# Solace task 5: read the ledger's events in Go

`budget-service` reads `q.budget.ledger-events`. It is the same job as [task 3](03-consume-in-java.md), but in Go. If you have read that guide, this one mostly shows what is the same and what is different.

## The flow

```
ledger-service publishes once                    Solace makes copies for each queue
                                      ┌──> q.budget.ledger-events ──> budget-service   (this task)
finance/ledger/transaction/created/v1 ┤
                                      └──> q.report.ledger-events ──> report-service   (phase 6)
```

Each queue is independent. If `budget-service` is slow or down, `report-service` does not notice.

Your subscriptions from task 1 decide what arrives here:

| Subscription | Events |
|---|---|
| `finance/ledger/transaction/*/v1` | `created`, `updated`, and `deleted` |
| `finance/ledger/category/changed/v1` | New and changed categories |

Events about accounts do not arrive, because budgets do not need them.

## Java and Go side by side

| | Java (JCSMP) | Go |
|---|---|---|
| Log in | `createSession`, `connect` | `NewMessagingServiceBuilder`, `Connect` |
| Open the queue | `createFlow` with `ConsumerFlowProperties` | `CreatePersistentMessageReceiverBuilder`, `Start` |
| Say ourselves when it is done | `SUPPORTED_MESSAGE_ACK_CLIENT` | `WithMessageClientAcknowledgement()` |
| Allow "failed" and "rejected" | `addRequiredSettlementOutcomes` | `WithRequiredMessageOutcomeSupport` |
| Wait for a message | `flow.receive(1000)` gives `null` after a second | `ReceiveMessage(time.Second)` gives a `TimeoutError` |
| Say how it went | `message.settle(outcome)` | `receiver.Settle(message, outcome)` |

The names differ, the ideas do not. That is good news for your job: whichever API they use, you know the ideas.

## The code, step by step

### 1. The connection: `internal/solace/receiver.go`

```go
receiver, err := service.CreatePersistentMessageReceiverBuilder().
    WithMessageClientAcknowledgement().
    WithRequiredMessageOutcomeSupport(config.PersistentReceiverFailedOutcome, config.PersistentReceiverRejectedOutcome).
    Build(resource.QueueDurableExclusive(queue))
```

`QueueDurableExclusive` does not create a queue. It describes the one you made: **durable** means that it exists even when nobody is connected, **exclusive** that only one consumer reads at a time.

This file contains only Solace code and no decisions. It compiles only in Linux, like your publisher from task 2.

### 2. The decisions: `internal/events/consumer.go`

This file does not know Solace at all. It works with a small interface:

```go
type Receiver interface {
    Receive(ctx context.Context) (Message, error)
    Close() error
}
```

So the tests can use a fake queue, run on Windows, and check in milliseconds what happens when a message fails, the database is down, or the connection breaks.

The three answers are the same as in Java:

| Answer | When |
|---|---|
| `Accepted` | The database has saved it |
| `Rejected` | It does not match the contract, so it can never work |
| `Failed` | Something unexpected. Solace tries 5 more times |

While the database is down, the consumer keeps the message and waits, as in Java.

### 3. Duplicates and wrong order: `internal/postgres/copies.go`

Here is one real difference. The ledger remembers the ID of each event in a table. The budget service does not need that:

```sql
INSERT INTO transactions (...) VALUES (...)
ON CONFLICT (id) DO UPDATE SET ...
WHERE transactions.version < excluded.version
```

In words: save it, but only if it is newer than what we have.

| What arrives | What happens |
|---|---|
| The same event twice | The second one is not newer, so nothing changes |
| Version 1 after version 2 | Not newer, nothing changes |
| "Deleted" before "created" | A row marked as deleted is saved. "Created" comes later with a lower version, and nothing changes |

**Which way is better?** If an event carries the **complete state** ("the expense is now Rp 50.000"), the version is enough. If it only describes a **step** ("add Rp 50.000") or causes an action ("send an email"), you must remember the event ID, or the step happens twice.

## Try it

1. Do the [budget guide](../guides/budgets.md#try-it), and watch `q.budget.ledger-events` in the broker manager. It is empty now, because someone reads it.
2. Look at **Consumers** or **Clients** in the broker manager. You see `budget-service`, `ledger-service`, and `user-service`, each with its own login.
3. Compare the number of messages in `q.report.ledger-events`. It keeps growing, because `report-service` does not exist yet.

## Check yourself

1. The budget service was off for a day. Which expenses are missing afterwards?
2. Why is `Settle` called after the database, and not before?
3. An event would say "Ana spent another Rp 50.000 on food" instead of describing the whole transaction. Why would the version trick not be enough?

<details><summary>Answers</summary>

1. None. They waited in the queue.
2. If the service crashed after `Settle` but before saving, the event would be gone and the budget would be wrong forever.
3. Each event would be a new step without a record that it belongs to. The same step arriving twice would be added twice. You would have to remember the event IDs.

</details>
