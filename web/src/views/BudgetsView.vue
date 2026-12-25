<script setup lang="ts">
import { Pencil, Plus, TriangleAlert } from '@lucide/vue'
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import type { Alert } from '@/api/budgets'
import { ApiError } from '@/api/client'
import BaseButton from '@/components/BaseButton.vue'
import BudgetDialog from '@/components/BudgetDialog.vue'
import DarkPanel from '@/components/DarkPanel.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import LookBadge from '@/components/LookBadge.vue'
import MonthPicker from '@/components/MonthPicker.vue'
import PageState from '@/components/PageState.vue'
import { dayName, isMonth, lastDay, monthOf, shortMonth, today } from '@/dates'
import { entry } from '@/entry'
import { categoryLook } from '@/looks'
import { rupiah } from '@/money'
import { useTransactions } from '@/month'
import { level, outlook, spentPerCategory } from '@/overview'
import { useAlerts, useBudgets } from '@/stores/budgets'
import { useLedger } from '@/stores/ledger'
import { useSession } from '@/stores/session'

const ledger = useLedger()
const alerts = useAlerts()
const now = today(useSession().user!.timezone)
const route = useRoute()
const router = useRouter()

const month = computed({
  get: () => (isMonth(route.query.month) && route.query.month <= monthOf(now) ? route.query.month : monthOf(now)),
  set: (value) => void router.replace({ query: value === monthOf(now) ? {} : { month: value } }),
})
const running = computed(() => month.value === monthOf(now))
/** How much of the month is over, in percent. */
const passed = (Number(now.slice(8)) / Number(lastDay(monthOf(now)).slice(8))) * 100

const { transactions, state: listState } = useTransactions(month)
const { budgets, state, retry } = useBudgets(month, transactions, listState)

const look = (categoryId: string) => categoryLook(ledger.category(categoryId))
const rows = computed(() => [...budgets.value].sort((a, b) => b.percent - a.percent).map((b) => ({ ...b, look: look(b.categoryId), level: level(b.percent), ...outlook(b, now) })))
const total = computed(() => ({ limit: rows.value.reduce((sum, b) => sum + b.limit, 0), spent: rows.value.reduce((sum, b) => sum + b.spent, 0) }))
const left = computed(() => total.value.limit - total.value.spent)
const segments = computed(() => rows.value.filter((b) => b.spent > 0).sort((a, b) => b.spent - a.spent).map((b) => ({ id: b.categoryId, color: b.look.color, width: (b.spent / Math.max(total.value.limit, total.value.spent)) * 100 })))

function rest(b: (typeof rows.value)[number]): string {
  if (!running.value) return `${b.percent}% used`
  if (b.daysLeft === 0) return 'Today is the last day'
  const days = `${b.daysLeft} ${b.daysLeft === 1 ? 'day' : 'days'}`
  return b.perDay > 0 ? `${rupiah(b.perDay)} a day for ${days}` : `Nothing left for ${days}`
}

const forecasts = computed(() => (running.value ? rows.value.filter((b) => b.forecast !== null).map((b) => ({ ...b, forecast: b.forecast! })).sort((a, b) => b.forecast - a.forecast) : []))
/** The bars show up to 160%, so there is room for what is above the limit. */
const MOST = 160

const spent = computed(() => spentPerCategory(transactions.value))
const without = computed(() =>
  ledger.categories
    .filter((c) => c.kind === 'EXPENSE' && !c.archived && !budgets.value.some((b) => b.categoryId === c.id))
    .map((c) => ({ ...c, spent: spent.value.get(c.id) ?? 0 }))
    .sort((a, b) => b.spent - a.spent),
)

const editing = ref('')
const problem = ref('')
async function confirm(alert: Alert) {
  problem.value = ''
  try {
    await alerts.confirm(alert)
  } catch (error) {
    if (!(error instanceof ApiError)) throw error
    problem.value = error.message
  }
}
const news = (alert: Alert) => `${alert.categoryName} ${alert.threshold === 100 ? 'reached its limit' : `used ${alert.threshold}% of its limit`} in ${shortMonth(alert.month)}: ${rupiah(alert.spent)} of ${rupiah(alert.limit)}.`
</script>

