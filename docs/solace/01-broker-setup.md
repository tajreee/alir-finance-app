# TODO(solace-1): Set up the broker

You do this in the Solace web page (Broker Manager). The steps were checked against version 10.26.0, the one this project runs.

You will create, in this order:

1. One **Message VPN**: the private space for this project.
2. Four **ACL profiles**: the rules for who may publish what.
3. Four **client usernames**: the logins the services use.
4. Three **dead message queues**: where failed messages end up.
5. Three **main queues** with their **subscriptions**: where each service receives events.

## Before you start

1. Make sure Docker Desktop is running. If the page below does not open, run `powershell -ExecutionPolicy Bypass -File infra\setup.ps1`.
2. Open the passwords file: `notepad infra\.env`. Keep it open to copy from.
3. Open http://localhost:8081. Log in as `admin`, with the value of `SOLACE_ADMIN_PASSWORD`.

After any step, you can check your progress. This only reads the broker and never changes it:

```powershell
powershell -ExecutionPolicy Bypass -File infra\solace\check.ps1
```

**Two habits of this page**

- In small pop-ups, the first click on **Create** may seem to do nothing. Click it again.
- Settings are not saved until you click **Apply** at the top right.

---

## Step 1: Create the Message VPN

*Why: a VPN is an isolated space with its own users and queues. Despite the name, it has nothing to do with internet VPNs.*

1. In the left menu, click **Message VPNs**. If you are already inside a VPN, click **Change VPN** at the top left.
2. Click **+ Message VPN** at the top right.
3. Fill in:

   | Field | Value |
   |---|---|
   | Message VPN | `finance` |
   | Basic Authentication | On |
   | Type | Internal database |
   | Maximum Message Spool Usage (MB) | `500` (the default 0 means no message can be stored) |
   | Enabled | On |

4. Click **Set up Default User →**, not Create.
5. Fill in:

   | Field | Value |
   |---|---|
   | Password and Confirm Password | anything, such as `Unused-123`. The page requires it even though this user will be off. |
   | Enable Guaranteed Messaging | On. This also gives your own users permission to use queues. |
   | Enable to Connect as a Bridge | Off (not needed) |
   | Enable | **Off** |

6. Click **Create**.
7. Click the **finance** card to go inside it. The top left must now say `finance`. **Everything below happens there, not in `default`.**

## Step 2: Create four ACL profiles

*Why: each service should publish only its own events. If the budget service had a bug, it still could not send fake transactions.*

Start with `user-service`:

1. In the left menu, click **Access Control**, then the **ACL Profiles** tab.
2. Click **+ ACL Profile**, type `user-service`, and click **Create**. The profile opens.
3. On the **Client Connect** tab, click **Edit**, change the value to **Allow**, and click **Apply**. New profiles block connections by default.
4. Open the **Publish Topic** tab. Leave the default action on **Disallow**.
5. Click **+ Exception**, type `finance/user/>`, leave **SMF** selected, and click **Create**.
6. Click the back arrow at the top left to return to the list.

Repeat for the other three:

| ACL profile | Client Connect | Publish Topic exception |
|---|---|---|
| `user-service` | Allow | `finance/user/>` |
| `ledger-service` | Allow | `finance/ledger/>` |
| `budget-service` | Allow | none, skip parts 4 and 5 |
| `report-service` | Allow | none, skip parts 4 and 5 |

`>` means "everything below this point", and only works at the end of a topic.

## Step 3: Create four client usernames

*Why: these are the logins your Go and Java code will use. `admin` is only for this web page.*

1. In **Access Control**, open the **Client Usernames** tab.
2. Click **+ Client Username**, type `user-service`, and click **Create**. The settings open.
3. Fill in:

   | Field | Value |
   |---|---|
   | Enable | **On** (it starts Off) |
   | Change Password | click it, then paste the password from `infra/.env` into both boxes |
   | Client Profile | `default` |
   | ACL Profile | **`user-service`** (it starts as `default`, which allows everything) |
   | The other two switches | Off |

4. Click **Apply**.

Repeat for all four. Each uses the ACL profile with its own name:

| Client username | Password from `infra/.env` |
|---|---|
| `user-service` | `SOLACE_USER_SERVICE_PASSWORD` |
| `ledger-service` | `SOLACE_LEDGER_SERVICE_PASSWORD` |
| `budget-service` | `SOLACE_BUDGET_SERVICE_PASSWORD` |
| `report-service` | `SOLACE_REPORT_SERVICE_PASSWORD` |

## Step 4: Create three dead message queues

