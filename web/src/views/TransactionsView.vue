<script setup lang="ts">
import { ChevronDown, Plus, X } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import type { Transaction } from '@/api/ledger'
import BaseButton from '@/components/BaseButton.vue'
import LookBadge from '@/components/LookBadge.vue'
import MonthPicker from '@/components/MonthPicker.vue'
import PageState from '@/components/PageState.vue'
import SpendingCalendar from '@/components/SpendingCalendar.vue'
import TransactionDialog from '@/components/TransactionDialog.vue'
import { dayName, dayTitle, isMonth, monthName, monthOf, shortMonth, today } from '@/dates'
import { categoryLook, TRANSFER } from '@/looks'
import { change, rupiah } from '@/money'
import { useTransactions } from '@/month'
import { useLedger } from '@/stores/ledger'
import { useSession } from '@/stores/session'

const AT_ONCE = 50

const ledger = useLedger()
const now = today(useSession().user!.timezone)
const route = useRoute()
const router = useRouter()

// The month and the filters are in the address, so the back button, a reload and a bookmark work.
const fromAddress = (name: string) => computed({
  get: () => (typeof route.query[name] === 'string' ? route.query[name] : ''),
  set: (value) => void router.replace({ query: { ...route.query, day: undefined, [name]: value || undefined } }),
})
const accountId = fromAddress('account')
const categoryId = fromAddress('category')
const monthText = fromAddress('month')
const month = computed({ get: () => (isMonth(monthText.value) ? monthText.value : monthOf(now)), set: (value) => (monthText.value = value) })
const dayText = fromAddress('day')
const day = computed({ get: () => (monthOf(dayText.value) === month.value ? dayText.value : undefined), set: (value) => (dayText.value = value ?? '') })

const { transactions, state, retry } = useTransactions(month)
const filtered = computed(() => transactions.value.filter((t) => (!accountId.value || t.accountId === accountId.value || t.toAccountId === accountId.value) && (!categoryId.value || t.categoryId === categoryId.value)))
const listed = computed(() => (day.value ? filtered.value.filter((t) => t.date === day.value) : filtered.value))

const limit = ref(AT_ONCE)
watch([month, accountId, categoryId, day], () => (limit.value = AT_ONCE))
const days = computed(() => {
  const groups = new Map<string, Transaction[]>()
  for (const t of listed.value.slice(0, limit.value)) groups.set(t.date, [...(groups.get(t.date) ?? []), t])
  return [...groups].map(([date, items]) => ({ date, items, spent: listed.value.reduce((sum, t) => sum + (t.date === date && t.type === 'EXPENSE' ? t.amount : 0), 0) }))
})
const largest = computed(() => filtered.value.filter((t) => t.type === 'EXPENSE').sort((a, b) => b.amount - a.amount).slice(0, 6))

const look = (t: Transaction) => (t.type === 'TRANSFER' ? TRANSFER : categoryLook(ledger.category(t.categoryId)))
const kind = (t: Transaction) => (t.type === 'TRANSFER' ? 'Transfer' : (ledger.category(t.categoryId)?.name ?? ''))
const title = (t: Transaction) => t.description || kind(t)
const accountsOf = (t: Transaction) => [t.accountId, t.toAccountId].filter(Boolean).map((id) => ledger.account(id)?.name).join(' to ')
const amount = (t: Transaction) => (t.type === 'TRANSFER' ? rupiah(t.amount) : change(t.type === 'INCOME' ? t.amount : -t.amount))

const editing = ref<Transaction | 'new'>()
</script>

<template>
  <header class="page-head">
    <h1>Transactions</h1>
    <MonthPicker v-model="month" />
    <BaseButton v-if="ledger.open.length" @click="editing = 'new'"><Plus :size="18" aria-hidden="true" />Add transaction</BaseButton>
  </header>

  <section v-if="ledger.state === 'ready' && !ledger.accounts.length" class="card empty">
    <h2>Add an account first</h2>
    <p>Every transaction belongs to an account: a bank, an e-wallet, or the cash in your pocket.</p>
    <BaseButton :to="{ name: 'accounts', query: { add: 'yes' } }">Add an account</BaseButton>
  </section>
  <div v-else class="columns">
    <section class="card list" aria-label="List">
      <div class="filters">
        <span class="filter"><select v-model="accountId" aria-label="Account"><option value="">All accounts</option><option v-for="a in ledger.accounts" :key="a.id" :value="a.id">{{ a.name }}</option></select><ChevronDown :size="16" aria-hidden="true" /></span>
        <span class="filter">
          <select v-model="categoryId" aria-label="Category">
            <option value="">All categories</option>
            <optgroup label="Expenses"><option v-for="c in ledger.categories.filter((c) => c.kind === 'EXPENSE')" :key="c.id" :value="c.id">{{ c.name }}</option></optgroup>
            <optgroup label="Income"><option v-for="c in ledger.categories.filter((c) => c.kind === 'INCOME')" :key="c.id" :value="c.id">{{ c.name }}</option></optgroup>
          </select><ChevronDown :size="16" aria-hidden="true" />
        </span>
        <button v-if="day" type="button" class="filter day" :aria-label="`Show all days, not only ${dayName(day)}`" @click="day = undefined">{{ dayName(day) }}<X :size="16" aria-hidden="true" /></button>
        <span v-if="state === 'ready'" class="count" role="status">{{ listed.length }} {{ listed.length === 1 ? 'transaction' : 'transactions' }}</span>
      </div>

      <PageState v-if="state !== 'ready'" :state @retry="retry" />
      <div v-else-if="!listed.length" class="nothing">
        <h2>{{ transactions.length ? 'Nothing found' : `Nothing recorded in ${monthName(month)}` }}</h2>
        <p>{{ transactions.length ? 'No transaction matches your choice.' : 'Record something right after you pay. It takes a moment.' }}</p>
        <BaseButton v-if="transactions.length" kind="secondary" @click="router.replace({ query: { month: route.query.month } })">Show all</BaseButton>
      </div>
      <template v-else>
        <section v-for="group in days" :key="group.date" class="group">
          <h2><span>{{ dayTitle(group.date, now) }}</span><span v-if="group.spent" class="spent">{{ rupiah(-group.spent) }}</span></h2>
          <ul>
            <li v-for="t in group.items" :key="t.id">
              <button type="button" class="row" @click="editing = t">
                <LookBadge :look="look(t)" />
                <span class="what"><strong>{{ title(t) }}</strong><span>{{ t.description ? `${kind(t)} · ` : '' }}{{ accountsOf(t) }}</span></span>
                <span class="amount" :class="t.type.toLowerCase()">{{ amount(t) }}</span>
              </button>
            </li>
          </ul>
        </section>
        <button v-if="listed.length > limit" type="button" class="more" @click="limit += AT_ONCE">Show {{ Math.min(AT_ONCE, listed.length - limit) }} more</button>
      </template>
    </section>

    <div class="side">
      <SpendingCalendar v-model="day" :month :today="now" :transactions="filtered" />
      <section v-if="largest.length" class="card">
        <h2>Largest in {{ shortMonth(month) }}</h2>
        <ol class="largest">
          <li v-for="t in largest" :key="t.id">
            <LookBadge :look="look(t)" :size="38" />
            <span class="what">{{ title(t) }}</span><span>{{ rupiah(t.amount) }}</span>
            <span class="bar"><i :style="{ '--c': look(t).color, width: `${(t.amount / largest[0]!.amount) * 100}%` }" /></span>
          </li>
        </ol>
      </section>
    </div>
  </div>

  <TransactionDialog v-if="editing" :transaction="editing === 'new' ? undefined : editing" @close="editing = undefined" />
