# Alir, the web app

The browser app for the finance services, built with Vue 3, TypeScript and Vite. It talks only to the gateway. [How it works](../docs/guides/frontend.md) explains the code.

## Start it

1. Start the backend, see [Start the services](../README.md#start-the-services).
2. Once only: allow this app in the gateway. Put this line in `infra/.env`, then start the gateway again with `gateway\dev.ps1 docker`.

   ```
   CORS_ALLOWED_ORIGINS=http://localhost:5173
   ```

3. In the folder `web`:

   ```powershell
   npm.cmd install
   npm.cmd run dev
   ```

4. Open http://localhost:5173. Use this address and not `127.0.0.1`: for the browser and the gateway, these are two different websites.

You need Node.js 24.15 or newer. `npm.cmd` is the same as `npm`, but also works where Windows blocks PowerShell scripts.

## Commands

| Command | What it does |
|---|---|
| `npm.cmd run dev` | Starts the app and updates it while you change the code |
| `npm.cmd test` | Runs the tests. They need no backend. |
| `npm.cmd run type-check` | Checks the types |
| `npm.cmd run build` | Checks the types and builds the files for a web server in `dist/` |
| `npm.cmd run api` | Creates the types in `src/api/user-service.d.ts` again. Run it after changing the contract. |

## Settings

| Variable | Default | Meaning |
|---|---|---|
| `GATEWAY_URL` | `http://127.0.0.1:8000` | Where `npm run dev` sends requests to `/api` |

The app has no secrets. Everything in it can be read by anyone who opens it.