<template>
  <header class="page-head">
    <h1>Budgets</h1>
    <MonthPicker v-model="month" :last="monthOf(now)" />
    <BaseButton v-if="ledger.open.length" title="Or press N" @click="entry = 'new'"><Plus :size="18" aria-hidden="true" />Add transaction</BaseButton>
  </header>

  <section v-if="alerts.unread.length" class="card alerts" aria-label="New alerts">
    <ul>
      <li v-for="alert in alerts.unread" :key="alert.id">
        <TriangleAlert :size="20" :class="alert.threshold === 100 ? 'over' : 'warning'" aria-hidden="true" /><span>{{ news(alert) }}</span>
        <BaseButton kind="secondary" :aria-label="`Got it: ${alert.categoryName}, ${alert.threshold}%`" @click="confirm(alert)">Got it</BaseButton>
      </li>
    </ul>
    <ErrorMessage :message="problem" />
  </section>

  <section v-if="state !== 'ready'" class="card"><PageState :state @retry="retry" /></section>
  <template v-else>
    <DarkPanel v-if="rows.length" class="hero">
      <div class="numbers">
        <div><h2>{{ left < 0 ? 'Over all budgets' : 'Left in all budgets' }}</h2><p class="left">{{ rupiah(Math.abs(left)) }}</p></div>
        <p class="total">{{ rupiah(total.spent) }} of {{ rupiah(total.limit) }} spent</p>
      </div>
      <div class="all" aria-hidden="true">
        <i v-for="s in segments" :key="s.id" :style="{ '--c': s.color, width: `${s.width}%` }" />
        <span v-if="running" class="today" :style="{ left: `${passed}%` }">Today</span>
      </div>
    </DarkPanel>

    <div class="columns">
      <section v-if="rows.length" class="card list" aria-label="Your limits">
        <ul>
          <li v-for="(b, i) in rows" :key="b.categoryId">
            <div class="top">
              <LookBadge :look="b.look" :size="46" />
              <div><h2>{{ b.categoryName }}</h2><p>{{ rupiah(b.spent) }} of {{ rupiah(b.limit) }}</p></div>
              <div class="right"><strong :class="b.level">{{ rupiah(Math.abs(b.left)) }} {{ b.left < 0 ? 'over' : 'left' }}</strong><p>{{ rest(b) }}</p></div>
              <button type="button" class="change" :aria-label="`Change the limit for ${b.categoryName}`" @click="editing = b.categoryId"><Pencil :size="18" aria-hidden="true" /></button>
            </div>
            <div class="bar" aria-hidden="true">
              <i :class="b.level" :style="{ '--c': b.look.color, width: `${Math.min(100, b.percent)}%` }" />
              <span v-if="running" class="today" :style="{ left: `${passed}%` }"><template v-if="i === 0">Today</template></span>
            </div>
          </li>
        </ul>
      </section>
      <section v-else class="card empty">
        <h2>Set your first limit</h2>
        <p>Choose a category that surprises you every month. You see how much is left each day, and get an alert at 80%.</p>
      </section>

      <div class="side">
        <section v-if="forecasts.length" class="card">
          <h2>If you continue like this</h2>
          <p class="hint">What each budget would be on {{ dayName(lastDay(month)) }}.</p>
          <ul>
            <li v-for="b in forecasts" :key="b.categoryId" class="forecast">
              <span>{{ b.categoryName }}</span><strong :class="{ over: b.forecast > 100 }">{{ b.forecast }}%</strong>
              <div aria-hidden="true"><i class="track" /><i :class="{ over: b.forecast > 100 }" :style="{ '--c': b.look.color, width: `${(Math.min(b.forecast, MOST) / MOST) * 100}%` }" /><i class="mark" /></div>
            </li>
          </ul>
        </section>
        <section v-if="without.length" class="card">
          <h2>Without a limit</h2>
          <ul>
            <li v-for="c in without" :key="c.id" class="without">
              <LookBadge :look="categoryLook(c)" :size="42" /><span><strong>{{ c.name }}</strong>{{ rupiah(c.spent) }} spent</span>
              <BaseButton kind="secondary" :aria-label="`Set a limit for ${c.name}`" @click="editing = c.id">Set limit</BaseButton>
            </li>
          </ul>
        </section>
      </div>
    </div>
  </template>

  <BudgetDialog v-if="editing" :category-id="editing" :budget="budgets.find((b) => b.categoryId === editing)" :spent="spent.get(editing) ?? 0" :month="shortMonth(month)" @close="editing = ''" />
</template>

