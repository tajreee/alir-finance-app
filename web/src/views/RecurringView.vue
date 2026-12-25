<script setup lang="ts">
import { Plus } from '@lucide/vue'
import { computed, onWatcherCleanup, ref, watch } from 'vue'

import { listRules, type RecurringRule } from '@/api/ledger'
import BaseButton from '@/components/BaseButton.vue'
import DarkPanel from '@/components/DarkPanel.vue'
import LookBadge from '@/components/LookBadge.vue'
import PageState from '@/components/PageState.vue'
import RuleDialog from '@/components/RuleDialog.vue'
import { addDays, addMonths, dayName, lastDay, monthName, monthOf, shortDate, today, weeks } from '@/dates'
import { useDescribe } from '@/describe'
import { rupiah } from '@/money'
import { plan } from '@/overview'
import { averageMonth, rhythm } from '@/rules'
import { useLedger } from '@/stores/ledger'
import { useSession } from '@/stores/session'

const AT_MOST = 8

const ledger = useLedger()
const now = today(useSession().user!.timezone)
const { look, title, accounts } = useDescribe()

const rules = ref<RecurringRule[]>([])
const state = ref<'loading' | 'ready' | 'failed'>('loading')
const again = ref(0)
watch(
  [() => ledger.changes, again],
  async () => {
    let outdated = false
    onWatcherCleanup(() => (outdated = true))
    if (state.value === 'failed') state.value = 'loading'
    try {
      const found = await listRules()
      if (outdated) return
      rules.value = found
      state.value = 'ready'
    } catch {
      if (!outdated) state.value = 'failed'
    }
  },
  { immediate: true },
)

const average = computed(() => averageMonth(rules.value))
const parts = computed(() => {
  const { income, fixed, transfers, free } = average.value
  const share = (amount: number) => (Math.max(0, amount) / Math.max(income, fixed + transfers)) * 100
  return [
    { name: 'Fixed costs', amount: fixed, color: 'var(--gold)', width: share(fixed) },
    { name: 'Transfers', amount: transfers, color: '#b79be0', width: share(transfers) },
    { name: free < 0 ? 'Missing' : 'Free to spend', amount: Math.abs(free), color: 'var(--mint)', width: share(free) },
  ]
})

const stopped = computed(() => rules.value.filter((rule) => rule.paused && rule.pausedReason))
/** The next one first. Paused and ended ones are at the end. */
const listed = computed(() => rules.value.filter((rule) => !stopped.value.includes(rule)).sort((a, b) => (a.nextDate ?? '9999').localeCompare(b.nextDate ?? '9999')))
function status(rule: RecurringRule): string {
  if (rule.paused) return 'Paused'
  if (!rule.nextDate) return 'Ended'
  if (rule.nextDate <= now) return 'Today'
  return rule.nextDate === addDays(now, 1) ? 'Tomorrow' : `Next: ${shortDate(rule.nextDate)}`
}
function reason(rule: RecurringRule): string {
  const archived = [ledger.account(rule.accountId), ledger.account(rule.toAccountId), ledger.category(rule.categoryId)].filter((item) => item?.archived).map((item) => item!.name)
  return archived.length ? `${archived.join(' and ')} was archived.` : 'It could not be recorded.'
}

const month = addMonths(monthOf(now), 1)
const planned = computed(() => plan(rules.value, addDays(now, 1), lastDay(month)).filter((p) => monthOf(p.date) === month).map((p) => ({ ...p, look: look({ ...p, description: '' }), title: p.title || title({ ...p, description: '' }) })))
const perDay = computed(() => new Map([...planned.value].reverse().map((p) => [p.date, p])))
const names = (date: string) => planned.value.filter((p) => p.date === date).map((p) => p.title).join(', ')

const editing = ref<RecurringRule | 'new'>()
</script>

