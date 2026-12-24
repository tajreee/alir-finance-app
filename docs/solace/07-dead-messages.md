# Solace task 7: dead messages

A message lands in a dead message queue (`..._dmq`) when a service could not handle it. **This is good news:** the message is not lost, and it does not block the others. But someone must look at it. This is the part you will meet at work when something goes wrong.

## How a message gets there

```
q.report.ledger-events ──> report-service ── REJECTED ─────────────> q.report.ledger-events_dmq
                                 │                                          ^
                                 └── FAILED ──> 5 more attempts ── all fail ┘
```

| In the log of the service | Meaning | What to do |
|---|---|---|
| `event ... does not match its contract` | `REJECTED`. The **message** is wrong | Fix whoever sends it. Sending the same message again will not help |
| `handling event ... failed`, 6 times | `FAILED`. The **service** has a problem | Fix the service, then send the message again |

A database that is down causes neither. The services wait for it.

## What to do: four steps

1. **Find it.** The script lists all dead messages:

   ```powershell
   powershell -ExecutionPolicy Bypass -File infra\solace\dead-messages.ps1
   ```

2. **Find the cause.** Look for the time in the log of the service:

   ```powershell
   docker logs finance-report-service 2>&1 | Select-String '"level":"ERROR"' | Select-Object -Last 1
   ```

   The log contains the ID of the event, but not its content, because that is private. The content is in the outbox of the sender, in the table `outbox_events`.

3. **Fix the cause.** Not before you know it.

4. **Send it again:**

   ```powershell
   powershell -ExecutionPolicy Bypass -File infra\solace\dead-messages.ps1 -Resend q.report.ledger-events
   ```

   The script copies each message back into the queue, and only then deletes it from the `_dmq` queue. If it stops in between, the message exists twice, and you know why that is harmless.

**Never do step 4 before step 3.** The message would fail again and come straight back.

## Practice: break it and repair it

This is safe. It only touches the copies in `report_db`, and you repair them at the end. Do the [ledger guide](../guides/ledger.md#try-it) first, so that you know how to record an expense.

**1. Cause a problem.** Imagine a colleague renamed a table by mistake:

```powershell
docker exec postgres sh -c 'psql -U "${POSTGRES_USER:-postgres}" -d report_db -c "ALTER TABLE transactions RENAME TO transactions_oops"'
```

**2. Record an expense** for Rp 50.000. The ledger answers normally: it does not know that reports have a problem. Budgets work too.

**3. Look at the damage.** The income statement gives an error 500. The script shows one dead message for `q.report.ledger-events`.

**4. Find the cause** with the log command from above. Somewhere in the long line is the real reason: `relation "transactions" does not exist`. In Java errors, look for the last `Caused by`.

**5. Try the wrong thing.** Send the message again without fixing anything. Look at the list again after a few seconds. It is back.

**6. Repair it:**

```powershell
docker exec postgres sh -c 'psql -U "${POSTGRES_USER:-postgres}" -d report_db -c "ALTER TABLE transactions_oops RENAME TO transactions"'
```

**7. Send it again.** The list is empty, and the income statement includes the expense.

Nothing was lost, and the ledger never noticed.

## Why does the order not matter here?

While the message was dead, newer events were handled. When the old one finally arrives, it is late. If it describes something newer, its `version` is lower than the stored one and it is ignored. Without versions, sending an old message again could overwrite new data. **Before you resend messages at work, ask how the consumer handles old ones.**

## Check yourself

1. There are 500 dead messages, and the log says that all of them do not match the contract. Should you send them again?
2. Why does the script copy first and delete afterwards?
3. Nobody looks at the dead message queues for a month. What is the damage?

<details><summary>Answers</summary>

1. No. They would be rejected again. Compare the sender with the contract. After fixing it, the sender must publish correct events, or the consumer must learn to accept these.
2. If it stops in between, a duplicate is harmless, but a lost message is not.
3. Reports are wrong for a month, and nobody knows. That is why real systems send an alarm when a dead message queue is not empty.

</details>
