# How the web app works

This explains step 1 of phase 7: the Vue project, login and registration, the menu, and the two themes. To start the app, see [web/README.md](../../web/README.md). The next steps have their own guides: [accounts and transactions](frontend-accounts-and-transactions.md), [the overview and budgets](frontend-overview-and-budgets.md), and [recurring payments, reports and settings](frontend-recurring-reports-settings.md).

## The idea

```
browser ── http://localhost:5173 ──> Vite ── /api/... ──> gateway (port 8000) ──> the services
                                      │
                                      └── everything else: the app itself
```

Vite is the development server. It gives the browser the app, and passes requests that start with `/api` on to the gateway. So the browser sees only one website. This matters for the login cookie, which the browser only sends to the website it came from.

## Vue in five minutes

A Vue app is made of **components**. Each is one `.vue` file with up to three parts:

```vue
<script setup lang="ts">
import { ref } from 'vue'

const count = ref(0)          // a value that Vue watches
</script>

<template>
  <button @click="count++">Clicked {{ count }} times</button>
</template>

<style scoped>
button { font-weight: 600; }  /* only for this component */
</style>
```

When `count` changes, Vue updates the page by itself. You never write "find the button and change its text".

| You see | It means |
|---|---|
| `{{ value }}` | Show the value. Vue makes it safe, so text from a user cannot become code. |
| `:busy="value"` | Give a value to a component or an element |
| `@click="action"` | Do something when it happens |
| `v-model="values.email"` | Connect a field with a value, in both directions |
| `v-if`, `v-for` | Show only if, repeat for each |
| `computed(...)` | A value that is calculated from others and follows them |

## Where things are

| Place in `web/src` | What it does |
|---|---|
| `main.ts` | Starts the app |
| `router/` | Which address shows which page, and which pages need a login |
| `views/` | One file per page |
| `layouts/` | What is around the pages: the menu, or the dark login page |
| `components/` | Parts that several pages use, such as `FormField` and `BaseButton` |
| `stores/session.ts` | Who is logged in. A "store" (from the library Pinia) is a value that all pages share. |
| `api/client.ts` | Sends requests to the gateway. All pages use it. |
| `api/*-service.d.ts` | Types made from the contracts. Do not edit them. |
| `form.ts` | Checks a form, sends it once, and shows what went wrong |
| `theme.ts`, `styles/tokens.css` | Light, dark and automatic |
| `guilloche.ts` | Calculates the banknote patterns |

## What happens when you log in

1. `LoginView` checks the fields and calls `session.login()`.
2. `api/client.ts` sends `POST /api/v1/auth/login`.
3. `user-service` answers with two tokens:
   - The **access token** is in the answer. The client keeps it in a variable, only in memory. It is valid for 15 minutes.
   - The **refresh token** is in a cookie marked `HttpOnly`: the browser sends it, but no JavaScript can read it.
4. The store loads your profile, and the router opens the overview.

**Why not keep the access token in `localStorage`?** Every script on the page can read it, also one that an attacker managed to add. In memory it is much harder to reach, and it is gone when you close the page.

**What about a reload?** The memory is empty then. The router waits for `session.start()`, which uses the cookie to get a new access token. That is why you stay logged in.

`localStorage` contains only small settings, such as `alir.signed-in` (there may be a session, so it is worth asking). [The full list](frontend-recurring-reports-settings.md#what-the-browser-remembers) has no tokens and no amounts.

## Only one refresh at a time

A refresh token works only once. Using it twice looks as if someone stole it, and `user-service` then ends the session ([why](login-and-redis.md)). This is good for security, but easy to trigger by accident: a page that sends three requests at once, or a browser that opens six tabs again.

`refresh()` in `api/client.ts` prevents both:

```ts
refreshing ??= navigator.locks.request('alir.refresh', async () => { ... })
```

- `refreshing ??=` is for one tab: if a refresh is already running, everybody waits for the same one.
- `navigator.locks` is for all tabs: the browser lets only one of them in. The next tab then already has the new cookie.

## If something goes wrong

| What happens | What the app does |
|---|---|
| The access token expired | Gets a new one and sends the request again. You notice nothing. |
| The session ended (`401` for the refresh) | Opens the login page |
| The server does not answer | Says so. You stay logged in, because the session may be fine. |
| A field is wrong (`400`) | Shows the message of the service below that field |
| You log out in one tab | All other tabs go to the login page too |

The router's check is only for convenience. Anyone can change JavaScript in their own browser. Your data is protected by the gateway and by each service, which check the access token again.

## The two themes

Every colour has a name and two values in `styles/tokens.css`:

```css
--ink: light-dark(#10201c, #eaf2ef);
```

The browser takes the first in the light theme and the second in the dark one. "Automatic" follows Windows. A choice in Settings is stored as `alir.theme`, and a short script, `public/theme.js`, reads it before anything is drawn. Otherwise the page would flash white at night.

In components, use only the names (`var(--ink)`), never a colour like `#10201c`. Then both themes work by themselves.

## Try it

Start the app, open http://localhost:5173, and press F12 for the developer tools.

1. **See the tokens.** Open the tab **Network** and log in. Click `login`, then **Response**: there is the access token. Under **Headers** you find `Set-Cookie` with the refresh token.
2. **See what JavaScript cannot see.** Open the tab **Console**, type `document.cookie` and press Enter. The answer is empty, although the cookie exists: look under **Application > Cookies**.
3. **See a refresh.** Reload the page. In **Network** you see `refresh` first, then `me`.
4. **Stop the backend.** Run `docker stop finance-gateway` and reload. Then run `docker start finance-gateway` and click **Try again**. You are still logged in.
5. **Change something.** Open `web/src/views/LoginView.vue`, change the text `See where your money went this month.` and save. The page changes without a reload.

## Not done yet

- `npm run dev` is for your computer only. For a server, see [Running Alir on a server](server.md).
- `npm audit` lists a few problems of medium severity in `@vue/test-utils`. It is only used by the tests and is not part of the app.
