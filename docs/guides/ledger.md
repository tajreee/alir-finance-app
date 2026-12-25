# How the ledger works

The ledger knows where your money is and where it went. It is the only service that may change this; budgets and reports will get copies.

## The parts

| Thing | Example |
|---|---|
| **Account** | BCA, cash, GoPay, a credit card |
| **Category** | Food, Salary |
| **Transaction** | Income, an expense, or a transfer between two of your accounts |

## Four decisions worth knowing

**Amounts are whole numbers in sen.** Rp 50.000 is stored as `5000000`. Computers cannot store numbers like 0.1 exactly, so adding up many decimal numbers gives small errors. Whole numbers are always exact.

**The balance is calculated, not stored.** It is the opening balance, plus income, minus expenses, plus or minus transfers. If it were stored separately, a bug could make it disagree with the transactions, and nobody would know which is right.

**A transfer is one row, not two.** It names both accounts. So money can never leave one account without arriving at the other. A transfer is neither income nor expense.

**Accounts and categories are archived, not deleted.** Otherwise old transactions would point to nothing.

A credit card or loan normally has a negative balance, because it is money you owe.

## Adding a field later

`savings` and `icon` came when other services were already running. Three things kept that safe:

1. **The database first.** `V5__savings_and_icons.sql` adds both columns with a default value. Existing rows are valid at once, and the categories you already had get their icon.
2. **New fields are optional.** A client that does not know `savings` can still add an account. That is why the contract is version 1.1 and the address is still `/api/v1`.
3. **The events stay as they are.** Budgets and reports do not need savings or icons, so they never hear about them. An event should only contain what others need.

## Nobody sees other people's data

There are three layers:

1. The user ID comes only from the access token (`@CurrentUser`).
2. Every database query also asks for the user ID, as in `findByIdAndUserId`. Something that belongs to someone else gives `404`, the same as something that does not exist.
3. The database refuses a transaction that uses another user's account, even if the Java code had a mistake. The user is part of the foreign keys in `V2__create_transactions.sql`.

## Sending a request twice

You record an expense on your phone, and the connection breaks before the answer arrives. Was it saved? The app does not know, so it tries again, and lunch is recorded twice.

The solution is a header chosen by the app, `Idempotency-Key`. The ledger remembers it. When the same key arrives again, it returns the first result instead of recording a second expense.

## JPA and Hibernate, compared with pgx

In Go, you write the SQL. With JPA, you describe a class, and Hibernate writes the SQL:

| In the code | What Hibernate does |
|---|---|
| `@Entity class Account` | One object is one row in `accounts` |
| `findByIdAndUserId(id, userId)` | Reads the method's name and makes `SELECT ... WHERE id = ? AND user_id = ?` |
| `account.rename("BCA lama")` | Notices the change and makes an `UPDATE` at the end of the transaction. There is no "save" call |
| `@Version` | Raises the version with each `UPDATE`, and refuses a change based on an old version |
| `@Transactional` | Starts a transaction before the method, and commits or cancels it afterwards |

Three places still use our own SQL, because they need something special from PostgreSQL: `ON CONFLICT DO NOTHING` (twice) and `FOR UPDATE SKIP LOCKED`.

Hibernate does not create the tables. **Flyway** does, with the files in `src/main/resources/db/migration`. Never edit a file that has already run; add a new one.

## Where the code is

Read it in this order. Everything is in `ledger-service/src/main/java/finance/ledger/`:

| File | Job |
|---|---|
| `account/AccountController.java` | Requests and answers |
| `account/AccountService.java` | The rules |
| `account/AccountRepository.java` | Database access, and how the balance is calculated |
| `transaction/TransactionService.java` | The rules for transactions, and the `Idempotency-Key` |
| `web/ErrorHandler.java` | Turns exceptions into error answers |
| `security/SecurityConfiguration.java` | Checks access tokens, like the gateway does |
| `outbox/`, `solace/` | Events. See the Solace guides [3](../solace/03-consume-in-java.md) and [4](../solace/04-publish-from-java.md) |

## Try it

Start the services as described in the [README](../../README.md#start-the-services). This is for **PowerShell**. Use your own email and password:

```powershell
$api = 'http://127.0.0.1:8000/api/v1'
$login = @{ email = 'ana@example.com'; password = 'a long password' } | ConvertTo-Json
$token = (Invoke-RestMethod -Method Post "$api/auth/login" -ContentType application/json -Body $login).accessToken
$me = @{ Authorization = "Bearer $token" }

# Your categories: created by the event about your registration
$categories = Invoke-RestMethod "$api/categories" -Headers $me
$categories | Format-Table name, kind

# An account with Rp 1.000.000
$body = @{ name = 'BCA'; type = 'BANK'; openingBalance = 100000000 } | ConvertTo-Json
$bca = Invoke-RestMethod -Method Post "$api/accounts" -Headers $me -ContentType application/json -Body $body

# Lunch for Rp 50.000
$food = $categories | Where-Object name -eq 'Food'
$body = @{ type = 'EXPENSE'; accountId = $bca.id; categoryId = $food.id; amount = 5000000; date = '2026-12-24'; description = 'lunch' } | ConvertTo-Json
Invoke-RestMethod -Method Post "$api/transactions" -Headers ($me + @{ 'Idempotency-Key' = 'lunch-1' }) -ContentType application/json -Body $body

# The balance is now 95000000, which is Rp 950.000
(Invoke-RestMethod "$api/accounts" -Headers $me) | Format-Table name, balance
```

The token lives 15 minutes. After that, run the first lines again.

**Experiments**

1. Run the lunch request again with the same `Idempotency-Key`. Does the balance change? What happens with `lunch-2`?
2. Create a second account and move money with `type = 'TRANSFER'`, `accountId`, and `toAccountId`, without a category. What happens to both balances?
3. Try an expense with the category Salary. What does the ledger say?
