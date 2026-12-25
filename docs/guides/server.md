# Running Alir on a server

This explains the files in `infra/server`: how the app gets an address with HTTPS, and what is different from your computer. Everything here was tested on this computer. It has not run on a real server yet.

## The picture

```
phone ── https://money.example.com ──> web (Caddy) ── /api/... ──> gateway ──> the services
                                        │                             PostgreSQL, Redis, Solace
                                        └── everything else: the web app itself
```

`web` replaces Vite. Vite is a tool for developers and must not be on the internet. `npm run build` makes small, finished files from the Vue code, and **Caddy**, a web server, gives them out. See `web/Dockerfile` and `web/Caddyfile`.

Only `web` has open ports. Nobody can reach the other containers from outside.

| Network | Who is in it | Why |
|---|---|---|
| `front` | `web`, `gateway` | The web server can only reach the gateway |
| `back` | The gateway, the services and their databases | `internal: true` means no way to the internet, in or out |
| `manage` | Solace | Its manager UI, only for the server itself |

## HTTPS without work

The login cookie has the setting `Secure`, so it only works with HTTPS. For that, a server needs a certificate: proof that it really is `money.example.com`.

Caddy gets one from Let's Encrypt, free and by itself:

1. Caddy asks for a certificate for your address.
2. Let's Encrypt connects to that address to check that it leads to Caddy.
3. Caddy receives the certificate, and renews it before it expires.

So the address must already point to the server, and ports 80 and 443 must be open.

## What had to change

**Who is calling?** The limit of 300 requests per minute is per visitor. Behind Caddy, every connection comes from Caddy, so all visitors together would share it. Caddy writes the real address in `X-Forwarded-For`, and the setting `TRUSTED_PROXY=web` tells the gateway to believe that header from Caddy, and from nobody else. The code is `gateway/internal/proxy/caller.go`. It is the same idea as between the gateway and `user-service`.

**Closed registration.** Everybody who finds the address could make an account. After you have yours, set `REGISTRATION=closed`.

**Strict rules for the browser.** The header `Content-Security-Policy` says that the page may only run scripts from our own files. If an attacker manages to put a script into the page, the browser refuses it.

**A new version while the page is open.** File names contain a fingerprint, such as `index-DLdv2ogR.js`. After an update, an open page asks for files that no longer exist. It then reloads itself once (`main.ts`).

## The broker sets itself up

You created the VPN, users and queues by hand in the [first Solace guide](../solace/01-broker-setup.md). On a new server, `solace-setup.sh` does the same. It uses **SEMP**, the broker's own API. The manager UI uses it too.

```
PUT  /msgVpns/finance/queues/q.report.ledger-events          { "owner": "report-service", ... }
POST /msgVpns/finance/queues/q.report.ledger-events/subscriptions   { "subscriptionTopic": "finance/ledger/>" }
```

| Method | Meaning |
|---|---|
| `POST` | Create it. An error if it exists |
| `PATCH` | Change only these settings |
| `PUT` | Make it exactly like this, whether it exists or not |

`PUT` is why the script can run at every start: the result is always the same. The services wait until it is finished (`service_completed_successfully` in `docker-compose.yml`).

This is called **configuration as code**. Everybody can read in Git how the broker is set up, and a broken one is replaced in two minutes. At your job, look for scripts that call `/SEMP/v2/config`, or for Terraform: both do this.

## Set up a server

You need a Linux server with Docker and at least 4 GB of memory (Solace alone uses 1 to 1.5 GB), and a domain name that points to it.

Normally GitHub does the rest: see [From a push to the server](ci-cd.md). To do it by hand, bring this project to the server, and in `infra/server`:

```sh
sh setup.sh money.example.com   # makes .env with random passwords, and the key for access tokens
docker compose up -d --build    # the first time takes several minutes
```

Open the address and create your account. Then change `REGISTRATION` in `.env` to `closed` and run `docker compose up -d` again.

To update later, bring the new code to the server and repeat `docker compose up -d --build`.

## Backups

If the server breaks, everything on it is gone. `sh backup.sh` saves all four databases in `backups/` and keeps them for 30 days. Run it every night with `crontab -e`:

```
0 3 * * * sh /path/to/infra/server/backup.sh
```

**Copy the backups to another place too**, for example with `scp`. They contain everything about your money, and they are not encrypted.

To restore one, for example the ledger:

```sh
docker compose stop ledger-service
docker compose exec -T postgres pg_restore -U postgres --clean --if-exists --exit-on-error -d ledger_db < backups/2026-12-25_0300-ledger.dump
docker compose start ledger-service
```

Restore all four from the same night. Budgets and reports have copies of the ledger's data, so an older ledger with newer reports does not match.

## Look inside

- **Logs:** `docker compose logs -f gateway`
- **Solace manager:** on your own computer, run `ssh -L 8081:127.0.0.1:8081 you@money.example.com` and open http://localhost:8081. SSH carries the page through its encrypted connection, so the manager never has to be on the internet. The password is in `.env`.

## Limits

- Between the containers there is no encryption. That is acceptable only because they are all on one server.
- There is one of everything. During an update, the services that changed are away for some seconds, the Java ones for up to half a minute.
- Nobody tells you when something breaks.
