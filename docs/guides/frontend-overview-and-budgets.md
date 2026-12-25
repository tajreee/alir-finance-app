# The overview and budgets in the web app

This explains step 3 of phase 7. Read [Accounts and transactions in the web app](frontend-accounts-and-transactions.md) first.

## Where the numbers come from

| On the page | Comes from |
|---|---|
| Available to spend, the line, categories, latest | `ledger-service`, calculated in the browser from accounts and transactions |
| Coming up, the dashed part of the line | The recurring rules in `ledger-service` |
| Limits, what is left, alerts | `budget-service` |
| The small bars when you choose a month | `report-service` |

If `budget-service` or `report-service` is stopped, the rest of the page still works. This is what "loosely coupled" means in practice.

## The line goes backwards

The ledger only knows what an account has **now**. To show the 1st of December, `balances()` in `overview.ts` starts from now and takes away every transaction since then:

```
start of the month = now − everything that happened since
```

Then it walks forwards, day by day. Transactions and rules after today give the dashed part.

## Money to spend

Savings are not money to spend. You say which accounts are savings with **Choose accounts** below the big number, or when you add or change an account. The ledger stores it as `savings`, so your phone and your computer agree. A credit card or loan can never be savings: the ledger refuses it, and so does the database.

## A budget is a moment behind

You save an expense. The ledger has it at once, but `budget-service` counts by itself, and hears about it through Solace:

```
ledger-service ── transaction created ──> Solace ──> q.budget.ledger-events ──> budget-service
```

For half a second, the budget is too low. `useBudgets()` in `stores/budgets.ts` handles this:

1. It adds up the expenses per category itself.
2. It asks `budget-service`.
3. If the numbers are different, it waits 0.7 seconds and asks again, five times at most.

So the page shows the right number by itself. This is called **eventual consistency**: not the same at every moment, but the same in the end.

## Alerts

`budget-service` creates an alert when a budget reaches 80% and 100%. The menu shows how many are new. **Got it** on the Budgets page sends `POST /budget-alerts/{id}/read`, so the alert does not come back, also not on another computer.

## The forecast

"If you continue like this" is simple: spent until today, divided by the days so far, times the days of the month. It appears on the 5th. Before that, one large payment would make it nonsense.

## The tiles

The area of a tile is exactly its share of your expenses. `treemap()` in `overview.ts` fills the rectangle row by row and tries to keep the tiles close to a square. If a tile would be too small to read, the smallest categories become one tile, such as "3 others".

## Try it

1. **Get an alert.** Set a limit for Food that is a little above what you spent. Press N, record a meal that brings you above 80%, and watch the number appear in the menu.
2. **See the delay.** Press F12 and open **Network**. Save an expense on the Budgets page. You may see `budgets?month=...` twice: the first answer was too early.
3. **Stop the budgets.** Run `docker stop finance-budget-service` and save an expense. The overview works without limits. Run `docker start finance-budget-service`: the event was waiting, and the budget is right again.
4. **Look back.** Click the name of the month and choose November.

## Good to know

- Pressing N starts a transaction on every page. You can turn that off in Settings.
- The limit counts for every month. There are no different limits for single months in v1.
