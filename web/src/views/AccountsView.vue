<script setup lang="ts">
import { Plus, TrendingDown, TrendingUp } from '@lucide/vue'
import { computed, onWatcherCleanup, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { type Account, type NetWorth, netWorth } from '@/api/ledger'
import AccountDialog from '@/components/AccountDialog.vue'
import AccountNote from '@/components/AccountNote.vue'
import BaseButton from '@/components/BaseButton.vue'
import NetWorthChart from '@/components/NetWorthChart.vue'
import PageState from '@/components/PageState.vue'
import { addMonths, monthOf, shortMonth, today } from '@/dates'
import { accountColor } from '@/looks'
import { change, rupiah } from '@/money'
import { useTransactions } from '@/month'
import { useLedger } from '@/stores/ledger'
import { useSession } from '@/stores/session'

const ledger = useLedger()
const route = useRoute()
const router = useRouter()
const month = ref(monthOf(today(useSession().user!.timezone)))
const { transactions, state } = useTransactions(month)

const archived = computed(() => ledger.accounts.filter((account) => account.archived))

/** What happened in each account this month, in words. */
function news(account: Account): string {
  if (state.value !== 'ready') return ''
  let [came, went] = [0, 0]
  for (const t of transactions.value) {
    if ((t.type === 'INCOME' && t.accountId === account.id) || t.toAccountId === account.id) came += t.amount
    else if (t.accountId === account.id) went += t.amount
  }
  const name = shortMonth(month.value)
  if (came && went) return `In ${name}: ${change(came)}, ${change(-went)}`
  return came || went ? `${change(came - went)} in ${name}` : `No changes in ${name}`
}

// report-service hears about changes through Solace, usually within a second. So ask again if its
// answer is not the same as the ledger's yet.
const history = ref<NetWorth[]>([])
const TRIES = 4
watch(
  () => [ledger.changes, ledger.accounts.length > 0 && ledger.state === 'ready'] as const,
  async ([, ready]) => {
    if (!ready) return
    let outdated = false
    onWatcherCleanup(() => (outdated = true))
    for (let i = 0; i < TRIES && !outdated; i++) {
      const found = await netWorth(addMonths(month.value, -11), month.value).catch(() => []) // the page is useful without the chart
      if (outdated) return
      history.value = found
      if (found.at(-1)?.netWorth === ledger.netWorth) return
      await new Promise((resolve) => setTimeout(resolve, 1000))
    }
  },
  { immediate: true },
)
const difference = computed(() => (history.value.length > 1 ? history.value.at(-1)!.netWorth - history.value.at(-2)!.netWorth : 0))

const editing = ref<Account | 'new' | undefined>(route.query.add ? 'new' : undefined)
function close() {
  editing.value = undefined
  if (route.query.add) void router.replace({ query: {} })
}
</script>

<template>
  <header class="page-head">
    <h1>Accounts</h1>
    <BaseButton @click="editing = 'new'"><Plus :size="18" aria-hidden="true" />Add account</BaseButton>
  </header>

  <PageState v-if="ledger.state !== 'ready' && !ledger.accounts.length" :state="ledger.state === 'failed' ? 'failed' : 'loading'" @retry="ledger.load" />
  <template v-else>
    <section v-if="ledger.accounts.length" class="card worth">
      <div>
        <h2>Net worth</h2>
        <p class="total">{{ rupiah(ledger.netWorth) }}</p>
        <p v-if="history.length" class="difference" :class="{ less: difference < 0 }"><component :is="difference < 0 ? TrendingDown : TrendingUp" :size="18" aria-hidden="true" />{{ change(difference) }} this month</p>
        <dl>
          <div><dt>You have</dt><dd>{{ rupiah(ledger.have) }}</dd></div>
          <div class="owe"><dt>You owe</dt><dd>{{ rupiah(ledger.owe) }}</dd></div>
        </dl>
      </div>
      <NetWorthChart v-if="history.length" :months="history" />
      <p v-else class="no-chart">The chart is not available at the moment.</p>
    </section>

    <h2 class="title">Your accounts</h2>
    <ul class="notes">
      <li v-for="account in ledger.open" :key="account.id">
        <button type="button" class="open" :aria-label="`Change ${account.name}, ${rupiah(account.balance)}`" @click="editing = account">
          <AccountNote :name="account.name" :type="account.type" :balance="account.balance" :color="accountColor(account, ledger.accounts)" :savings="account.savings" :text="news(account)" />
        </button>
      </li>
      <li>
        <button type="button" class="add" @click="editing = 'new'">
          <span class="plus"><Plus :size="22" aria-hidden="true" /></span><strong>Add an account</strong><span>Bank, e-wallet, cash or loan</span>
        </button>
      </li>
    </ul>

    <details v-if="archived.length" class="archived">
      <summary>Archived ({{ archived.length }})</summary>
      <ul>
        <li v-for="account in archived" :key="account.id" class="card"><strong>{{ account.name }}</strong><span>{{ rupiah(account.balance) }}</span><BaseButton kind="secondary" :aria-label="`Change ${account.name}`" @click="editing = account">Change</BaseButton></li>
      </ul>
    </details>
  </template>

  <AccountDialog v-if="editing" :account="editing === 'new' ? undefined : editing" @close="close" />
</template>

<style scoped>
.worth {
  display: grid;
  grid-template-columns: minmax(260px, 340px) minmax(0, 1fr);
  gap: 24px 48px;
  align-items: center;
  padding: 26px 32px 26px 28px;
}
.worth h2 {
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--ink-2);
}
.total {
  font-size: clamp(1.75rem, 2.7vw, 2.375rem);
  line-height: 1.32;
  font-weight: 700;
  letter-spacing: -0.03em;
}
.difference {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 6px;
  font-weight: 600;
  color: var(--accent);
}
.less {
  color: var(--ink-2);
}
dl {
  display: grid;
  gap: 14px;
  margin: 34px 0 0;
}
dl div {
  padding-left: 12px;
  border-left: 4px solid var(--accent);
}
dl .owe {
  border-color: light-dark(#26332f, #8fa39c);
}
dt {
  font-size: 0.8125rem;
  color: var(--ink-3);
}
dd {
  margin: 0;
  font-size: 1.0625rem;
  font-weight: 700;
}
.no-chart {
  text-align: center;
  color: var(--ink-3);
}
.title {
  margin: 18px 0 12px;
}
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
.notes {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(300px, 100%), 1fr));
  gap: 20px;
}
.open,
.add {
  display: block;
  width: 100%;
  height: 100%;
  padding: 0;
  border: 0;
  border-radius: 20px;
  background: none;
  transition: translate 200ms var(--ease-out);
}
.open:hover {
  translate: 0 -3px;
}
.add {
  display: grid;
  gap: 2px;
  align-content: center;
  justify-items: center;
  min-height: 246px;
  border: 1.5px dashed var(--line);
  color: var(--ink-3);
}
.add:hover {
  border-color: var(--accent);
}
.add strong {
  font-size: 0.9375rem;
  font-weight: 600;
  color: var(--ink);
}
.add > span {
  font-size: 0.8125rem;
}
.add .plus {
  display: grid;
  place-items: center;
  width: 48px;
  height: 48px;
  margin-bottom: 12px;
  border-radius: 50%;
  background: var(--raised);
  box-shadow: var(--shadow-card);
  color: var(--accent);
}
.archived {
  margin-top: 28px;
}
summary {
  width: fit-content;
  font-weight: 600;
  color: var(--ink-2);
  cursor: pointer;
}
.archived li {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-top: 12px;
  padding-block: 12px;
}
.archived span {
  margin-left: auto;
  color: var(--ink-2);
}
@media (width < 1080px) {
  .worth {
    grid-template-columns: minmax(0, 1fr);
  }
  dl {
    display: flex;
    gap: 32px;
    margin-top: 18px;
  }
}
@media (width < 560px) {
  .worth {
    padding: 20px 16px;
  }
}
</style>
