# How login, tokens, and Redis work

This explains steps 4 and 5 of phase 1: what the code does, why, and where to find it.

## The idea: two tokens

HTTP has no memory, so every request must prove who is asking. After a login, the user gets two tokens:

| | Access token | Refresh token |
|---|---|---|
| Like | A day pass | The receipt you exchange for a new pass |
| Lives | 15 minutes | 30 days from login |
| Used for | Every request, to every service | Only for getting a new access token |
| Looks like | A signed JWT | Random text |
| Stored on our side | Nowhere | As a hash, in PostgreSQL |
| Can be cancelled | No, so it is short-lived | Yes |

**Why two?** Other services must check the access token without asking `user-service` each time. That makes them fast and independent, but a token that nobody looks up cannot be cancelled either. So it lives only minutes, and the refresh token handles the rest.

## The flow

```
login      email + password ──> access token + refresh cookie
request    access token ──────> any service checks the signature by itself
15 min     access token expires
refresh    refresh cookie ────> new access token + NEW refresh cookie (the old one is dead)
logout     refresh cookie ────> session ended, cookie removed
```

## Who stores what

| Store | Holds | Why there |
|---|---|---|
| PostgreSQL | Users, sessions, refresh token hashes | Must survive a restart |
| Redis | Counters of login attempts | Changes constantly, expires by itself, may be lost |

**The rule to remember:** if losing the data would be a real problem, it belongs in PostgreSQL. If it would only be a small nuisance, Redis is fine.

## Redis: limiting attempts

Without a limit, a program could try thousands of passwords. We count attempts:

| Action | Limit | Counted per |
|---|---|---|
| Login | 10 in 15 minutes | Account and IP address together |
| Login | 60 in 15 minutes | IP address |
| Register | 20 in 1 hour | IP address |
| Refresh and logout | 120 in 15 minutes | IP address |

Past the limit the answer is `429 Too Many Requests`, with a `Retry-After` header saying how many seconds to wait.

The code is `Allow` in `internal/ratelimit/ratelimit.go`. It sends three commands to Redis as one unit:

| Command | Meaning |
|---|---|
| `INCR key` | Add 1 and tell me the new number. A missing key starts at 0. |
| `EXPIRE key 900 NX` | Delete the key after 900 seconds, but only if no time is set yet. |
| `PTTL key` | How long until it is deleted? |

After 15 minutes Redis deletes the counter, and counting starts again. There is no clean-up code.

**Why Redis and not PostgreSQL?** This happens on every login attempt, and expiry is built in. All copies of the service also share the same counters.

**Why not a variable in Go?** It would be gone after a restart, and two copies of the service would count separately.

**If Redis is down,** logins still work, without a limit, and a warning is logged. The alternative would be that nobody can log in because a counter is broken.

**Whose IP address?** Requests arrive through the gateway, which passes on the caller's real address. [The gateway guide](gateway.md) explains how. When the services run in Docker, all requests from your computer share one address.

### Look inside Redis

Run this from the project folder, after a login:

```powershell
$pw = (Select-String '^REDIS_PASSWORD=(.*)$' infra\.env).Matches[0].Groups[1].Value
docker exec -e REDISCLI_AUTH=$pw finance-redis redis-cli keys "user-service:*"
```

Copy one of the keys, then see its count and the seconds it has left:

```powershell
docker exec -e REDISCLI_AUTH=$pw finance-redis redis-cli get "<key>"
docker exec -e REDISCLI_AUTH=$pw finance-redis redis-cli ttl "<key>"
```

The end of each key is a hash, so Redis never holds email or IP addresses in readable form.

`keys` is fine for learning. On a busy production server use `scan`, because `keys` blocks Redis while it searches.

## Using the access token: the profile

The profile is the first part of the API that needs a login:

| Request | What it does |
|---|---|
| `GET /api/v1/users/me` | Shows your profile |
| `PATCH /api/v1/users/me` | Changes your name, your timezone, or both |

The access token goes in a header: `Authorization: Bearer <token>`. What happens then:

```
request ──> signedIn: is there a token? ── no ──> 401
                |
            Verify: signature, expiry, issuer, audience ── wrong ──> 401
                |
            user ID from the token ──> getMe or updateMe ──> PostgreSQL
```