<template>
  <header class="page-head">
    <h1>Recurring</h1>
    <BaseButton v-if="ledger.open.length" @click="editing = 'new'"><Plus :size="18" aria-hidden="true" />Add rule</BaseButton>
  </header>

  <section v-if="state !== 'ready'" class="card"><PageState :state @retry="again++" /></section>
  <section v-else-if="!rules.length" class="card empty">
    <h2>Let the app record what repeats</h2>
    <p>Rent, salary, subscriptions: add them once, and they are recorded on the right day.</p>
    <BaseButton v-if="ledger.open.length" @click="editing = 'new'">Add your first rule</BaseButton>
    <BaseButton v-else :to="{ name: 'accounts', query: { add: 'yes' } }">Add an account first</BaseButton>
  </section>
  <template v-else>
    <DarkPanel class="hero">
      <div class="numbers">
        <div>
          <h2>{{ average.income ? 'Your income, every month' : 'Your fixed costs, every month' }}</h2>
          <p class="income">{{ rupiah(average.income || average.fixed) }}</p>
          <p class="how">{{ average.income ? 'How it is divided before you buy anything else' : 'Add your income to see what is left' }}</p>
        </div>
        <dl v-if="average.income"><div v-for="part in parts" :key="part.name"><dt><i :style="{ background: part.color }" />{{ part.name }}</dt><dd>{{ rupiah(part.amount) }}</dd></div></dl>
      </div>
      <div v-if="average.income" class="bar" aria-hidden="true"><i v-for="part in parts.filter((p) => p.width > 0)" :key="part.name" :style="{ background: part.color, width: `${part.width}%` }" /></div>
    </DarkPanel>

    <div class="columns">
      <div class="left">
        <section v-for="rule in stopped" :key="rule.id" class="card stopped">
          <LookBadge :look="look(rule)" :size="44" />
          <div><h2>{{ title(rule) }} is paused</h2><p>{{ reason(rule) }}</p></div>
          <BaseButton kind="secondary" :aria-label="`Repair ${title(rule)}`" @click="editing = rule">Repair</BaseButton>
        </section>
        <section v-if="listed.length" class="card">
          <h2>Your rules</h2>
          <ul>
            <li v-for="rule in listed" :key="rule.id">
              <button type="button" class="rule" :class="{ off: rule.paused || !rule.nextDate }" @click="editing = rule">
                <LookBadge :look="look(rule)" :size="44" />
                <span class="what"><strong>{{ title(rule) }}</strong>{{ rhythm(rule) }} · {{ accounts(rule) }}</span>
                <span class="right"><strong :class="rule.type.toLowerCase()">{{ rule.type === 'INCOME' ? '+' : '' }}{{ rupiah(rule.amount) }}</strong>{{ status(rule) }}</span>
              </button>
            </li>
          </ul>
        </section>
      </div>

      <section class="card">
        <h2>{{ monthName(month) }}</h2>
        <div class="days" aria-hidden="true">
          <b v-for="(name, i) in 'MTWTFSS'" :key="i">{{ name }}</b>
          <template v-for="(date, i) in weeks(month).flat()" :key="i"><span v-if="date" :class="{ planned: perDay.has(date) }" :style="{ '--c': perDay.get(date)?.look.color }" :title="names(date)">{{ Number(date.slice(8)) }}</span><span v-else class="none" /></template>
        </div>
        <ul v-if="planned.length" class="planned-list">
          <li v-for="(p, i) in planned.slice(0, AT_MOST)" :key="i"><LookBadge :look="p.look" :size="38" /><span class="what"><strong>{{ p.title }}</strong>{{ dayName(p.date) }}</span><strong :class="p.type.toLowerCase()">{{ p.type === 'INCOME' ? '+' : '' }}{{ rupiah(p.amount) }}</strong></li>
        </ul>
        <p v-if="planned.length > AT_MOST" class="more">And {{ planned.length - AT_MOST }} more</p>
        <p v-if="!planned.length" class="more">Nothing is planned for this month.</p>
      </section>
    </div>
  </template>

  <RuleDialog v-if="editing" :rule="editing === 'new' ? undefined : editing" @close="editing = undefined" />