*Why: when a message keeps failing, it moves here so you can inspect it. Create these first, because Solace silently deletes failed messages if the named queue does not exist.*

1. In the left menu, click **Queues**.
2. Click **+ Queue**, type the name, and click **Create**.
3. Set **Non-Owner Permission** to **No Access**. Leave the rest, including the empty Owner.
4. Click **Apply**. If it asks you to confirm, click **Apply changes**.

Create these three. They need no subscriptions:

- `q.ledger.user-events_dmq`
- `q.budget.ledger-events_dmq`
- `q.report.ledger-events_dmq`

## Step 5: Create three main queues

*Why: a queue keeps messages until its service has handled them, even if that service is switched off.*

1. In **Queues**, click **+ Queue**, type the name, and click **Create**.
2. Set **Owner** and **Non-Owner Permission**:

   | Queue | Owner | Non-Owner Permission |
   |---|---|---|
   | `q.ledger.user-events` | `ledger-service` | No Access |
   | `q.budget.ledger-events` | `budget-service` | No Access |
   | `q.report.ledger-events` | `report-service` | No Access |

3. Click **Show Advanced Settings** on the right, then scroll down.
4. Under **Dead Message Queue**, set **DMQ Name** to the same queue name plus `_dmq`, such as `q.ledger.user-events_dmq`. Leave **Respect DMQ Eligible** Off.
5. Under **Message Expiry**, keep **Redelivery** On, switch **Try Forever** to **Off**, and set **Maximum Redelivery Count** to `5`.
6. Click **Apply**, then **Apply changes**.

## Step 6: Add subscriptions to the main queues

*Why: a queue receives nothing until it subscribes to topics.*

1. In **Queues**, click the queue name, then the **Subscriptions** tab.
2. Click **+ Subscription**, type the topic, and click **Create**. For several topics, press Enter after each one.

| Queue | Subscriptions |
|---|---|
| `q.ledger.user-events` | `finance/user/account/registered/v1` |
| `q.budget.ledger-events` | `finance/ledger/transaction/*/v1` and `finance/ledger/category/changed/v1` |
| `q.report.ledger-events` | `finance/ledger/>` |

`*` stands for exactly one level, so `transaction/*/v1` covers created, updated, and deleted.

## Step 7: Check

Run `check.ps1` again. It should end with `TODO(solace-1) is complete.` If not, each `[todo]` line says what to fix.

---

## Experiments

Now see it work. Try to predict each result before you click.

**Connect**

1. In the left menu, click **Try Me!**. Use only the **Publisher** side, on the left.
2. Click the small arrow next to **Connect** to show the connection fields.
3. Set **Client Username** to `ledger-service` and **Client Password** to its password. Leave the other two fields.
4. Click **Connect**. It should say **Connected**.

**Publish**

1. Type the topic into **Publish to topic**. Ignore the airline boxes above it.
2. Set **Delivery Mode** to **Persistent**. Direct messages are not guaranteed.
3. Wait a second, then click **Publish**. If you click too quickly, the previous topic may be used.

To see the results, go to **Queues**, click a queue, and open **Messages Queued**. Leaving or disconnecting Try Me! can reset the form, so check the topic and **Persistent** each time.

| # | Publish as | Topic | Question |
|---|---|---|---|
| 1 | `ledger-service` | `finance/ledger/transaction/created/v1` | Which queues get it? |
| 2 | `ledger-service` | `finance/ledger/account/changed/v1` | Why only one queue this time? |
| 3 | `user-service` | `finance/user/test/nobody/v1` | No error appears. So where did the message go? |
| 4 | `budget-service` | `finance/ledger/transaction/created/v1` | What does the broker answer, and which step caused it? |

To change user, click **Disconnect**, open the arrow again, and enter the other login.

<details>
<summary>Answers</summary>

1. Budget and report. One message, two copies: this is fan-out.
2. Only report. `finance/ledger/>` matches it, but budget subscribes only to transactions and categories.
3. Nowhere. The broker accepted it, but no queue wanted it, so it was dropped without an error. A typing mistake in a topic looks exactly like this.
4. `Publish ACL Denied`, because of the ACL profile from step 2.

</details>

**Clean up**, so your services do not receive test messages later: in each queue, open **Messages Queued**, tick the box at the top of the list, then click **Action** and **Delete Messages**.

## Reading

- [ACL profiles in Broker Manager](https://docs.solace.com/Admin/Broker-Manager/acl-profiles-core.htm)
- [Queues and dead message queues](https://docs.solace.com/Messaging/Guaranteed-Msg/Queues.htm)
