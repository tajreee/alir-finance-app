# How recurring transactions work

Rent on the 1st, salary on the 25th, Netflix every month: you enter a **rule** once, and the ledger records the transactions by itself.

## The flow

```
you create a rule: "Rp 3.000.000 for Housing, MONTHLY, from 2027-01-01"
      │ next date: 2027-01-01
      v
every 5 minutes the job asks: which rules have a next date that has come?
      │
      │ for each rule, one database transaction:
      │   1. lock the rule
      │   2. remember "this rule, this date"
      │   3. create the transaction (and its event, as always)
      │   4. move on to the next date: 2027-02-01
      v
budget and report hear about it like about any other transaction
```

## The hard part: exactly once per date

A job like this can go wrong in many ways. Each one has its own protection:

| What could happen | Why it does no harm |
|---|---|
| The job runs twice | After the first run, the next date is in the future |
| Two copies of the ledger run at the same time | The first one locks the rule. The second one skips locked rules (`SKIP LOCKED`) |
| A bug makes it try the same date again | The table `recurring_occurrences` has the primary key (rule, date), so the database refuses a second one |
| It crashes in the middle | Everything is one database transaction, so nothing is half done. The next run starts again |
| The service was off for a week | The next run creates all missed dates, with the right dates |
| You delete a transaction it created | It does not come back, because the date stays in `recurring_occurrences` |

You have seen this idea before: remember what was done, in the same transaction as doing it. The `Idempotency-Key` and the `eventId` of Solace events work the same way.

## Dates are harder than they look

**The 31st.** A monthly rule that starts on 31 January gives 28 February, and then 31 March again. This works because each date is counted from the *start*. Counting from the previous date would give 28 February, 28 March, 28 April, and the rule would never return to the 31st. See `Frequency.java`.

**When does a day start?** In Jayapura two hours earlier than in Jakarta. The rule must run when *your* day starts. That is why the job runs every few minutes instead of once a day, and why the ledger must know your timezone. It learns about changes from a Solace event: [Adding a new event](../solace/adding-an-event.md).

## When a rule cannot work

Suppose you archive the account that pays your rent. The job cannot create the transaction, and trying again would fail forever. So it **pauses the rule** and saves the reason, such as `accountId is archived`. The other rules continue.

After you have fixed the problem, resume the rule. Dates that passed during a pause are skipped.

## Where the code is

Everything is in `ledger-service/src/main/java/finance/ledger/recurring/`. Read it in this order:

| File | Job |
|---|---|
| `RecurringJob.java` | Runs every 5 minutes (`@Scheduled`) and goes through the rules |
| `RecurringRuleService.java` | `createDue` is the heart. The rest creates, changes, and pauses rules |
| `Frequency.java` | Calculates dates |
| `RecurringRuleRepository.java` | The lock, and remembering dates |
| `RecurringRuleController.java` | Requests and answers |

The time is set in `application.yaml`: `0 */5 * * * *` means "at second 0 of every 5th minute". This way of writing times is called cron, and many tools use it.

The tests cannot wait a month. They replace the clock (`Clock`) and simply say which day it is. Look at `itIs(...)` in `RecurringTest.java`.

## Try it

First do the [ledger guide](ledger.md#try-it), so that `$api`, `$me`, `$bca`, and `$categories` are set. Then, in the same PowerShell window:

```powershell
$housing = $categories | Where-Object name -eq 'Housing'
$today = Get-Date -Format 'yyyy-MM-dd'
$body = @{ type = 'EXPENSE'; accountId = $bca.id; categoryId = $housing.id; amount = 300000000; description = 'rent'; frequency = 'MONTHLY'; startDate = $today } | ConvertTo-Json
$rule = Invoke-RestMethod -Method Post "$api/recurring-rules" -Headers $me -ContentType application/json -Body $body
$rule
```

`nextDate` is today. Wait up to 5 minutes, then look again:

```powershell
Invoke-RestMethod "$api/recurring-rules/$($rule.id)" -Headers $me
(Invoke-RestMethod "$api/transactions" -Headers $me).items | Format-Table date, amount, description
docker logs --since 10m finance-ledger-service | Select-String recurring
```

**Experiments**

1. Archive the account with `PATCH /accounts/{id}` and `{"archived":true}`. Create a rule for today **before** you do that. What does the rule look like after 5 minutes?
2. Delete the rent transaction. Does it come back after 5 minutes? Which table prevents that?

At the end, remove the rule, or it will record rent every month:

```powershell
Invoke-RestMethod -Method Delete "$api/recurring-rules/$($rule.id)" -Headers $me
```
