# Adding a new event to a running system

Phase 4 needed something new: the ledger must know when a user changes their timezone. Until then, only the `registered` event carried it. This guide shows the four places that change, and in which order. You will do the same for every new event at work.

## The flow

```
PATCH /users/me ──> user-service                         Solace                          ledger-service
                     one database transaction:
                      - save the profile
                      - save the event ───> finance/user/account/updated/v1
                                                  │ NEW subscription
                                                  v
                                           q.ledger.user-events ───────> timezone in the
                                           (the same queue as before)    ledger's copy
```

## What changed

| # | Where | Change |
|---|---|---|
| 1 | `contracts/events/user.account.updated.v1.schema.json` | What the event looks like. Written first, because both sides depend on it |
| 2 | Broker | The queue gets one more subscription |
| 3 | `ledger-service` | Accepts the new event type |
| 4 | `user-service` | Publishes it when a profile changes |

### The broker

`q.ledger.user-events` had one subscription. Now it has two:

| Topic | Since |
|---|---|
| `finance/user/account/registered/v1` | Task 1 |
| `finance/user/account/updated/v1` | Phase 4 |

I added it with `infra/solace/update.ps1`. In the manager UI it would be: **Queues** → `q.ledger.user-events` → **Subscriptions** → **+ Subscription** → type the topic → **Create**. Have a look, it is there now.

**Why a script this time?** Clicking is good for learning. But if you set up a second computer, someone must remember every click. A script does not forget, can be repeated safely, and shows in Git what was changed and when. At work this is often done with Terraform or Ansible.

**What did not have to change?** The ACL profile: `user-service` may publish to `finance/user/>`, which already includes the new topic.

### The ledger

It handles both events with the same code, `UserEventHandler.java`, because both carry the complete current state of the user:

- **New user:** save them and create the categories.
- **Known user:** take over the timezone, but only if the event has a higher `version`.

The version protects against a wrong order. If version 2 arrives after version 3, it is old news and is ignored. Even `updated` before `registered` works: the first one that arrives creates the categories.

### user-service

`UpdateProfile` now saves the event together with the change, like the registration does. There was one more problem: people who had changed their profile **before** this event existed. A migration (`00004_announce_changed_profiles.sql`) publishes one event for each of them.

## The order matters

This order is safe:

```
1. broker ──> 2. ledger-service ──> 3. user-service
```

**First whoever receives, then whoever sends.** Think about the other ways round:

| Mistake | What happens |
|---|---|
| `user-service` before the broker | No queue wants the topic. Solace confirms the message **and throws it away**. The event is lost, without any error |
| `user-service` before the ledger | The old ledger does not know the event type, answers `REJECTED`, and the event lands in the dead message queue |

The first one is dangerous because nothing looks wrong. If an event does not arrive, always check the subscriptions first.

## Why a new event, and not a new field?

Adding a field to an existing event is fine, because consumers ignore fields they do not know. But "registered" means that someone registered. Sending it for a changed timezone would be a lie, and another consumer might send a welcome email twice.

If you ever have to change what an existing field *means*, publish a new version (`.../v2`) next to the old one, until every consumer has switched.

## Try it

1. Look at your timezone in the ledger:

   ```powershell
   docker exec postgres sh -c 'psql -U "${POSTGRES_USER:-postgres}" -d ledger_db -c "SELECT id, timezone, version FROM users"'
   ```

2. Change it through port 8000 with `PATCH /api/v1/users/me` and `{"timezone":"Asia/Makassar"}`, as in the [login guide](../guides/login-and-redis.md#try-it).
3. Look again. The timezone and the version have changed, although the ledger never asked `user-service` for anything.
4. Change it back.
