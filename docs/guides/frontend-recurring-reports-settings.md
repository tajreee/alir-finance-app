# Recurring payments, reports and settings in the web app

This explains step 4 of phase 7, the last one. How rules work inside the ledger is in [How recurring transactions work](recurring.md).

## The browser does not record recurring payments

The app only creates the **rule**. The ledger has a job that looks every five minutes for rules whose day has come, and records the transaction. So your rent is recorded even if you do not open the app for weeks.

```
RuleDialog ── POST /recurring-rules ──> ledger-service
                                            │ job, every 5 minutes
                                            └── records the transaction ── event ──> Solace ──> budgets, reports
```

A rule that starts today is recorded within five minutes, not immediately.

## "Repeat every month"

The switch in the transaction form does two things, one after the other:

1. It records the transaction for the day you chose.
2. It creates a rule that starts one month later.

These are two requests, so the second can fail alone. Then the form says "Saved, but only once" and becomes empty. If your entry were still there, you might press **Save** again and record it twice.

## One form, used twice

A transaction and a rule both have a type, an amount, a category and accounts. This part exists only once:

| File in `web/src` | What it does |
|---|---|
| `entry-form.ts` | The values and what must be filled in |
| `components/EntryFields.vue` | How it looks |
| `components/TransactionDialog.vue` | Adds the date, the limit and saving |
| `components/RuleDialog.vue` | Adds the rhythm, the first and the last date |

## Rules that stop

If you archive an account or a category, a rule that needs it cannot work any more. The ledger pauses it and writes down why. The page shows it in yellow. **Repair** opens the rule. When you choose another account and save, the app sends two requests: the change, and then "continue".

## The average month

"Your income, every month" counts all active rules. A yearly payment counts as one twelfth, and a weekly one as about 4.3 times. So the car tax in March already takes its share in December.

## Reports

All three charts come from `report-service`, which builds its own tables from events. The browser asks for them at the same time:

```ts
const [income, categories, worth] = await Promise.all([...])
```

If you add something while the page is open, it waits 1.2 seconds before it asks again, so that the event can arrive first.

## Settings

- **Time zone:** `user-service` stores it and publishes `user.account.updated.v1`. The ledger hears it, because it must know when your day starts. This is the event from [Add a new event to a running system](../solace/adding-an-event.md).
- **Categories:** you can rename them, for example Food to Makan. The colour and icon stay, because this browser remembers the first name as `alir.looks`. In another browser, a renamed category gets a general icon.

## What the browser remembers

| Name in `localStorage` | Why |
|---|---|
| `alir.signed-in` | There may be a session |
| `alir.theme` | Light or dark |
| `alir.not-to-spend` | Accounts that do not count as money to spend |
| `alir.looks` | The first names of renamed categories |
| `alir.no-shortcut` | N was turned off |

There are no amounts and no tokens in it.

## Try it

1. **Watch the job.** Add a rule that starts today. Run `docker logs -f finance-ledger-service` and wait up to five minutes for `recurring rule ... created 1 transaction(s)`. Then open **Transactions**.
2. **Stop a rule on purpose.** Add an account "Test" and a rule that uses it and starts today. Archive the account before five minutes are over. Later, the rule is yellow. Click **Repair**.
3. **See the average.** Add a yearly rule of Rp 1.200.000 and look at the fixed costs: Rp 100.000 more.
