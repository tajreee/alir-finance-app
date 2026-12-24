# Solace task 4: publish events from Java

The ledger now tells other services about every change. Budget and report will use these events in phases 5 and 6.

## The flow

```
POST /transactions
   │ one database transaction:
   │  - save the transaction
   │  - save the event in outbox_events
   v
"201 Created" to the user              (Solace is not needed for this)

EventPublisher, a moment later, in its own thread:
   read up to 50 waiting events ──> send ──> Solace stores them ──> "stored" for each one
   mark those as published <──────────────────────────────────────────────┘
```

This is the same outbox idea as in `user-service`. If Solace is down, users can still record expenses, and the events wait in the table.

## The topics

| Topic | When | Queues that receive it |
|---|---|---|
| `finance/ledger/transaction/created/v1` | A transaction is recorded | budget, report |
| `finance/ledger/transaction/updated/v1` | It is changed | budget, report |
| `finance/ledger/transaction/deleted/v1` | It is deleted | budget, report |
| `finance/ledger/category/changed/v1` | A category is created, renamed, or archived | budget, report |
| `finance/ledger/account/changed/v1` | An account is created, renamed, or archived | report only |

**The ledger does not know who listens.** It publishes to a topic, once. Your subscriptions from task 1 decide which queues get a copy:

| Queue | Subscriptions |
|---|---|
| `q.budget.ledger-events` | `finance/ledger/transaction/*/v1` and `finance/ledger/category/changed/v1` |
| `q.report.ledger-events` | `finance/ledger/>` |

`*` stands for exactly one part of a topic, `>` for everything that follows. This is why events have topics and not queue names: a new service only needs a new queue, and the ledger stays the same.

What is inside each event is described in `contracts/events/`. The description of a transaction is never included, because it is private and no other service needs it.

## The code, step by step

### 1. Save the event: `outbox/Outbox.java`

`TransactionService` calls `outbox.add(...)` in the same transaction as the change. `Propagation.MANDATORY` makes it fail if there is no transaction, so nobody can forget it.

### 2. Read waiting events: `outbox/OutboxReader.java`

`FOR UPDATE SKIP LOCKED` locks the events while they are being sent. If two ledgers run, the second one takes other events instead of sending the same ones.

### 3. Send them: `solace/EventPublisher.java`

```java
message.setDeliveryMode(DeliveryMode.PERSISTENT);
message.setDMQEligible(true);
message.setCorrelationKey(correlationKey);
producer.send(message, topic);
```

| Line | Why |
|---|---|
| `PERSISTENT` | The broker writes the message to disk before confirming it, so it survives a restart |
| `setDMQEligible(true)` | Allows the message to go to a dead message queue. Without it, Solace **deletes** a message that failed too often |
| `setCorrelationKey` | An object that comes back with the answer, so we know which message it is about |

### 4. Wait for the answer

This is the biggest difference from task 2. In Go, one call sent a message and waited:

```go
p.pub.PublishAwaitAcknowledgement(msg, topic, 5*time.Second, nil)
```

In JCSMP, `send()` returns immediately. It only means "handed over", **not** "stored". The answer comes later, on another thread, to one of these two methods:

```java
public void responseReceivedEx(Object key)                                  // stored
public void handleErrorEx(Object key, JCSMPException cause, long timestamp) // not stored
```

The key is a `CompletableFuture`: an empty box that another thread fills later. `send` in our code first sends all 50 messages, then waits until every box is filled, for at most 5 seconds. Waiting once for 50 messages is much faster than waiting 50 times.

Only the events with a "stored" answer are marked as published. The others stay and are sent again.

### 5. Consumers must expect two things

- **Duplicates.** If the ledger crashes between "stored" and marking it, the event is sent again. Consumers recognize it by its `eventId`.
- **A wrong order.** An update could arrive before the creation. Each event carries the complete current state and a `version`, so consumers keep the highest version and ignore older ones.

## Try it

1. Record a transaction, as described in the [ledger guide](../guides/ledger.md#try-it).
2. In the broker manager, open **Queues**. `q.report.ledger-events` and `q.budget.ledger-events` both have a new message: one event, two copies.
3. Open `q.report.ledger-events` and look under **Messages Queued**. Nobody reads these queues yet, so the messages wait for phases 5 and 6.
4. Create an account and compare the two queues again. Why does only one of them grow?
5. **Turn Solace off:** run `docker stop finance-solace`, then record an expense. It works. Run `docker start finance-solace`, wait until it is healthy (up to 3 minutes), and see the event arrive.

## Check yourself

1. Why is `send()` returning without an error not enough to mark an event as published?
2. The ledger may only publish to `finance/ledger/>`. Where did you configure that, and what is it good for?

<details><summary>Answers</summary>

1. The message may still be on its way. The broker could refuse it, or the connection could break. Only the answer proves that it is stored.
2. In the ACL profile `ledger-service`. If someone got into the ledger, they still could not send fake events about users.

</details>
