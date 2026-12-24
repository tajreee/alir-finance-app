# Solace task 3: read events from a queue in Java

When someone registers, `user-service` publishes an event. This task is the other end: `ledger-service` reads it and gives the new user ten categories, such as Food and Salary.

## The flow

```
user-service                    Solace                               ledger-service
 registers Ana
 publishes to topic ──> finance/user/account/registered/v1
                               │ the queue has a subscription for this topic
                               v
                        q.ledger.user-events ── delivers ──> UserEventsConsumer
                               │                                  │ one database transaction:
                               │                                  │  - remember the event ID
                               │                                  │  - save the user
                               │                                  │  - create 10 categories
                               │ <────────── "done" ──────────────┘ only after the commit
                               v
                        removes the message
```

The event waits in the queue until the ledger has time. The two services never have to run at the same moment. Your own registration waited there since task 2, until the ledger started reading.

## The words you need

| Word in JCSMP | Meaning | The same in JMS |
|---|---|---|
| `JCSMPSession` | One login to the broker | `Connection` and `Session` |
| `ConsumerFlowProperties` | Which queue to read, and how | Arguments of `createConsumer` |
| `FlowReceiver` | The connection to one queue. Messages arrive through it | `MessageConsumer` |
| `flow.receive(1000)` | Wait up to one second for a message | `consumer.receive(1000)` |
| Client acknowledgement | We say ourselves when a message is done | `CLIENT_ACKNOWLEDGE` |
| `message.settle(...)` | Say how it went | `message.acknowledge()`, which only knows "done" |

## The code, step by step

All of it is in `ledger-service/src/main/java/finance/ledger/`.

### 1. Log in: `solace/SolaceConfiguration.java`

`connect()` sets the address, VPN, username, and password, and opens a session. They are the ones you created in task 1. The user `ledger-service` is the owner of the queue, so only it can read it.

### 2. Open the queue: `work()` in `solace/UserEventsConsumer.java`

```java
properties.setEndpoint(JCSMPFactory.onlyInstance().createQueue(QUEUE));
properties.setAckMode(JCSMPProperties.SUPPORTED_MESSAGE_ACK_CLIENT);
properties.addRequiredSettlementOutcomes(Outcome.FAILED, Outcome.REJECTED);
FlowReceiver flow = session.createFlow(null, properties);
```

- `createQueue` sounds like it creates a queue on the broker, but it only makes a Java object with its name.
- `SUPPORTED_MESSAGE_ACK_CLIENT` is the most important line. The default is to confirm a message as soon as it arrives. If the ledger then crashed, the message would be lost.
- `addRequiredSettlementOutcomes` allows two more answers besides "done". The next part shows them.

### 3. Read in a loop

```java
BytesXMLMessage message = flow.receive(1000);
if (message != null) {
    message.settle(handle(message));
}
```

Take a message, handle it, then tell Solace how it went. In that order.

### 4. Decide the answer: `handle()`

| Answer | When | What Solace does |
|---|---|---|
| `ACCEPTED` | The database has saved everything | Removes the message |
| `REJECTED` | The message does not match the contract, so it can never work | Moves it to `q.ledger.user-events_dmq` immediately |
| `FAILED` | Something unexpected went wrong | Delivers it again, at most 5 more times. Then it goes to the `_dmq` queue too |

**One special case: the database is down.** That is not the message's fault. With `FAILED` it would use up its attempts within a second and land in the dead message queue, although nothing is wrong with it. So the ledger keeps the message and waits until the database is back.

### 5. Do the work once: `user/RegistrationHandler.java`

Solace promises to deliver a message **at least once**, not exactly once. Imagine the ledger saves everything, but the connection breaks before "done" arrives. Solace must assume the worst and delivers the message again.

So the first step is to save the event ID in the table `processed_events`. If the ID is already there, the event is skipped. This works because it happens in the same transaction as the categories: either both are saved or neither is.

### 6. Survive interruptions: `solace/SolaceWorker.java`

The consumer runs in its own thread. When the connection is lost, it connects again after 1, 2, 4, and at most 30 seconds. That is why the ledger can start and answer requests while Solace is down.

## The configuration from task 1, and where it matters now

| You configured | What it does here |
|---|---|
| Queue owner `ledger-service`, others "No Access" | No other service can read these events |
| Subscription `finance/user/account/registered/v1` | Puts the event into this queue |
| Access type "Exclusive" | If two ledgers run, one reads and the other waits as a reserve |
| Max redelivery 5 | After `FAILED`, how often to try again |
| Dead message queue | Where messages go that cannot be handled |

## Try it

Start everything as described in the [README](../../README.md#start-the-services). Watch the log of the ledger:

```powershell
docker logs -f finance-ledger-service
```

1. **Register a new user** through port 8000, as in `user-service/README.md`. The log shows `handled event ...` within about a second.
2. **Let the event wait.** Run `docker stop finance-ledger-service` and register another user. In the broker manager (http://localhost:8081), open **Queues** and look at `q.ledger.user-events`: 1 message. Then run `docker start finance-ledger-service` and watch it disappear.
3. **Send a broken message.** In the broker manager, open **Try Me!** and connect the publisher as `user-service`, as in task 1. Send the text `hello` as a persistent message to the topic `finance/user/account/registered/v1`. Look at the ledger's log, and then at `q.ledger.user-events_dmq`. Which of the three answers did the ledger give?

   To clean up, open the `_dmq` queue, select the message under **Messages Queued**, and delete it.

## Check yourself

1. What would happen if the ledger said "done" before saving, and then crashed?
2. Why is a broken message `REJECTED` and not `FAILED`?
3. The same event arrives twice. Why does the user not get twenty categories?

<details><summary>Answers</summary>

1. The message would be gone from the queue and nothing would be saved. The user would never get their categories.
2. `FAILED` means "try again". A message that does not match the contract will not match it the next time either, so the attempts would be wasted.
3. The first time, its ID was saved in `processed_events`. The second time, the ID is already there, so the event is skipped and only confirmed.

</details>
