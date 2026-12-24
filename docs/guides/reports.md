# How reports work

Three questions about your money:

| Report | Question |
|---|---|
| Income statement | How much came in and went out each month? |
| Categories | What did I spend it on? |
| Net worth | What do I have, minus what I owe? |

## Why a separate service?

The ledger is good at recording. It must be fast and always correct, and many small requests change it. A report is the opposite: it changes nothing, but reads a lot at once.

```
write: many small changes              read: a few large questions
ledger-service ──── events ──────────> report-service
(the truth)                            (a copy, in the shape that reports need)
```

Separating writing and reading like this has a name: **CQRS**. The advantage: a large report cannot slow down recording an expense, and reports work while the ledger is off. The price is the same as for budgets: a new expense appears after a moment.

**The report service owns nothing.** If its database were lost, it could be built again from the ledger's events. That is why its tables have no foreign keys: an expense can arrive before its category, and that is fine.

## How the numbers are calculated

**Income statement.** Adds up income and expenses per month. A transfer from BCA to GoPay is neither: you are not richer or poorer. Months without any transaction appear with zeros, so a chart has no gaps.

**Categories.** Adds up per category, largest first.

**Net worth.** For the end of each month:

```
assets       cash, bank accounts, e-wallets
liabilities  credit cards, loans
net worth    assets - liabilities
```

| What you do | Assets | Liabilities | Net worth |
|---|---|---|---|
| Buy lunch in cash | go down | - | goes down |
| Buy lunch with the credit card | - | go up | goes down |
| Pay the credit card from BCA | go down | go down | **stays the same** |

The last line often surprises people. You became poorer when you bought the lunch, not when you paid the bill.

An opening balance has no date, so it counts from the beginning. If you created BCA in December with Rp 1.000.000, the report shows it in January too.

## Where the code is

Read it in this order. Everything is in `report-service/src/main/java/finance/report/`:

| File | Job |
|---|---|
| `reports/ReportController.java` | Requests and answers |
| `reports/ReportService.java` | Puts the months together. `netWorth` is the most interesting method |
| `reports/ReportRepository.java` | Adds things up in the database |
| `copies/LedgerEvent.java` | What each event contains |
| `copies/CopyRepository.java` | "Save it, but only if it is newer" |

The queries in `ReportRepository` are **JPQL**. It looks like SQL, but uses the names of the Java classes and fields: `FROM Transaction t WHERE t.userId = ...`. Hibernate translates it.

**Why add up in the database and not in Java?** The database reads thousands of rows and sends back 12. Otherwise all of them would travel to Java first.

## Try it

First do the [ledger guide](ledger.md#try-it), so that `$api` and `$me` are set. Then, in the same PowerShell window:

```powershell
$year = Get-Date -Format 'yyyy'
$range = "from=$year-01&to=$year-12"

(Invoke-RestMethod "$api/reports/income-statement?$range" -Headers $me).months | Format-Table
(Invoke-RestMethod "$api/reports/categories?$range" -Headers $me).categories | Format-Table name, amount, percent
(Invoke-RestMethod "$api/reports/net-worth?$range" -Headers $me) | Format-Table
```

**Experiments**

1. Create an account of type `CREDIT_CARD` and buy something with it. Then pay the card with a `TRANSFER` from BCA. Look at the net worth after each step.
2. Compare the last net worth with the balances from `GET /accounts`. They come from two services and two databases. Are they the same?
3. Run `docker stop finance-ledger-service` and ask for a report. Then run `docker start finance-ledger-service`.
