<script setup lang="ts">
import { ChartColumn, Gauge, LayoutDashboard, List, LogOut, Repeat, Settings, Wallet } from '@lucide/vue'
import { onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'

import { ApiError } from '@/api/client'
import BrandMark from '@/components/BrandMark.vue'
import BaseButton from '@/components/BaseButton.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import NotePaper from '@/components/NotePaper.vue'
import ThemeButton from '@/components/ThemeButton.vue'
import TransactionDialog from '@/components/TransactionDialog.vue'
import { entry } from '@/entry'
import { accountColor } from '@/looks'
import { rupiah } from '@/money'
import { isShortcut } from '@/shortcut'
import { useAlerts } from '@/stores/budgets'
import { useLedger } from '@/stores/ledger'
import { useSession } from '@/stores/session'

const MENU = [
  { name: 'overview', label: 'Overview', icon: LayoutDashboard },
  { name: 'transactions', label: 'Transactions', icon: List },
  { name: 'accounts', label: 'Accounts', icon: Wallet },
  { name: 'budgets', label: 'Budgets', icon: Gauge },
  { name: 'reports', label: 'Reports', icon: ChartColumn },
  { name: 'recurring', label: 'Recurring', icon: Repeat },
  { name: 'settings', label: 'Settings', icon: Settings },
]

const session = useSession()
const ledger = useLedger()
const alerts = useAlerts()
const route = useRoute()
const main = useTemplateRef('main')
const problem = ref('')

// The page does not reload, so a screen reader would not notice the change. Moving the focus tells it.
watch(
  () => route.path,
  () => main.value?.focus({ preventScroll: true }),
  { flush: 'post' },
)

function press(event: KeyboardEvent) {
  if (!isShortcut(event) || ledger.open.length === 0) return
  event.preventDefault() // or the letter would be typed into the first field
  entry.value = 'new'
}
onMounted(() => window.addEventListener('keydown', press))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', press)
  entry.value = undefined // the next user must not see it
})

async function logout() {
  problem.value = ''
  try {
    await session.logout() // main.ts then opens the login page
  } catch (error) {
    if (!(error instanceof ApiError)) throw error
    problem.value = `You are still logged in. ${error.message}`
  }
}
</script>

<template>
  <div class="app">
    <a class="skip" href="#content">Skip to the content</a>
    <aside>
      <BrandMark class="brand" />
      <nav aria-label="Main menu">
        <RouterLink v-for="item in MENU" :key="item.name" :to="{ name: item.name }" :title="item.label">
          <component :is="item.icon" :size="20" aria-hidden="true" /><span>{{ item.label }}</span>
          <b v-if="item.name === 'budgets' && alerts.unread.length" :aria-label="`${alerts.unread.length} new ${alerts.unread.length === 1 ? 'alert' : 'alerts'}`">{{ alerts.unread.length }}</b>
        </RouterLink>
      </nav>
      <section v-if="ledger.open.length" class="accounts" aria-labelledby="side-accounts">
        <h2 id="side-accounts">Accounts</h2>
        <RouterLink v-for="account in ledger.open" :key="account.id" :to="{ name: 'accounts' }" aria-current-value="false">
          <NotePaper tiny :color="accountColor(account, ledger.accounts)" /><span><strong>{{ account.name }}</strong>{{ rupiah(account.balance) }}</span>
        </RouterLink>
        <p>Net worth<strong>{{ rupiah(ledger.netWorth) }}</strong></p>
      </section>
      <div class="user">
        <ErrorMessage class="problem" :message="problem" />
        <span class="avatar" aria-hidden="true">{{ [...(session.user?.displayName ?? '')][0]?.toUpperCase() }}</span>
        <span class="name">{{ session.user?.displayName }}</span>
        <ThemeButton />
        <button type="button" class="logout" aria-label="Log out" title="Log out" @click="logout"><LogOut :size="20" aria-hidden="true" /></button>
      </div>
    </aside>
    <main id="content" ref="main" tabindex="-1">
      <div v-if="ledger.state === 'failed' && ledger.accounts.length" class="old" role="status">
        <span>Saved, but your balances here may be old.</span><BaseButton kind="secondary" @click="ledger.load">Load again</BaseButton>
      </div>
      <RouterView />
    </main>
    <TransactionDialog v-if="entry" :key="entry === 'new' ? 'new' : entry.id" :transaction="entry === 'new' ? undefined : entry" @close="entry = undefined" />
  </div>
