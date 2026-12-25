<script setup lang="ts">
import { computed } from 'vue'

import type { Transaction } from '@/api/ledger'
import { dayName, monthName, weeks } from '@/dates'
import { rupiah } from '@/money'

const props = defineProps<{ month: string; today: string; transactions: Transaction[] }>()
/** The day that is chosen, or nothing for all days. */
const day = defineModel<string | undefined>({ required: true })

const DAYS = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday']
const STEPS = [0, 10_000_000, 30_000_000, 70_000_000] // in sen: up to Rp 100.000, 300.000 and 700.000

const spent = computed(() => {
  const result = new Map<string, number>()
  for (const t of props.transactions) if (t.type === 'EXPENSE') result.set(t.date, (result.get(t.date) ?? 0) + t.amount)
  return result
})
const heat = (amount: number) => STEPS.filter((step) => amount > step).length
const title = (date: string) => `${dayName(date)}: ${spent.value.has(date) ? rupiah(spent.value.get(date)!) : 'nothing'} spent`
</script>

<template>
  <section class="card">
    <h2>Spending per day</h2>
    <table>
      <caption class="visually-hidden">{{ monthName(month) }}. Choose a day to see only its transactions.</caption>
      <thead>
        <tr><th v-for="name in DAYS" :key="name" scope="col" :abbr="name"><span aria-hidden="true">{{ name[0] }}</span><span class="visually-hidden">{{ name }}</span></th></tr>
      </thead>
      <tbody>
        <tr v-for="(week, i) in weeks(month)" :key="i">
          <td v-for="(date, j) in week" :key="j">
            <button v-if="date" type="button" :class="[`heat-${heat(spent.get(date) ?? 0)}`, { today: date === today, later: date > today && !spent.has(date) }]" :title="title(date)" :aria-label="title(date)" :aria-pressed="day === date" @click="day = day === date ? undefined : date">
              {{ Number(date.slice(8)) }}
            </button>
          </td>
        </tr>
      </tbody>
    </table>
    <p class="scale" aria-hidden="true">Less<i v-for="step in 5" :key="step" :class="`heat-${step - 1}`" />More</p>
  </section>
</template>

<style scoped>
table {
  width: 100%;
  margin-top: 12px;
  table-layout: fixed;
  border-collapse: collapse;
}
th {
  padding-bottom: 6px;
  font-size: 0.75rem;
  font-weight: 600;
  color: var(--ink-3);
}
td {
  height: 50px;
  padding: 0;
  text-align: center;
}
button {
  width: 42px;
  max-width: 94%;
  height: 42px;
  padding: 0;
  border: 0;
  border-radius: 13px;
  font-weight: 600;
}
button:hover {
  filter: brightness(0.95);
}
.heat-0 {
  background: var(--heat-0);
}
.heat-1 {
  background: var(--heat-1);
}
.heat-2 {
  background: var(--heat-2);
}
.heat-3 {
  background: var(--heat-3);
  color: #0c1614;
}
.heat-4 {
  background: var(--heat-4);
  color: light-dark(#fff, #0c1614);
}
.later {
  background: none;
  color: var(--ink-3);
}
.today {
  box-shadow: inset 0 0 0 2px var(--accent);
}
[aria-pressed='true'] {
  outline: 2px solid var(--ink);
  outline-offset: 2px;
}
.scale {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 10px;
  font-size: 0.75rem;
  color: var(--ink-3);
}
.scale i {
  width: 20px;
  height: 18px;
  border-radius: 5px;
}
.scale i:first-of-type {
  margin-left: 6px;
}
.scale i:last-of-type {
  margin-right: 6px;
}
</style>
