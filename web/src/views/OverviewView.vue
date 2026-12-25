<script setup lang="ts">
import { ChevronRight, Plus, TrendingDown, TrendingUp, Wallet } from '@lucide/vue'
import { computed, onWatcherCleanup, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { listRules, type RecurringRule } from '@/api/ledger'
import BalanceLine from '@/components/BalanceLine.vue'
import BaseButton from '@/components/BaseButton.vue'
import CategoryTiles from '@/components/CategoryTiles.vue'
import DarkPanel from '@/components/DarkPanel.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import FirstDay from '@/components/FirstDay.vue'
import LookBadge from '@/components/LookBadge.vue'
import MonthPicker from '@/components/MonthPicker.vue'
import PageState from '@/components/PageState.vue'
import PopoverButton from '@/components/PopoverButton.vue'
import TransactionRow from '@/components/TransactionRow.vue'
import { addDays, addMonths, dayName, daysBetween, isMonth, lastDay, monthName, monthOf, partOfDay, shortMonth, today } from '@/dates'
import { useDescribe } from '@/describe'
import { entry } from '@/entry'
import { categoryLook } from '@/looks'
import { rupiah } from '@/money'
import { useTransactions } from '@/month'
import { balances, level, outlook, plan, spentPerCategory } from '@/overview'
import { useSpendable } from '@/spendable'
import { useBudgets } from '@/stores/budgets'
import { useLedger } from '@/stores/ledger'
import { useSession } from '@/stores/session'

const ledger = useLedger()
const user = useSession().user!
const now = today(user.timezone)
const route = useRoute()
const router = useRouter()
const { look, title } = useDescribe()

const month = computed({
  get: () => (isMonth(route.query.month) && route.query.month <= monthOf(now) ? route.query.month : monthOf(now)),
  set: (value) => void router.replace({ query: value === monthOf(now) ? {} : { month: value } }),
})
const running = computed(() => month.value === monthOf(now))

const { transactions: all, state, retry } = useTransactions(month, true)
const transactions = computed(() => all.value.filter((t) => monthOf(t.date) === month.value))
const { budgets } = useBudgets(month, all, state)

const rules = ref<RecurringRule[]>([])
watch(
  () => ledger.changes,
  async () => {
    let outdated = false
    onWatcherCleanup(() => (outdated = true))
    const found = await listRules().catch(() => []) // the page is useful without them
    if (!outdated) rules.value = found
  },
  { immediate: true },
)

const { choices, spendable, count, problem } = useSpendable()
const line = computed(() => {
  const accounts = new Set(spendable.value.map((account) => account.id))
  const planned = running.value ? plan(rules.value, addDays(now, 1), lastDay(month.value)) : []
  return balances(month.value, now, spendable.value.reduce((sum, account) => sum + account.balance, 0), accounts, all.value, planned)
})
// Today's money. The balances of the ledger also count what is recorded for later dates.
const available = computed(() => (running.value ? line.value.days.find((d) => d.date === now)! : line.value.days.at(-1)!).balance)
const names = computed(() => {
  if (!spendable.value.length) return 'No account is chosen'
  if (spendable.value.length > 3) return `${spendable.value.length} accounts`
  return new Intl.ListFormat('en-GB').format(spendable.value.map((account) => account.name))
})

const sum = (type: string) => transactions.value.reduce((total, t) => total + (t.type === type ? t.amount : 0), 0)
const income = computed(() => sum('INCOME'))
const expenses = computed(() => sum('EXPENSE'))
const spent = computed(() => spentPerCategory(transactions.value))

const attention = computed(() => {
  if (!running.value) return []
  const problems = budgets.value
    .filter((b) => level(b.percent) !== 'fine')
    .sort((a, b) => b.percent - a.percent)
    .map((b) => {
      const { left, daysLeft } = outlook(b, now)
      const days = daysLeft === 0 ? 'today' : `${daysLeft} ${daysLeft === 1 ? 'day' : 'days'}`
      const over = left < 0
      return { id: b.categoryId, kind: level(b.percent), look: categoryLook(ledger.category(b.categoryId)), title: over ? `${rupiah(-left)} over the limit` : `${rupiah(left)} left for ${days}`, text: over ? `${b.categoryName}, limit ${rupiah(b.limit)}` : `${b.categoryName} has used ${b.percent}%`, to: 'budgets' }
    })
  const paused = rules.value.filter((r) => r.paused && r.pausedReason).map((r) => ({ id: r.id, kind: 'fine', look: look(r), title: `${title(r)} is paused`, text: r.pausedReason!.includes('archived') ? 'Something it needs was archived' : 'It could not be recorded', to: 'recurring' }))
  return [...problems, ...paused]
})
const upcoming = computed(() => {
  if (!running.value) return []
  const recorded = all.value.filter((t) => t.date > now).map((t) => ({ ...t, title: title(t) }))
  const planned = plan(rules.value, addDays(now, 1), lastDay(addMonths(month.value, 1))).map((p) => ({ ...p, title: p.title || title({ ...p, description: '' }) }))
  return [...recorded, ...planned].sort((a, b) => a.date.localeCompare(b.date)).slice(0, 4)
})
const inDays = (date: string) => (daysBetween(now, date) === 1 ? 'Tomorrow' : `In ${daysBetween(now, date)} days`)
</script>

<template>
  <header class="page-head">
    <template v-if="ledger.accounts.length">
      <h1>Good {{ partOfDay(user.timezone) }}, {{ user.displayName }}</h1>
      <MonthPicker v-model="month" :last="monthOf(now)" />
      <BaseButton v-if="ledger.open.length" title="Or press N" @click="entry = 'new'"><Plus :size="18" aria-hidden="true" />Add transaction</BaseButton>
    </template>
    <h1 v-else>Welcome, {{ user.displayName }}</h1>
  </header>

  <FirstDay v-if="ledger.state === 'ready' && !ledger.accounts.length" />
  <DarkPanel v-else-if="!ledger.accounts.length" class="waiting">
    <template v-if="ledger.state === 'failed'">
      <h2>We could not load your accounts</h2>
      <p>Your data is safe. Please try again in a moment.</p>
      <BaseButton kind="secondary" @click="ledger.load">Try again</BaseButton>
    </template>
    <div v-else role="status">
      <template v-if="ledger.preparing">
        <h2>We are preparing your account</h2>
        <p>This takes a few seconds, and only the first time.</p>
      </template>
      <p v-else class="loading">Loading…</p>
    </div>
  </DarkPanel>
  <section v-else-if="state !== 'ready'" class="card"><PageState :state @retry="retry" /></section>

  <template v-else>
    <DarkPanel class="hero">
      <div class="numbers">
        <div>
          <h2>{{ running ? 'Available to spend' : `What you had at the end of ${monthName(month)}` }}</h2>
          <p class="available">{{ rupiah(available) }}</p>
          <p class="from">
            {{ names }}.
            <PopoverButton class="choose" panel="Accounts that count">
              <template #button>Choose accounts</template>
              <p class="question">Which money is there to be spent?</p>
              <label v-for="account in choices" :key="account.id" class="choice"><input type="checkbox" :checked="spendable.includes(account)" @change="count(account.id, $event.target as HTMLInputElement)" />{{ account.name }}<span>{{ rupiah(account.balance) }}</span></label>
              <p class="note">An account that you leave out is marked as savings.</p>
              <ErrorMessage :message="problem" />
            </PopoverButton>
            <template v-if="running && ledger.owe > 0"> You still owe {{ rupiah(ledger.owe) }}.</template>
          </p>
        </div>
        <dl>
          <div><dt><TrendingUp :size="16" aria-hidden="true" />Came in</dt><dd>{{ rupiah(income) }}</dd></div>
          <div class="out"><dt><TrendingDown :size="16" aria-hidden="true" />Went out</dt><dd>{{ rupiah(expenses) }}</dd></div>
          <div><dt><Wallet :size="16" aria-hidden="true" />Left over</dt><dd>{{ rupiah(income - expenses) }}</dd></div>
        </dl>
      </div>
      <BalanceLine :balances="line" :today="now" />
    </DarkPanel>

    <div class="columns" :class="{ single: !attention.length && !upcoming.length }">
      <div>
        <header class="section"><h2>Where your money went</h2><span v-if="expenses">{{ rupiah(expenses) }} in total</span></header>
        <CategoryTiles v-if="expenses" :month :spent :budgets />
        <p v-else class="card nothing">Nothing spent in {{ shortMonth(month) }} yet.</p>
        <section class="card latest">
          <header class="section"><h2>Latest</h2><RouterLink :to="{ name: 'transactions', query: running ? {} : { month } }">See all</RouterLink></header>
          <ul v-if="transactions.length"><li v-for="t in transactions.slice(0, 3)" :key="t.id"><TransactionRow :transaction="t" /></li></ul>
          <p v-else class="nothing">Nothing recorded in {{ shortMonth(month) }}.</p>
        </section>
      </div>
      <div class="side">
        <section v-if="attention.length" class="card">
          <h2>Needs attention</h2>
          <ul>
            <li v-for="item in attention" :key="item.id">
              <RouterLink :to="{ name: item.to }" class="problem"><LookBadge :look="item.look" :size="38" /><span><strong :class="item.kind">{{ item.title }}</strong>{{ item.text }}</span><ChevronRight :size="18" aria-hidden="true" /></RouterLink>
            </li>
          </ul>
        </section>
        <section v-if="upcoming.length" class="card">
          <h2>Coming up</h2>
          <ul>
            <li v-for="(item, i) in upcoming" :key="i" class="planned">
              <span class="date" :aria-label="dayName(item.date)"><span>{{ shortMonth(monthOf(item.date), 'short') }}</span>{{ Number(item.date.slice(8)) }}</span>
              <span><strong>{{ item.title }}</strong>{{ inDays(item.date) }}</span>
              <b :class="{ income: item.type === 'INCOME' }">{{ item.type === 'INCOME' ? '+' : '' }}{{ rupiah(item.amount) }}</b>
            </li>
          </ul>
        </section>
      </div>
    </div>
  </template>
</template>

<style scoped>
.waiting {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  justify-content: center;
  min-height: 328px;
}
.waiting h2 {
  font-size: 1.75rem;
  line-height: 1.35;
}
.waiting p {
  color: var(--on-panel-2);
}
.waiting .button {
  margin-top: 20px;
}
/* Only if it takes long: a short flash is worse than nothing. */
.loading {
  animation: appear 200ms 400ms both;
}
@keyframes appear {
  from {
    opacity: 0;
  }
}
.hero {
  padding: 24px 32px 12px;
}
.hero h2,
dt {
  font-size: 0.875rem;
  line-height: 20px;
  font-weight: 600;
  color: var(--on-panel-2);
}
.numbers {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 16px 40px;
}
.available {
  font-size: clamp(2rem, 3.1vw, 2.75rem);
  line-height: 1.27;
  font-weight: 700;
  letter-spacing: -0.03em;
}
.from {
  font-size: 0.8125rem;
  color: var(--on-panel-2);
}
.from :deep(.choose) {
  padding: 0;
  border: 0;
  background: none;
  font-weight: 600;
  text-decoration: underline;
  text-underline-offset: 3px;
  color: #fff;
}
.from :deep(.choose:focus-visible) {
  outline-color: #fff;
}
.question {
  margin-bottom: 6px;
  font-size: 0.875rem;
  font-weight: 700;
}
.choice {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 40px;
  font-size: 0.875rem;
  font-weight: 600;
  cursor: pointer;
}
.choice input {
  width: 18px;
  height: 18px;
  margin: 0;
  accent-color: #17705a;
}
.choice span {
  margin-left: auto;
  padding-left: 32px;
  font-weight: 400;
  color: var(--ink-2);
}
.note {
  max-width: 300px;
  margin-top: 6px;
  font-size: 0.8125rem;
  color: var(--ink-3);
}
dl {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 44px;
  margin: 0;
}
dt {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 0.8125rem;
}
dt svg {
  color: var(--mint);
}
.out svg {
  color: var(--gold);
}
dd {
  margin: 4px 0 0;
  font-size: 1.125rem;
  font-weight: 700;
}
.columns {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 408px;
  gap: 24px;
  margin-top: 20px;
}
.columns.single {
  grid-template-columns: minmax(0, 1fr);
}
.side {
  display: grid;
  gap: 20px;
  align-content: start;
}
.section {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 10px;
}
.section span,
.section a {
  font-size: 0.8125rem;
  color: var(--ink-2);
}
.section a {
  text-decoration: none;
  color: var(--accent);
}
.section a:hover {
  text-decoration: underline;
}
.latest {
  margin-top: 20px;
}
.latest .section {
  margin-bottom: 4px;
}
.nothing {
  padding-block: 24px;
  text-align: center;
  color: var(--ink-2);
}
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
.problem,
.planned {
  display: flex;
  align-items: center;
  gap: 14px;
  min-height: 58px;
  font-size: 0.8125rem;
  font-weight: 400;
  text-decoration: none;
  color: var(--ink-3);
}
.side h2 + ul {
  margin-top: 8px;
}
.problem {
  margin-inline: -10px;
  padding-inline: 10px;
  border-radius: 14px;
}
.problem:hover {
  background: var(--field);
}
.problem > span:nth-child(2),
.planned > span:nth-child(2) {
  flex: 1;
  min-width: 0;
}
.side strong {
  display: block;
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--ink);
}
.side strong.over {
  color: var(--bad);
}
.side strong.warning {
  color: var(--warn);
}
.date {
  display: grid;
  flex: none;
  place-content: center;
  width: 44px;
  height: 44px;
  border-radius: 12px;
  background: var(--pill);
  font-size: 1rem;
  line-height: 1.25;
  font-weight: 700;
  text-align: center;
  color: var(--ink);
}
.date span {
  font-size: 0.6875rem;
  font-weight: 600;
  color: var(--ink-3);
}
.planned b {
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--ink);
}
.planned .income {
  color: var(--accent);
}
@media (width < 1180px) {
  .columns {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (width < 560px) {
  .hero {
    padding: 20px 16px 8px;
  }
  .card {
    padding-inline: 16px;
  }
}
</style>
