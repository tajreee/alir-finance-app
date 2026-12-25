# From a push to the server

This explains `.github/workflows/pipeline.yml`: what GitHub does with every change, and how it reaches your server.

- **CI**, continuous integration: every change is tested automatically.
- **CD**, continuous deployment: a change that passes goes to the server automatically.

## The picture

```
push to main ──> What changed?
                     │
                     ├── Go services ───┐
                     ├── Java services ─┼── all good ──> Build images ──> Deploy to the server
                     ├── Web app ───────┤                    │                    │
                     └── Contracts ─────┘                    v                    v
                                                   ghcr.io (image storage) ──> docker pull, compose up
```

Only what changed is tested, built and restarted. A pull request only runs the tests. Nothing from it reaches the server. A change in the guides starts nothing at all.

## How it knows what changed

All services are in one Git repository, a **monorepo**. So a commit alone does not say which service it belongs to. `.github/versions.sh` gives each service its own version instead: a fingerprint of its files.

```
GATEWAY_VERSION=7bd73ddc0304aa65     the same files always give the same fingerprint
```

Then there is only one question: **is there already an image with this version?** An image is only made after the tests have passed. So if it exists, this service was tested and built before, and there is nothing to do.

| You change | Tested, built and restarted |
|---|---|
| `gateway/` | The gateway |
| `web/` | The web app |
| `contracts/openapi/` | The web app, because its types come from there |
| `contracts/events/` | The four services that send or read events |
| `infra/server/` | No service, but the server gets the new settings |
| A guide (`.md`), `docs/`, `design/` | Nothing |

Contracts are part of the fingerprint because they are a promise between services. Whoever changes one must know that both sides still agree.

On the server, Docker Compose compares the image names. The same name means that the container keeps running.

| Job | What it does |
|---|---|
| **What changed?** | Compares the fingerprints with the images that exist. Takes a few seconds |
| **Go services** | Formatting, and the tests of the changed ones with a real PostgreSQL, Redis and Solace |
| **Java services** | The same for the ledger and reports |
| **Web app** | Tests and builds the app, and checks that it uses the newest contracts |
| **Contracts and server files** | Checks that they are valid |
| **Build images** | Builds images for the changed services and stores them on GitHub |
| **Deploy to the server** | Copies `infra/server` to the server and runs `deploy.sh` there. Then it opens the app like a visitor |

The tests run at the same time. If one fails, nothing after it starts, and the old versions keep running.

**Solace in the tests.** GitHub starts an empty broker for each run and configures it with `solace-setup.sh`, the same script as on the server. So the broker's configuration is tested too, not only the code.

## What happens on the server

`deploy.sh` does this, in this order:

1. Makes `.env` with random passwords, if there is none yet. They are made on the server and never leave it.
2. Gets the new images. If that fails, the old version just keeps running.
3. Makes a backup of the databases, if there is a new version of anything.
4. Starts the services that are new. The others keep running.
5. Asks every service if it works. If one does not, the job on GitHub turns red.

The versions that are running are in `.env`, for example `GATEWAY_VERSION`.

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
3. On the **Actions** page, open **Pipeline** and click **Run workflow**. Leave **everything** off.
4. Open your address and create your account.
5. On the server, in `~/alir/infra/server`, change `REGISTRATION` in `.env` to `closed` and run `docker compose up -d`.

After that, every push to `main` is on the server a few minutes after the tests pass.

## Security updates

The images contain a small Linux and, for two services, Java. Those get security updates too, but a service that you do not change is never built again. So once a month, click **Run workflow** and turn on **everything**. It tests, builds and restarts all six.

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
2. **Change a contract.** Add a field in `contracts/openapi/ledger-service.v1.yaml` without running `npm run api`. The job **Web app** notices.
3. **Change one service.** Change a log message in the gateway and push. On the page of the run, **What changed?** shows `changed=gateway`. On the server, `docker compose ps` shows that only the gateway is new.