</template>

<style scoped>
ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
.empty {
  display: grid;
  gap: 6px;
  justify-items: center;
  padding: 64px 24px;
  text-align: center;
}
.empty p {
  color: var(--ink-2);
}
.empty .button {
  margin-top: 14px;
}
.hero {
  padding: 24px 32px 30px;
}
.hero h2,
dt {
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--on-panel-2);
}
.numbers {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 16px 40px;
}
.hero .income {
  font-size: clamp(1.875rem, 3vw, 2.625rem);
  line-height: 1.3;
  font-weight: 700;
  letter-spacing: -0.03em;
}
.how {
  font-size: 0.8125rem;
  color: var(--on-panel-2);
}
dl {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 48px;
  margin: 0;
}
dt {
  display: flex;
  align-items: center;
  gap: 9px;
  font-size: 0.8125rem;
}
dt i {
  width: 11px;
  height: 11px;
  border-radius: 3px;
}
dd {
  margin: 4px 0 0;
  font-size: 1.125rem;
  font-weight: 700;
}
.bar {
  display: flex;
  gap: 2px;
  height: 14px;
  margin-top: 20px;
  overflow: hidden;
  border-radius: 7px;
}
.columns {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 376px;
  gap: 24px;
  align-items: start;
  margin-top: 20px;
}
.left {
  display: grid;
  gap: 20px;
}
.stopped {
  display: flex;
  align-items: center;
  gap: 16px;
  background: light-dark(#fbf3e0, #352b17);
}
.stopped div {
  flex: 1;
}
.stopped p {
  font-size: 0.8125rem;
  color: var(--ink-2);
}
.left li + li {
  border-top: 1px solid var(--rule);
}
.rule {
  display: flex;
  align-items: center;
  gap: 16px;
  width: calc(100% + 24px);
  min-height: 78px;
  margin-inline: -12px;
  padding: 8px 12px;
  border: 0;
  border-radius: 14px;
  background: none;
  text-align: left;
}
.rule:hover {
  background: var(--field);
}
.off .badge {
  filter: grayscale(1);
  opacity: 0.6;
}
.what {
  flex: 1;
  min-width: 0;
  font-size: 0.8125rem;
  color: var(--ink-3);
}
.what strong {
  display: block;
  overflow: hidden;
  font-size: 0.9375rem;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--ink);
}
.right {
  flex: none;
  font-size: 0.8125rem;
  text-align: right;
  color: var(--ink-2);
}
.right strong {
  display: block;
  font-size: 1rem;
  color: var(--ink);
}
strong.income {
  color: var(--accent);
}
.days {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 8px 4px;
  justify-items: center;
  margin-top: 12px;
}
.days b {
  font-size: 0.75rem;
  font-weight: 600;
  color: var(--ink-3);
}
.days span {
  display: grid;
  place-items: center;
  width: 42px;
  max-width: 100%;
  height: 42px;
  border-radius: 13px;
  background: var(--pill);
  font-weight: 600;
  color: var(--ink-2);
}
.days .none {
  background: none;
}
.days .planned {
  background: linear-gradient(color-mix(in srgb, var(--c), white 14%), var(--c));
  font-weight: 700;
  color: #fff;
}
.planned-list {
  margin-top: 16px;
  padding-top: 10px;
  border-top: 1px solid var(--rule);
}
.planned-list li {
  display: flex;
  align-items: center;
  gap: 14px;
  min-height: 56px;
}
.planned-list strong {
  font-size: 0.875rem;
  font-weight: 600;
}
.more {
  margin-top: 14px;
  font-size: 0.8125rem;
  color: var(--ink-3);
}
@media (width < 1180px) {
  .columns {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (width < 560px) {
  .card {
    padding-inline: 16px;
  }
  .hero {
    padding-inline: 16px;
  }
  .rule {
    flex-wrap: wrap;
    gap: 6px 12px;
  }
  .rule .right {
    width: 100%;
    padding-left: 56px;
    text-align: left;
  }
}
</style>