</template>

<style scoped>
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
.filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}
.filter {
  position: relative;
  height: 36px;
  border: 0;
  border-radius: 18px;
  background: var(--pill);
  font-size: 0.8125rem;
  font-weight: 600;
}
.filter svg {
  position: absolute;
  top: 10px;
  right: 14px;
  color: var(--ink-2);
  pointer-events: none;
}
.filter select {
  max-width: 220px;
  height: 100%;
  padding: 0 38px 0 16px;
  border: 0;
  border-radius: inherit;
  background: none;
  text-overflow: ellipsis;
  appearance: none;
  field-sizing: content;
  cursor: pointer;
}
.filter option,
.filter optgroup {
  background: var(--raised);
  color: var(--ink);
}
.day {
  padding: 0 38px 0 16px;
  background: var(--selected);
}
.count {
  margin-left: auto;
  font-size: 0.8125rem;
  color: var(--ink-3);
}
.group {
  padding: 14px 0 6px;
}
.group + .group {
  border-top: 1px solid var(--rule);
}
.group h2 {
  display: flex;
  justify-content: space-between;
  font-size: 0.8125rem;
  color: var(--ink-2);
}
.spent {
  font-weight: 600;
  color: var(--ink-3);
}
ul,
ol {
  margin: 0;
  padding: 0;
  list-style: none;
}
.row {
  display: flex;
  align-items: center;
  gap: 14px;
  width: calc(100% + 24px);
  min-height: 54px;
  margin-inline: -12px;
  padding: 6px 12px;
  border: 0;
  border-radius: 14px;
  background: none;
  text-align: left;
}
.row:hover {
  background: var(--field);
}
.what {
  display: grid;
  flex: 1;
  min-width: 0;
}
.what > *,
.largest .what {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.what strong {
  font-weight: 600;
}
.what span {
  font-size: 0.8125rem;
  color: var(--ink-3);
}
.amount {
  font-size: 0.9375rem;
  font-weight: 600;
  white-space: nowrap;
}
.amount.income {
  font-weight: 700;
  color: var(--accent);
}
.amount.transfer {
  color: var(--ink-2);
}
.more {
  display: block;
  height: 36px;
  margin: 10px auto 0;
  padding-inline: 28px;
  border: 0;
  border-radius: 18px;
  background: var(--pill);
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--accent);
}
.more:hover {
  background: var(--selected);
}
.largest li {
  display: grid;
  grid-template-columns: 38px minmax(0, 1fr) auto;
  gap: 4px 14px;
  align-items: center;
  margin-top: 18px;
  font-weight: 600;
}
.largest .badge {
  grid-row: span 2;
}
.bar {
  grid-column: 2 / -1;
  height: 6px;
  border-radius: 3px;
  background: var(--track);
}
.bar i {
  display: block;
  height: 100%;
  border-radius: 3px;
  background: light-dark(var(--c), color-mix(in srgb, var(--c), white 30%));
}
.empty,
.nothing {
  display: grid;
  gap: 6px;
  justify-items: center;
  padding: 64px 24px;
  text-align: center;
  color: var(--ink-2);
}
.empty h2,
.nothing h2 {
  color: var(--ink);
}
.empty .button,
.nothing .button {
  margin-top: 14px;
}
@media (width < 1180px) {
  .columns {
    grid-template-columns: minmax(0, 1fr);
  }
  .side {
    grid-template-columns: repeat(auto-fit, minmax(min(320px, 100%), 1fr));
    align-items: start;
  }
}
@media (width < 560px) {
  .card {
    padding-inline: 16px;
  }
}
</style>
