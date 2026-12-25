<script setup lang="ts">
import { computed, onWatcherCleanup, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { categoryReport, type CategoryReport, incomeStatement, type IncomeStatement, netWorth, type NetWorth } from '@/api/ledger'
import DarkPanel from '@/components/DarkPanel.vue'
import IncomeChart from '@/components/IncomeChart.vue'
import LookBadge from '@/components/LookBadge.vue'
import NetWorthChart from '@/components/NetWorthChart.vue'
import PageState from '@/components/PageState.vue'
import { addMonths, monthOf, shortMonth, today } from '@/dates'
import { categoryLook } from '@/looks'
import { rupiah } from '@/money'
import { useLedger } from '@/stores/ledger'
import { useSession } from '@/stores/session'

const ledger = useLedger()
const month = monthOf(today(useSession().user!.timezone))
const year = month.slice(0, 4)
const lastYear = String(Number(year) - 1)
const RANGES = [
  { id: '3', label: '3 months', from: addMonths(month, -2), to: month, words: 'in these 3 months' },
  { id: '6', label: '6 months', from: addMonths(month, -5), to: month, words: 'in these 6 months' },
  { id: year, label: year, from: `${year}-01`, to: month, words: 'this year' },
  { id: lastYear, label: lastYear, from: `${lastYear}-01`, to: `${lastYear}-12`, words: `in ${lastYear}` },
]
const route = useRoute()
const router = useRouter()
const range = computed(() => RANGES.find((r) => r.id === route.query.range) ?? RANGES[2]!)
const choose = (id: string) => router.replace({ query: id === year ? {} : { range: id } })

const report = ref<{ income: IncomeStatement; categories: CategoryReport; worth: NetWorth[] }>()
const state = ref<'loading' | 'ready' | 'failed'>('loading')
const again = ref(0)
watch(
  [range, () => ledger.changes, again],
  async ([{ from, to }, changes], [before, changesBefore]) => {
    let outdated = false
    onWatcherCleanup(() => (outdated = true))
    if (before?.from !== from || state.value === 'failed') state.value = 'loading'
    // report-service hears about a change through Solace a moment later.
    if (changesBefore !== undefined && changes !== changesBefore) await new Promise((resolve) => setTimeout(resolve, 1200))
    if (outdated) return
    try {
      const [income, categories, worth] = await Promise.all([incomeStatement(from, to), categoryReport(from, to), netWorth(from, to)])
      if (outdated) return
      report.value = { income, categories, worth }
      state.value = 'ready'
    } catch {
      if (!outdated) state.value = 'failed'
    }
  },
  { immediate: true },
)

const kept = computed(() => {
  const { income, net } = report.value!.income
  if (net < 0) return { title: 'You spent more than came in', text: `The difference ${range.value.words}` }
  return { title: 'You kept', text: income > 0 ? `${Math.round((net / income) * 100)}% of everything that came in ${range.value.words}` : `Nothing came in ${range.value.words}` }
})
const largest = computed(() => report.value!.categories.categories[0]?.amount ?? 1)
const last = computed(() => report.value!.worth.at(-1)!.netWorth)
const growth = computed(() => {
  const first = report.value!.worth[0]!
  const difference = last.value - first.netWorth
  const since = `at the end of ${shortMonth(first.month)}`
  return difference === 0 ? `The same as ${since}` : `${rupiah(Math.abs(difference))} ${difference > 0 ? 'more' : 'less'} than ${since}`
})
</script>

<template>
  <header class="page-head">
    <h1>Reports</h1>
    <fieldset class="ranges">
      <legend class="visually-hidden">Time</legend>
      <label v-for="r in RANGES" :key="r.id"><input type="radio" name="range" class="visually-hidden" :value="r.id" :checked="r.id === range.id" @change="choose(r.id)" />{{ r.label }}</label>
    </fieldset>
  </header>

  <section v-if="state !== 'ready' || !report" class="card"><PageState :state="state === 'failed' ? 'failed' : 'loading'" @retry="again++" /></section>
  <template v-else>
    <DarkPanel class="hero">
      <div class="numbers">
        <div><h2>{{ kept.title }}</h2><p class="kept">{{ rupiah(Math.abs(report.income.net)) }}</p><p class="text">{{ kept.text }}</p></div>
        <dl><div><dt><i class="in" />Came in</dt><dd>{{ rupiah(report.income.income) }}</dd></div><div><dt><i class="out" />Went out</dt><dd>{{ rupiah(report.income.expenses) }}</dd></div></dl>
      </div>
      <IncomeChart :months="report.income.months" />
    </DarkPanel>
    <div class="columns">
      <section class="card">
        <header><h2>Where it went</h2><span>{{ range.label }}</span></header>
        <ol v-if="report.categories.categories.length">
          <li v-for="c in report.categories.categories" :key="c.categoryId">
            <LookBadge :look="categoryLook(ledger.category(c.categoryId))" />
            <span>{{ ledger.category(c.categoryId)?.name ?? c.name }} <small>{{ Math.round(c.percent) }}%</small></span><span>{{ rupiah(c.amount) }}</span>
            <span class="bar" aria-hidden="true"><i :style="{ '--c': categoryLook(ledger.category(c.categoryId)).color, width: `${(c.amount / largest) * 100}%` }" /></span>
          </li>
        </ol>
        <p v-else class="nothing">Nothing was spent {{ range.words }}.</p>
      </section>
      <section class="card">
        <h2>Net worth</h2>
        <p class="worth">{{ rupiah(last) }}</p>
        <p class="growth">{{ growth }}</p>
        <NetWorthChart :months="report.worth" />
      </section>
    </div>
  </template>
</template>

<style scoped>
.ranges {
  display: flex;
  margin: 0 0 0 auto;
  padding: 4px;
  border: 0;
  border-radius: 14px;
  background: var(--raised);
  box-shadow: var(--shadow-small);
}
.ranges label {
  padding: 6px 16px;
  border-radius: 11px;
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--ink-2);
  cursor: pointer;
}
.ranges label:hover {
  color: var(--ink);
}
.ranges label:has(:checked) {
  background: #17705a;
  color: #fff;
}
.ranges label:has(:focus-visible) {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}
.hero {
  padding: 24px 32px 14px;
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
.kept {
  font-size: clamp(1.875rem, 3vw, 2.625rem);
  line-height: 1.3;
  font-weight: 700;
  letter-spacing: -0.03em;
}
.text {
  font-size: 0.8125rem;
  color: var(--on-panel-2);
}
dl {
  display: flex;
  flex-wrap: wrap;
  gap: 12px 56px;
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
  background: var(--mint);
}
dt .out {
  background: var(--gold);
}
dd {
  margin: 4px 0 0;
  font-size: 1.1875rem;
  font-weight: 700;
}
.columns {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(420px, 100%), 1fr));
  gap: 24px;
  align-items: start;
  margin-top: 20px;
}
.card header {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
}
.card header span {
  font-size: 0.8125rem;
  color: var(--ink-3);
}
ol {
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: grid;
  grid-template-columns: 36px minmax(0, 1fr) auto;
  gap: 4px 14px;
  align-items: center;
  margin-top: 13px;
  font-weight: 600;
}
.badge {
  grid-row: span 2;
}
small {
  margin-left: 6px;
  font-size: 0.8125rem;
  font-weight: 400;
  color: var(--ink-3);
}
.bar {
  grid-column: 2 / -1;
  height: 8px;
  border-radius: 4px;
  background: var(--track);
}
.bar i {
  display: block;
  height: 100%;
  border-radius: 4px;
  background: light-dark(var(--c), color-mix(in srgb, var(--c), white 30%));
}
.nothing {
  padding-block: 32px;
  text-align: center;
  color: var(--ink-2);
}
.worth {
  margin-top: 4px;
  font-size: 1.75rem;
  line-height: 1.35;
  font-weight: 700;
  letter-spacing: -0.02em;
}
.growth {
  margin-bottom: 20px;
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--ink-2);
}
@media (width < 560px) {
  .ranges {
    margin: 0;
  }
  .ranges label {
    padding-inline: 11px;
  }
  .card,
  .hero {
    padding-inline: 16px;
  }
}
</style>
