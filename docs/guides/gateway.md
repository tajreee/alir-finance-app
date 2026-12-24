# How the gateway works

This explains phase 2: passing requests on to the right service, checking access tokens, limiting requests, and CORS.

## The idea

Without a gateway, a client must know the address of every service. With it, there is one front door:

```
                    port 8000
client ──────────> gateway ──────────> user-service (port 8001)
                      │
                      ├────────────> ledger-service (port 8002)
                      ├────────────> budget-service (port 8003)
                      └────────────> report-service (port 8004)
```

The gateway has no database and no business rules. It is like a receptionist: it knows which department handles a question, but does not answer it itself.

## What goes where

| Address | Goes to | Access token needed? |
|---|---|---|
| `/api/v1/auth/...` | `user-service` | No, because logging in is how you get one |
| `/api/v1/users/...` | `user-service` | Yes |
| `/api/v1/accounts`, `/categories`, `/transactions`, `/recurring-rules` | `ledger-service` | Yes |
| `/api/v1/budgets`, `/budget-alerts` | `budget-service` | Yes |
| `/api/v1/reports/...` | `report-service` | Yes |
| `/healthz` | The gateway itself | No |
| Anything else | `404` | |

**It is a list of what is allowed.** `user-service` also has `/.well-known/jwks.json` and its own `/healthz`, but they are not on the list, so clients cannot reach them through the gateway. Only other services need them. Addresses containing `/..` ("one level up") are refused too, because they could be used to get around the list.

## What happens to a request

1. **Check the website,** if the request comes from a browser page (CORS).
2. **Count it.** Too many requests from one IP address get `429`.
3. **Find the service** from the start of the address.
4. **Check the access token,** if this address needs one.
5. **Write down who is calling** in the `X-Forwarded-For` header.
6. **Send it on** without changing the body, the token, or the cookie.
7. **Send the answer back.** Only the CORS headers are added.

The cheapest checks come first, so a bad request costs as little as possible.

If the service does not answer properly:

| Problem | Answer |
|---|---|
| The request is larger than 64 KiB | `413 Request Entity Too Large` |
| The service is down: no connection within 3 seconds | `502 Bad Gateway` |
| The service is running, but does not answer within 12 seconds | `504 Gateway Timeout` |

The real cause goes only to the log, because it contains internal addresses.

**Why 12 seconds?** `user-service` gives up by itself after 10 and then sends its own, better error. The gateway must wait a little longer to pass that on.

## Who is calling? The X-Forwarded-For header

Login limits count attempts per IP address. Behind a gateway, `user-service` sees every connection coming from the gateway:

```
Ana  (203.0.113.7) ──┐
                     ├──> gateway (172.19.0.5) ──> user-service: "everyone is 172.19.0.5"
Budi (203.0.113.8) ──┘
```

One person with many wrong passwords could then block logins for everyone. So the gateway adds the header `X-Forwarded-For: 203.0.113.7`.

**But a header is only text, and anyone can send one.** A program guessing passwords could send a different made-up address each time and never reach the limit. Two rules prevent that:

| Rule | Where |
|---|---|
| The gateway throws away the caller's `X-Forwarded-For` and writes its own | `Rewrite` in `gateway/internal/proxy/proxy.go` |
| `user-service` believes the header only if the connection comes from the gateway | `clientAddress` in `user-service/internal/httpapi/limit.go` |

The setting `TRUSTED_PROXY=gateway` in `infra/docker-compose.yml` tells `user-service` who the gateway is. `gateway` is the container's name inside the Docker network, and Docker translates it to an IP address.

**On your computer,** Docker hides your real address, so all your own requests still share one. That is normal for Docker Desktop.

## Checking the access token

`user-service` signs every access token with its **private** key. The matching **public** key can check a signature but not make one. So the gateway needs no secret:

```
at start, then every 5 minutes:
gateway ── GET /.well-known/jwks.json ──> user-service
        <── public keys, kept in memory ──

for every request:
token ──> find the public key by its ID ──> check signature, expiry, issuer, audience
             │                                    │
             │ unknown ID: fetch the keys again   ├── wrong ──> 401, no service is asked
             │ (at most once per 5 seconds)       └── fine ───> on to the service
```

| Situation | Answer |
|---|---|
| No token | `401`, "Please log in." |
| Expired, changed, or fake token | `401`, "The access token is invalid or expired." |
| The gateway has no keys yet, because `user-service` was down when it started | `503`, not `401`, because the token may be fine |

**Why keep the keys in memory?** Checking a token then needs no request to `user-service`. That is fast, and it keeps working while `user-service` is down.

**Why fetch again for an unknown key ID?** One day we will replace the signing key. New tokens then carry a new key ID, and the gateway picks up the new key by itself, without a restart.

**Why at most once per 5 seconds?** Anyone can send tokens with made-up key IDs. Without the limit, each of them would cause a request to `user-service`.

**Why does `user-service` check the token again?** Because someone could reach it without passing the gateway, as you can on port 8001. The gateway stops bad requests early, but every service locks its own door too.

