# Accounts and transactions in the web app

This explains step 2 of phase 7. Read [How the web app works](frontend.md) first.

## What happens when you save an expense

```
TransactionDialog ── POST /transactions ──> gateway ──> ledger-service ── event ──> Solace ──> report-service
       │                                                      │                                      │
       └── ledger.changed() ── loads accounts and list again ─┘                                      │
                                   the chart asks again until it has the new number ─────────────────┘
```

1. The dialog checks the fields and sends the transaction.
2. `ledger.changed()` in `stores/ledger.ts` loads the accounts again and raises the number `changes`.
3. The page watches that number and loads its transactions again. So every balance on the screen comes from the ledger. The app never calculates a new balance and hopes that it is right.
4. The chart comes from `report-service`, which hears about the change through Solace a moment later. `AccountsView` compares its last number with the ledger's, and asks again after a second if they are different.

## Where things are

| File in `web/src` | What it does |
|---|---|
| `api/ledger.ts` | All requests about money |
| `stores/ledger.ts` | Accounts and categories, loaded once for all pages |
| `month.ts` | The transactions of one month |
| `money.ts` | Writes and reads amounts |
| `dates.ts` | Today, months and the names of days |
| `looks.ts` | Colours and icons |
| `components/TransactionDialog.vue` | Add, change and delete a transaction |
| `components/AccountDialog.vue` | Add, rename and archive an account |

## Saving twice is impossible

Imagine: you press **Save**, the ledger records the expense, and then your Wi-Fi stops. The answer never arrives. Was it saved? The app cannot know.

So each new entry gets a random key, sent as `Idempotency-Key`:

```ts
let key = crypto.randomUUID()
```

**Try again** sends the same key. The ledger sees that it knows the key, and returns the first result instead of recording it again. Only after a success does the dialog make a new key.

If you changed the amount in between, the ledger answers `409`: this key was used for something else. The dialog then tells you that the first try was saved after all.

New accounts have no such key. If that answer gets lost, the app loads the list and asks you to look first.

## Amounts are whole numbers

`Rp 50.000` is stored as `5000000` sen. Computers are bad at fractions: in JavaScript, `0.1 + 0.2` is `0.30000000000000004`.

`tidy()` in `money.ts` cleans the field while you type. `85000` becomes `85.000`. It also understands `85,000`, the English way, because three digits after a comma cannot be sen.

A debt is a negative balance in the ledger. The app asks "How much do you owe now?" and adds the minus itself.

## Two answers in the wrong order

Click quickly from November to December. Both requests are on their way, and November may answer last. Without care, you would see November's list below the title December.

```ts
let outdated = false
onWatcherCleanup(() => (outdated = true))   // Vue calls this when the month changes again
const found = await listTransactions(wanted)
if (outdated) return
```

`stores/ledger.ts` does the same for users: if someone logs out while an answer is on its way, the next user must not see it.

## Why a new user may have to wait

You register in `user-service`, but the ledger only hears about you through Solace. Until then, it has no categories for you. The store sees the empty list, shows "We are preparing your account", and asks again every second.

## A trap in Vue styles

`<style scoped>` is only for one component, with one exception: it also reaches the **outermost** element of the components inside. Here, a class `.note` on a page removed the colour of every account card, because the card's outermost element has the class `note` too. No test noticed it, only a look at the page. Use different names for them.

## Try it

1. **Add an account.** Open **Accounts**, click **Add account** and choose **Credit card**. The question changes to "How much do you owe now?".
2. **See the key.** Press F12, open **Network**, and save an expense. Click `transactions` and look under **Request Headers** for `Idempotency-Key`.
3. **Lose the connection.** Fill in an expense. In **Network**, change **No throttling** to **Offline**, and press **Save expense**. Then change it back and press **Try again**.
4. **See the event wait.** Run `docker stop finance-report-service` and save an expense. Everything except the chart still works. Now open the [Solace manager](http://localhost:8081), VPN `finance`, **Queues**, `q.report.ledger-events`, **Messages Queued**: there is your change.
5. **See it arrive.** Run `docker start finance-report-service`. After about half a minute, the queue is empty. Reload **Accounts**, and the chart has your change.

## Not done yet

- The bar with your limit in the form needs budgets, which come in step 3. "Repeat every month" comes in step 4.
- The ledger does not store colours or icons. The app knows them by the name of the category, so a renamed category gets a different one.
- An opening balance has no date. So the chart shows it in all earlier months too.
