# How budgets work

You set a limit for a category, such as Rp 1.000.000 per month for Food. When 80% is used you get an alert, and another one at 100%. A month starts on the 1st.

## The interesting part: two services, one truth

The budget service must know every expense, but the ledger owns them. There are two ways:

| | Ask the ledger each time | Keep a copy (what we do) |
|---|---|---|
| Ledger is down | Budgets are down too | Budgets still work |
| Speed | One more request over the network | One query in its own database |
| Up to date | Always | After a moment, usually less than a second |
| Alerts | Who would ask at the right moment? | The event itself is the trigger |

```
expense ──> ledger ──> Solace ──> budget-service
                                    │ one database transaction:
                                    │  - save the copy of the expense
                                    │  - add up the category for that month
                                    │  - 80% or 100% reached? save an alert
                                    v
                          GET /budgets, GET /budget-alerts
```

"After a moment" has a name: **eventual consistency**. If you record an expense and look at your budget in the same instant, it may still show the old number.

The copy contains only what budgets need: category, amount, and date. There is no description and no account.

## When exactly do you get an alert?

| Situation | Alert |
|---|---|
| You reach 80% | One |
| You reach 100% | One |
| One big expense goes from 50% to 120% | One, for 100%. A second one for 80% would only be noise |
| You fall below the threshold and reach it again | None, you already know |
| You change the limit | The new limit can give new alerts, from the next expense on |
| You enter an expense for a month before the budget existed | None |

The rule "once" is again a rule of the database: `UNIQUE (budget_id, month, threshold, limit_amount)`.

80% is checked as `spent * 5 >= limit * 4`. That is the same as `spent / limit >= 0.8`, but with whole numbers only, so nothing is rounded.

## Why must the client send the month?

`GET /api/v1/budgets?month=2026-12` does not work without the month. At 1 January, 05:00 in Jakarta, it is still December in UTC. The budget service does not know your timezone, but your phone does. Letting the client say it is simpler than copying the timezone to one more service.

## Where the code is

Read it in this order. Everything is in `budget-service/internal/`:

| File | Job |
|---|---|
| `budgets/budgets.go` | The rules: percent, thresholds, month |
| `events/parse.go` | Turns an event into Go data, or refuses it |
| `events/consumer.go` | Decides what happens to each message. See the [Solace guide](../solace/05-consume-in-go.md) |
| `postgres/copies.go` | Saves the copies and creates alerts |
| `postgres/budgets.go` | Saves and reads budgets |
| `httpapi/budgets.go` | Requests and answers |

## Try it

First do the [ledger guide](ledger.md#try-it), so that `$api`, `$me`, `$bca`, and `$food` are set. Then, in the same PowerShell window:

```powershell
$month = Get-Date -Format 'yyyy-MM'
$today = Get-Date -Format 'yyyy-MM-dd'

# At most Rp 200.000 per month for food
Invoke-RestMethod -Method Put "$api/budgets/$($food.id)" -Headers $me -ContentType application/json -Body '{"limit":20000000}'
(Invoke-RestMethod "$api/budgets?month=$month" -Headers $me) | Format-Table categoryName, limit, spent, percent

# Dinner for Rp 120.000
$body = @{ type = 'EXPENSE'; accountId = $bca.id; categoryId = $food.id; amount = 12000000; date = $today; description = 'dinner' } | ConvertTo-Json
Invoke-RestMethod -Method Post "$api/transactions" -Headers $me -ContentType application/json -Body $body | Out-Null

Start-Sleep -Seconds 2
(Invoke-RestMethod "$api/budgets?month=$month" -Headers $me) | Format-Table categoryName, limit, spent, percent
(Invoke-RestMethod "$api/budget-alerts?unread=true" -Headers $me) | Format-Table categoryName, month, threshold, spent
```

If you recorded the lunch from the ledger guide in this month, 85% is used now, and there is one alert.

**Experiments**

1. Run `docker stop finance-ledger-service`. Can you still see your budgets? Can you record an expense? Then run `docker start finance-ledger-service`.
2. Run `docker stop finance-budget-service` and record another dinner. Look at `q.budget.ledger-events` in the broker manager. Then run `docker start finance-budget-service` and look at your budget again.
3. Rename the category Food in the ledger (`PATCH /categories/{id}`). How does the budget service know the new name?