**Why `/users/me` and not `/users/{id}`?** The user ID comes only from the token, so there is no ID in the request that someone could change to see another person's data. The ledger, budget, and report services will follow the same rule.

**Why no database lookup for the token?** The signature proves that we made it, so checking it is only a calculation. The database is needed only for the profile itself.

**Why `PATCH`?** It changes only what you send. In the database this is one `UPDATE` with `COALESCE`, which means "use the new value, or keep the old one if there is none". Two changes at the same moment, one to the name and one to the timezone, therefore cannot undo each other.

**Why can't the currency change?** Existing amounts would become wrong: Rp 50,000 would turn into $50,000.

**The `version` column** goes up by one with every change. It is not in the answer, but events carry it, so other services can ignore old data.

## Security details worth knowing

**Signing with two keys.** `user-service` signs access tokens with a private key. The other services check them with the public key from `/.well-known/jwks.json`. They can check tokens but not create them. The private key is in `infra/secrets/jwt-private.pem`, is created by `dev.ps1`, and is never committed. If you delete it, a new one is made and everyone needs a new access token.

**Anyone can read an access token.** It is signed, not encrypted. That is why it holds only the user ID, never an email address or a balance.

**Theft detection.** A refresh token works once. If the same one arrives a second time, either the user or a thief has the newer one, and we cannot tell which. So the whole session ends and both must log in again. The code is `RotateToken` in `internal/postgres/sessions.go`.

**Same answer for a wrong email and a wrong password.** Otherwise anyone could find out who has an account. The service even checks a dummy password for unknown addresses, so the response time does not give it away.

**The cookie.** `HttpOnly` hides it from scripts, `Secure` allows it only over HTTPS (with an exception for `localhost`), and `SameSite=Strict` stops other websites from using it.

## Where the code is

Read it in this order:

| File in `user-service/` | Job |
|---|---|
| `internal/httpapi/auth.go` | Requests, answers, and the cookie |
| `internal/httpapi/limit.go` | Which limit applies to what |
| `internal/auth/auth.go` | The rules for login, refresh, and logout |
| `internal/auth/signer.go` | Makes access tokens |
| `internal/postgres/sessions.go` | Saves sessions, detects reused tokens |
| `internal/ratelimit/ratelimit.go` | Counts in Redis |
| `internal/httpapi/profile.go` | Checks for a token, then shows or changes the profile |
| `internal/users/profile.go` | The rules for a profile change |

## Try it

Start the service with `dev.ps1 docker`. Then open **Command Prompt** (not PowerShell, because it handles the quotes differently). Use the email and password you registered with.

```bat
cd %TEMP%
curl -i -c cookies.txt -H "Content-Type: application/json" -d "{\"email\":\"ana@example.com\",\"password\":\"a long password\"}" http://localhost:8001/api/v1/auth/login
```

You get an access token, and `cookies.txt` now holds the refresh cookie. Copy the long text after `"accessToken":"`, without the quotes, and use it to see and change your profile:

```bat
set TOKEN=<paste the access token here>
curl -i -H "Authorization: Bearer %TOKEN%" http://localhost:8001/api/v1/users/me
curl -i -X PATCH -H "Authorization: Bearer %TOKEN%" -H "Content-Type: application/json" -d "{\"displayName\":\"New name\"}" http://localhost:8001/api/v1/users/me
```

Then use the refresh cookie:

```bat
curl -i -b cookies.txt -c cookies.txt -X POST http://localhost:8001/api/v1/auth/refresh
curl -i -b cookies.txt -c cookies.txt -X POST http://localhost:8001/api/v1/auth/logout
```

A refresh after the logout gives `401`. Delete the file at the end with `del cookies.txt`.

**Experiments**

1. Copy `cookies.txt` to `old.txt`, refresh once with `cookies.txt`, then refresh with `-b old.txt`. What happens? Now try `cookies.txt` again. Why does that fail too?
2. Log in with a wrong password 11 times. When does the answer change? Look at the counter in Redis.
3. Run `docker stop finance-redis` and log in. Does it work? Look at `docker logs --tail 3 finance-user-service`. Then run `docker start finance-redis`.
4. Change one letter in the middle of the access token and ask for your profile. Why is it refused?
5. Log out, then ask for your profile with the old access token. Does it still work? The table at the top explains why.