**What the gateway cannot know:** whether you are *allowed* to see something. It only knows that the token is real. Whose data it is, is decided by the service that owns the data.

## Limiting requests

One IP address may send **300 requests per minute**. After that the answer is `429 Too Many Requests`, and the `Retry-After` header says how many seconds to wait. A person never reaches that, but a program that floods the services does.

The counting works like the login limit, with the same three Redis commands. The [login guide](login-and-redis.md) explains them. There are now two kinds of limits:

| Limit | Where | Protects against |
|---|---|---|
| 300 requests per minute per IP address | Gateway | Flooding all services |
| 10 logins per 15 minutes per account and IP address, and a few more | `user-service` | Guessing passwords |

**Why not only one?** The gateway does not know what a login is, so it cannot count per account. That rule belongs to the service that owns the accounts.

**One Redis, two services:** the keys start with `gateway:` or `user-service:`, so each service only uses its own.

**If Redis is down,** requests still work without this limit, and a warning is logged.

## CORS: which websites may use the API

Suppose you are logged in, and you open another website in the same browser. Its page could secretly send requests to your finance API. Two things stand in the way: the browser hides answers from pages of other addresses, and our refresh cookie is not sent from other websites.

But our own frontend will also have another address, for example `http://localhost:5173`, while the API is on `http://localhost:8000`. **CORS** is how the API tells the browser: "this website is allowed".

```
page on http://localhost:5173 wants to call the API with an access token

browser ── OPTIONS, "Origin: http://localhost:5173", may I? ──> gateway      (the "preflight")
        <── "Access-Control-Allow-Origin: http://localhost:5173" ──
browser ── the real request ──────────────────────────────────> gateway ──> service
```

The browser asks this question by itself. You never write it in the frontend.

| Request | What the gateway does |
|---|---|
| From a website on the list | Allows it and says so in the headers |
| From any other website | `403`, and no service is asked |
| Not from a browser, such as `curl` | Continues normally, because there is no `Origin` header |

**CORS is not a login.** `curl` can leave out or invent the `Origin` header. It protects people who use a browser. The access token is still what protects the data.

**The list is empty now,** because there is no frontend yet. To add one, put this in `infra/.env` and run `dev.ps1 docker` in `gateway` again:

```
CORS_ALLOWED_ORIGINS=http://localhost:5173
```

The address must match exactly, without a `/` at the end. The gateway refuses to start with a wrong one, and `*` ("everyone") is not accepted.

## Where the code is

Read it in this order:

| File in `gateway/` | Job |
|---|---|
| `internal/proxy/proxy.go` | `NewHandler` is the list of addresses, `forward` passes requests on |
| `internal/proxy/cors.go` | Decides which websites may call the API |
| `internal/proxy/limit.go` | Refuses too many requests |
| `internal/ratelimit/ratelimit.go` | Counts in Redis |
| `internal/proxy/signedin.go` | Lets only requests with a valid token through |
| `internal/token/verify.go` | The rules for a valid token |
| `internal/token/keys.go` | Fetches the public keys and keeps them in memory |
| `internal/config/config.go` | Reads the settings |
| `cmd/gateway/main.go` | Starts and stops the server |

Passing requests on is done by `httputil.ReverseProxy`, which is part of Go. The signature check is done by `golang-jwt`, the same library `user-service` uses. `go-redis` talks to Redis.

## Try it

Start both services, each from its own folder, with `dev.ps1 docker`. Then open **Command Prompt** and use your own email and password:

```bat
cd %TEMP%
curl -i -c cookies.txt -H "Content-Type: application/json" -d "{\"email\":\"ana@example.com\",\"password\":\"a long password\"}" http://localhost:8000/api/v1/auth/login
```

It is the same login as before, only with port 8000. Copy the access token and ask for your profile:

```bat
set TOKEN=<paste the access token here>
curl -i -H "Authorization: Bearer %TOKEN%" http://localhost:8000/api/v1/users/me
```

See what the gateway did:

```bat
docker logs --tail 5 finance-gateway
```

Delete the cookie file at the end with `del cookies.txt`.

**Experiments**

1. Run `docker stop finance-user-service` and ask for your profile. Which status do you get? What does the gateway log say that the answer does not?
2. While it is still stopped, change one letter in the middle of the token and ask again. The status is different. How can the gateway know that the token is wrong without `user-service`? Then run `docker start finance-user-service`.
3. Open http://localhost:8000/.well-known/jwks.json and then http://localhost:8001/.well-known/jwks.json. Why does only one work?
4. Pretend to be another website:

   ```bat
   curl -i -H "Origin: https://evil.example" http://localhost:8000/api/v1/users/me
   ```

   Then leave out the `-H` part. Why does the status change?
5. Send 310 requests and watch the status change from `404` to `429`:

   ```bat
   for /L %i in (1,1,310) do @curl -s -o NUL -w "%{http_code} " http://localhost:8000/hello
   ```

   Wait a minute, and it works again.
