# TODO(solace-2): Publish your first event from Go

When someone registers, `user-service` saves an event in the `outbox_events` table. A background worker already reads those events. You write the last part: sending them to Solace.

You edit **one file**: `user-service/internal/solace/publisher.go`. It has three functions to fill in.

```
register -> outbox_events table -> worker -> YOUR CODE -> Solace -> q.ledger.user-events
```

## Before you start

- `solace-1` is complete, and Docker Desktop is running.
- Open a terminal in the `user-service` folder.
- Run the tests once. All three fail with `TODO(solace-2)`, which is correct for now:

```powershell
powershell -ExecutionPolicy Bypass -File dev.ps1 test-solace
```

The first run downloads libraries and takes longer. Repeat this command after every part.

**Why in Docker?** The Solace library does not run on Windows. The first line of the file, `//go:build solace`, means it is compiled only when that tag is set, which happens in the container. Editors skip such a file by default and then give no suggestions. For VS Code and editors based on it, create `.vscode/settings.json` in the folder you opened, with `{ "gopls": { "buildFlags": ["-tags=solace"] } }`. Then press Ctrl+Shift+P and run **Go: Restart Language Server**.

## The four Solace objects

| Object | What it is | Compare with |
|---|---|---|
| `solace.MessagingService` | The connection to the broker | A database connection |
| `solace.PersistentMessagePublisher` | Sends guaranteed messages over that connection | |
| `message.OutboundMessage` | One message: content and properties | The letter |
| `resource.Topic` | Where it goes | The address |

## Part A: Connect

First fix the imports at the top: delete the line that starts with `_`, and remove the `//` from the next three lines. Leave the last one, `resource`, for part B, because Go refuses imports that are not used yet.

1. In the `Publisher` struct, add two fields: one `solace.MessagingService` and one `solace.PersistentMessagePublisher`.
2. In `Connect`, start with `messaging.NewMessagingServiceBuilder()` and chain:
   - `.FromConfigurationProvider(...)` with a `config.ServicePropertyMap` holding two entries: `config.TransportLayerPropertyHost` and `config.ServicePropertyVPNName`. Take the values from `cfg`.
   - `.WithAuthenticationStrategy(config.BasicUserNamePasswordAuthentication(..., ...))`
   - `.Build()`, which returns the service and an error.
3. Call `Connect()` on the service. **This** is when it logs in.
4. Create the publisher: `CreatePersistentMessagePublisherBuilder()`, then `.Build()`, then call `Start()` on the result.
5. Return a `&Publisher{...}` holding both.

Check every error and return it. If step 4 fails, call `Disconnect()` on the service first, so no connection is left open.

*Check:* `TestConnectReportsWrongPassword` passes.

## Part B: Publish

1. Get a message builder from the service with `MessageBuilder()`.
2. Set the event ID with `.WithProperty(config.MessagePropertyApplicationMessageID, ...)`.
3. Finish with `.BuildWithByteArrayPayload(...)`, using `event.Payload`.
4. Make the topic with `resource.TopicOf(...)`. Now remove the `//` from the `resource` import.
5. Send it with the publisher's `PublishAwaitAcknowledgement(message, topic, timeout, nil)` and return its error. Five seconds is a good timeout.

**Why not the shorter `Publish(...)`?** It returns before the broker answers. The worker would mark the event as sent, although Solace may have refused it, and the event would be lost.

*Check:* `TestPublishReportsRefusal` passes. It catches exactly that mistake.

## Part C: Close

1. Stop the publisher with `Terminate(...)` and a grace period of 5 seconds, so messages still on their way can finish.
2. Then call `Disconnect()` on the service.
3. Do both even if the first fails. `errors.Join(err1, err2)` combines two errors into one.

*Check:* all three tests pass.

## See it work

1. Build and start the real service:

   ```powershell
   powershell -ExecutionPolicy Bypass -File dev.ps1 docker
   ```

2. Register someone:

   ```powershell
   $user = @{ email = 'ana@example.com'; password = 'a long password'; displayName = 'Ana'; currency = 'IDR'; timezone = 'Asia/Jakarta' }
   Invoke-RestMethod -Method Post http://127.0.0.1:8001/api/v1/auth/register -ContentType application/json -Body ($user | ConvertTo-Json)
   ```

3. Check that the event was sent. `published_at` now has a time:

   ```powershell
   docker exec postgres psql -U postgres -d user_db -c "select topic, created_at, published_at from outbox_events"
   ```

4. In Broker Manager, open VPN `finance`, then **Queues**, `q.ledger.user-events`, **Messages Queued**. Your event is waiting there for the ledger service. Leave it: `ledger-service` will read it in phase 3.

## Experiment: Solace goes down

Predict the result first.

1. Stop Solace: `docker stop finance-solace`
2. Register another person with a different email. Does it work?
3. Look at `published_at` for the new event, and at the log: `docker logs --tail 5 finance-user-service`
4. Start Solace: `docker start finance-solace`. It needs about a minute. Then look at `published_at` again. The worker waits up to 30 seconds between attempts.

<details>
<summary>What you should see</summary>

Registration works while Solace is down, because it needs only the database. The event waits with an empty `published_at`, and is sent once Solace is back. That is the reason for the outbox.

Look at the queue too. You may find the same event **twice**, with the same `eventId`. The first attempt timed out while waiting for the confirmation, so the worker sent it again, but the first one had also arrived. This is called *at-least-once delivery*. It is why every consumer must remember which event IDs it has already handled, and you will write that in `solace-3`.

</details>

## If you get stuck

- `Unauthorized`: the username or password is wrong, or they are in the wrong order.
- `Publish ACL Denied` in the first test: the topic is wrong. Use `event.Topic`.
- `declared and not used` or `imported and not used`: Go wants every variable and import to be used.

Send me the output or your code, and I will give you a hint.

## Reading

- [Connecting from Go](https://docs.solace.com/API/API-Developer-Guide-Go/Go-API-Messaging-Service.htm)
- [Publishing persistent messages in Go](https://docs.solace.com/API/API-Developer-Guide-Go/Go-PM-Publish.htm)