<style scoped>
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
.over {
  color: var(--bad);
}
.warning {
  color: var(--warn);
}
.alerts {
  margin-bottom: 20px;
  padding-block: 10px;
}
.alerts li {
  display: flex;
  align-items: center;
  gap: 14px;
  min-height: 56px;
  font-weight: 600;
}
.alerts li + li {
  border-top: 1px solid var(--rule);
}
.alerts svg {
  flex: none;
}
.alerts span {
  flex: 1;
}
.alerts .button,
.without .button {
  flex: none;
  min-height: 38px;
  padding: 6px 16px;
}
.hero {
  margin-bottom: 20px;
  padding: 24px 32px 36px;
}
.hero h2 {
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--on-panel-2);
}
.numbers {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 4px 24px;
}
.left {
  font-size: clamp(1.875rem, 2.8vw, 2.5rem);
  line-height: 1.3;
  font-weight: 700;
  letter-spacing: -0.03em;
}
.total {
  font-weight: 600;
}
.all {
  position: relative;
  display: flex;
  height: 16px;
  margin-top: 18px;
  border-radius: 8px;
  background: rgb(255 255 255 / 14%);
}
.all i {
  border-right: 2px solid #0c352c;
  background: color-mix(in srgb, var(--c), white 38%);
}
.all i:first-child {
  border-radius: 8px 0 0 8px;
}
.today {
  position: absolute;
  top: -8px;
  height: 32px;
  border-left: 2px solid currentcolor;
  font-size: 0.75rem;
  line-height: 18px;
  font-weight: 600;
  color: #fff;
  text-indent: -18px;
  padding-top: 32px;
  white-space: nowrap;
  translate: -1px;
  background: none;
}
.columns {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 376px;
  gap: 24px;
  align-items: start;
}
.side {
  display: grid;
  gap: 20px;
}
.list {
  padding: 0 28px;
}
.list li {
  padding: 20px 0 30px;
}
.list li + li {
  border-top: 1px solid var(--rule);
}
.top {
  display: flex;
  align-items: center;
  gap: 16px;
}
.top > div {
  min-width: 0;
}
.top p,
.hint {
  font-size: 0.8125rem;
  color: var(--ink-3);
}
.right {
  margin-left: auto;
  text-align: right;
}
.right strong {
  font-size: 1.125rem;
  line-height: 1.45;
}
.change {
  display: grid;
  place-items: center;
  flex: none;
  width: 38px;
  height: 38px;
  border: 0;
  border-radius: 12px;
  background: var(--field);
  color: var(--ink-2);
}
.change:hover {
  background: var(--selected);
  color: var(--ink);
}
.bar {
  position: relative;
  height: 16px;
  margin-top: 20px;
  border-radius: 8px;
  background: var(--track);
}
.bar i,
.forecast i {
  display: block;
  height: 100%;
  border-radius: 8px;
  background: light-dark(var(--c), color-mix(in srgb, var(--c), white 30%));
}
.bar .over,
.forecast i.over {
  background: var(--bad-line);
}
.bar .today {
  color: var(--ink);
}
.forecast {
  display: grid;
  grid-template-columns: 1fr auto;
  gap: 8px;
  margin-top: 16px;
  font-weight: 600;
}
.forecast div {
  position: relative;
  grid-column: 1 / -1;
  height: 8px;
}
.forecast .track {
  position: absolute;
  width: 62.5%; /* 100% of 160% */
  background: var(--track);
}
.forecast i {
  position: relative;
}
.forecast .mark {
  position: absolute;
  top: -5px;
  left: 62.5%;
  width: 2px;
  height: 18px;
  border-radius: 0;
  background: var(--ink);
}
.without {
  display: flex;
  align-items: center;
  gap: 14px;
  min-height: 62px;
  font-size: 0.8125rem;
  color: var(--ink-3);
}
.without span:nth-child(2) {
  flex: 1;
  min-width: 0;
}
.without strong {
  display: block;
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--ink);
}
.side h2 + ul {
  margin-top: 8px;
}
.empty {
  display: grid;
  gap: 6px;
  justify-items: center;
  padding: 64px 24px;
  text-align: center;
}
.empty p {
  max-width: 27rem;
  color: var(--ink-2);
}
@media (width < 1180px) {
  .columns {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (width < 560px) {
  .list {
    padding-inline: 16px;
  }
  .top {
    flex-wrap: wrap;
    gap: 10px;
  }
  .right {
    order: 1;
    width: 100%;
    margin: 0;
    text-align: left;
  }
  .change {
    margin-left: auto;
  }
  .hero {
    padding-inline: 16px;
  }
}
</style>