</template>

<style scoped>
.app {
  display: grid;
  grid-template-columns: 248px minmax(0, 1fr);
  min-height: 100dvh;
}
.skip {
  position: fixed;
  top: 8px;
  left: 8px;
  z-index: 2;
  padding: 10px 16px;
  border-radius: var(--radius-control);
  background: var(--raised);
  box-shadow: var(--shadow-card);
}
.skip:not(:focus) {
  clip-path: inset(50%);
}
aside {
  position: sticky;
  top: 0;
  display: flex;
  flex-direction: column;
  height: 100dvh;
  padding: 26px 14px 24px;
  overflow-y: auto;
}
.brand {
  margin: 0 10px 32px;
}
nav {
  display: grid;
  gap: 4px;
}
nav a {
  display: flex;
  align-items: center;
  gap: 13px;
  height: 42px;
  padding-inline: 13px;
  border-radius: var(--radius-control);
  color: var(--ink-2);
  text-decoration: none;
  transition: color 150ms var(--ease-out);
}
nav a {
  position: relative;
}
nav b {
  display: grid;
  place-items: center;
  min-width: 22px;
  height: 22px;
  margin-left: auto;
  padding-inline: 6px;
  border-radius: 11px;
  background: light-dark(#b3261e, #c5453b);
  font-size: 0.75rem;
  color: #fff;
}
nav a:hover {
  color: var(--ink);
}
nav a[aria-current] {
  background: var(--raised);
  box-shadow: var(--shadow-card);
  color: var(--ink);
}
nav a[aria-current] svg {
  color: var(--accent);
  stroke-width: 2.25;
}
.accounts {
  margin-top: 28px;
  font-size: 0.8125rem;
}
.accounts h2,
.accounts p {
  padding-inline: 14px;
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--ink-3);
}
.accounts a {
  display: flex;
  align-items: center;
  gap: 11px;
  min-height: 50px;
  padding-inline: 13px;
  border-radius: var(--radius-control);
  font-weight: 400;
  text-decoration: none;
  color: var(--ink-2);
}
.accounts a:hover {
  background: var(--pill);
}
.accounts a span {
  min-width: 0;
}
.accounts strong {
  display: block;
  overflow: hidden;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--ink);
}
.accounts p {
  margin: 8px 14px 0;
  padding: 12px 0 0;
  border-top: 1px solid var(--line);
}
.accounts p strong {
  font-size: 1.0625rem;
  line-height: 1.45;
  font-weight: 700;
}
.old {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 20px;
  padding: 10px 10px 10px 20px;
  border-radius: var(--radius-card);
  background: var(--surface);
  box-shadow: var(--shadow-card);
}
.user {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: auto;
  padding: 24px 6px 0 12px;
}
.problem {
  flex-basis: 100%;
}
.avatar {
  display: grid;
  place-items: center;
  flex: none;
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: light-dark(#cfe1d9, #1e3a32);
  font-weight: 700;
  color: var(--accent);
}
.name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.logout {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border: 0;
  border-radius: 50%;
  background: none;
  color: var(--ink-3);
}
.logout:hover {
  color: var(--ink);
}
main {
  padding: 26px 32px 32px 24px;
  outline: none;
}

/* On a phone the menu is at the bottom, where the thumb is. */
@media (width < 860px) {
  .app {
    display: block;
  }
  aside {
    position: static;
    flex-direction: row;
    align-items: center;
    justify-content: space-between;
    height: auto;
    padding: 12px 16px;
    overflow: visible;
  }
  .brand {
    margin: 0;
  }
  nav {
    position: fixed;
    inset: auto 0 0;
    z-index: 1;
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
    gap: 0;
    padding: 6px 8px calc(6px + env(safe-area-inset-bottom));
    border-top: 1px solid var(--rule);
    background: var(--surface);
  }
  nav a {
    justify-content: center;
    height: 48px;
    padding: 0;
  }
  nav a[aria-current] {
    background: var(--selected);
    box-shadow: none;
  }
  nav b {
    position: absolute;
    top: 2px;
    left: 55%;
    min-width: 18px;
    height: 18px;
    padding-inline: 4px;
  }
  nav span {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
  .accounts {
    display: none;
  }
  .user {
    justify-content: end;
    margin: 0;
    padding: 0;
  }
  .avatar,
  .name {
    display: none;
  }
  main {
    padding: 12px 16px 96px;
  }
}
</style>
