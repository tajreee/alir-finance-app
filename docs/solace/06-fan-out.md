# Solace task 6: one event, two queues

`report-service` reads `q.report.ledger-events`. The code is almost the same as in [task 3](03-consume-in-java.md), so this guide is about something else: how one event reaches several services. This is called **fan-out**.

## The flow

```
                                   Solace
ledger-service                     ┌──────────────────────────────────────────────┐
  publishes ONCE ────────────────> │ topic finance/ledger/transaction/created/v1  │
                                   │    │                                         │
                                   │    ├─ matches transaction/*/v1 ─> q.budget.ledger-events ──> budget-service
                                   │    │                                         │
                                   │    └─ matches finance/ledger/> ─> q.report.ledger-events ──> report-service
                                   └──────────────────────────────────────────────┘
```

Solace compares the topic with the subscriptions of every queue. Each queue that matches gets **its own copy**.

| | |
|---|---|
| The ledger publishes | Once. It does not know how many services listen |
| The budget service confirms its copy | Only its copy disappears |
| The report service is off | Its copies wait. Budgets are not affected |
| You add a sixth service | A new queue with a subscription. Nothing else changes |

Compare this with REST: the ledger would have to call each service, wait for it, and decide what to do when one is down.

## Two services on the same queue: something different

| Goal | How |
|---|---|
| Every service gets every event | **One queue per service** (fan-out) |
| Two copies of the same service share the work | **One queue**, access type "Non-Exclusive". Each message goes to only one of them |

Mixing these up is a common mistake. If budget and report read from the same queue, each would get only a part of the events, and both would show wrong numbers.

Our queues are "Exclusive": one reader is active, a second one would wait as a reserve.

## What the wildcard means for the code

`q.report.ledger-events` subscribes to `finance/ledger/>`: everything the ledger will **ever** publish. So the report service must expect event types that do not exist yet. In `solace/LedgerEventsConsumer.java`:

| Event | Answer | Why |
|---|---|---|
| Known type, correct | `ACCEPTED` | |
| Known type, but broken | `REJECTED` | Someone must look at it |
| **Unknown type** | `ACCEPTED`, with a line in the log | Not a mistake, only not interesting |

The budget service answers `REJECTED` to an unknown type. Its subscriptions are narrow, so something unknown there means that something is wrong.

**The rule:** the wider the subscription, the more you must be ready to ignore.

## Try it

1. In the broker manager, open **Queues**. Both queues are at 0 now.
2. Stop both readers: `docker stop finance-budget-service finance-report-service`.
3. Record an expense, as in the [ledger guide](../guides/ledger.md#try-it), and create an account. How many messages are in each queue? Why not the same number?
4. Start only one: `docker start finance-budget-service`. Look at both queues again.
5. Start the other one: `docker start finance-report-service`. The report includes the expense that it "missed".

## Check yourself

1. You start a second `report-service` for safety. Will expenses be counted twice?
2. A colleague suggests: "Let the ledger publish directly to the queue `q.budget.ledger-events` instead of a topic." What would get worse?

<details><summary>Answers</summary>

1. No. The queue is exclusive, so only one of them reads. Even if both read, each message goes to one of them, and the `version` protects against duplicates.
2. The ledger would have to know every consumer. For the report service it would have to publish a second time, and a new service would mean changing the ledger.

</details>
