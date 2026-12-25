# From a push to the server

This explains `.github/workflows/pipeline.yml`: what GitHub does with every change, and how it reaches your server.

- **CI**, continuous integration: every change is tested automatically.
- **CD**, continuous deployment: a change that passes goes to the server automatically.

## The picture

```
push to main
   │
   ├── Go services ────────┐
   ├── Java services ──────┼── all good ──> Build images ──> Deploy to the server
   └── Web app, contracts ─┘                    │                    │
                                                v                    v
                                      ghcr.io (image storage) ──> docker compose pull and up
```

A pull request only runs the three tests. Nothing from it reaches the server.

| Job | What it does |
|---|---|
| **Go services** | Formatting, and all tests with a real PostgreSQL, Redis and Solace |
| **Java services** | The same for the ledger and reports |
| **Web app and contracts** | Tests and builds the app, checks the contracts, and checks that the app uses their newest version |
| **Build images** | Builds the six images and stores them on GitHub |
| **Deploy to the server** | Copies `infra/server` to the server and runs `deploy.sh` there. Then it opens the app like a visitor |

The three tests run at the same time. If one fails, nothing after it starts, and the old version keeps running.

**Solace in the tests.** GitHub starts an empty broker for each run and configures it with `solace-setup.sh`, the same script as on the server. So the broker's configuration is tested too, not only the code.

## What happens on the server

`deploy.sh` does this, in this order:

1. Makes `.env` with random passwords, if there is none yet. They are made on the server and never leave it.
2. Gets the new images. If that fails, the old version just keeps running.
3. Makes a backup of the databases.
4. Starts the new version.
5. Asks every service if it works. If one does not, the job on GitHub turns red.

Each image is named after its commit, for example `alir-gateway:851430d...`. So you always know which code is running: look at `IMAGE_TAG` in `.env`.

## What you do once

### On the server

1. **Docker** with the Compose plugin, from Docker's own packages. The programs `openssl` and `tar` must be there too.
2. **At least 4 GB of memory.** The small free machine with 1 GB (`VM.Standard.E2.1.Micro`) is not enough for Solace.
3. **Ports 80 and 443** must be open for everybody. Oracle has two walls: the security list of your network in the Oracle console, and often a firewall on the machine itself.
4. **A domain** that points to the server's address. Caddy needs it for the certificate.
5. **A user for deployments** that may use Docker, for example `deploy` in the group `docker`. Careful: whoever may use Docker can do everything on that machine. So make a key that is only for GitHub.

Make that key on your own computer, without a password, because GitHub cannot type one:

```powershell
ssh-keygen -t ed25519 -f alir-deploy -C github-deploy
```

`alir-deploy.pub` goes into `~/.ssh/authorized_keys` of the user on the server. `alir-deploy` goes to GitHub as a secret, and then you delete it from your computer. Never put it in the project.

### On GitHub

In your repository, **Settings**, **Secrets and variables**, **Actions**.

Tab **Secrets**. Nobody can read them again after you save them, not even you:

| Secret | Value |
|---|---|
| `SERVER_HOST` | The address of the server, such as `203.0.113.7` |
| `SERVER_USER` | The user for deployments |
| `SERVER_SSH_KEY` | Everything in the file `alir-deploy` |
| `SERVER_KNOWN_HOSTS` | The result of `ssh-keyscan 203.0.113.7` |

`SERVER_KNOWN_HOSTS` is how GitHub knows that it talks to your server and not to somebody who pretends to be it. Compare it with the server itself: `ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub` there must show the same fingerprint as `ssh-keyscan 203.0.113.7 | ssh-keygen -lf -` on your computer.

Tab **Variables**:

| Variable | Value |
|---|---|
| `SERVER_ARCH` | `arm64` for an Ampere machine, `amd64` for Intel or AMD. Without it, `arm64`. On the server, `uname -m` says `aarch64` or `x86_64` |
| `DOMAIN` | The address of the app, such as `money.example.com`. **Set this last.** As long as it is missing, nothing is deployed |

You need no password for the images. GitHub gives each run a token that stops working when the run ends.

### The first time

1. Push to `main`. The tests and **Build images** run, and **Deploy** is skipped.
2. Prepare the server, and add the secrets and variables.
3. On the **Actions** page, open **Pipeline** and click **Run workflow**.
4. Open your address and create your account.
5. On the server, in `~/alir/infra/server`, change `REGISTRATION` in `.env` to `closed` and run `docker compose up -d`.

After that, every push to `main` is on the server a few minutes after the tests pass.

## Go back to an older version

On the **Actions** page, open an older run that worked, open its job **Deploy to the server**, and click **Re-run this job**.

This changes the code, not the data. If the newer version has changed the databases, look at the [backups](server.md#backups) too.

## Costs

The free plan for a private repository includes a fixed amount of Actions use per month. Each push to `main` uses some of it, and a public repository uses nothing. You see your use in your GitHub settings under **Billing**.

## Why it is built like this

- **Tests on GitHub, not on the server.** Building Java and Go needs more memory than running them.
- **Fixed versions of the actions.** An action is code by other people that sees our secrets. `actions/checkout@3d3c42e...` can never change, a name like `@v7` can. Dependabot makes a pull request once a month when there are newer ones.
- **Few rights.** Each job may only read the code. Only **Build images** may store images.

## Try it

1. **Break a test.** On a new branch, change `requestLimit` in `gateway/internal/proxy/limit.go` to a word, push, and open a pull request. The job **Go services** turns red and shows the line.
2. **Change a contract.** Add a field in `contracts/openapi/ledger-service.v1.yaml` without running `npm run api`. The job **Web app and contracts** notices.
3. **Follow a version.** After a deployment, compare `IMAGE_TAG` in `.env` on the server with `git log`.
