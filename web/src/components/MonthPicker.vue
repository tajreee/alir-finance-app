<script setup lang="ts">
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import { computed, ref, useTemplateRef } from 'vue'

import { incomeStatement } from '@/api/ledger'
import PopoverButton from '@/components/PopoverButton.vue'
import { addMonths, monthName, shortMonth } from '@/dates'
import { rupiah } from '@/money'

/** `last` is the last month that can be chosen. */
const props = defineProps<{ last?: string }>()
const month = defineModel<string>({ required: true })

const popover = useTemplateRef('popover')
const year = ref(month.value.slice(0, 4))
const totals = ref(new Map<string, { income: number; expenses: number }>())
const months = computed(() => Array.from({ length: 12 }, (_, i) => `${year.value}-${String(i + 1).padStart(2, '0')}`))
const most = computed(() => Math.max(1, ...months.value.flatMap((m) => [totals.value.get(m)?.income ?? 0, totals.value.get(m)?.expenses ?? 0])))
const tooLate = (value: string) => props.last !== undefined && value > props.last

async function show(wanted: string) {
  year.value = wanted
  try {
    const found = await incomeStatement(`${wanted}-01`, `${wanted}-12`)
    if (year.value === wanted) totals.value = new Map(found.months.map((m) => [m.month, m]))
  } catch {
    // The months can be chosen without the bars.
  }
}
const otherYear = (count: number) => String(Number(year.value) + count)

function choose(value: string) {
  month.value = value
  popover.value?.close()
}
function describe(value: string) {
  const t = totals.value.get(value)
  return monthName(value) + (t ? `: ${rupiah(t.income)} in, ${rupiah(t.expenses)} out` : '')
}
</script>

<template>
  <div class="month" role="group" aria-label="Month">
    <button type="button" class="arrow" :aria-label="`Go to ${monthName(addMonths(month, -1))}`" @click="month = addMonths(month, -1)"><ChevronLeft :size="18" aria-hidden="true" /></button>
    <PopoverButton ref="popover" class="name" panel="Choose a month" @open="show(month.slice(0, 4))">
      <template #button><span aria-live="polite">{{ monthName(month) }}</span></template>
      <div class="year">
        <button type="button" class="arrow" :aria-label="`Show ${otherYear(-1)}`" @click="show(otherYear(-1))"><ChevronLeft :size="18" aria-hidden="true" /></button>
        <strong aria-live="polite">{{ year }}</strong>
        <button type="button" class="arrow" :aria-label="`Show ${otherYear(1)}`" :disabled="tooLate(`${otherYear(1)}-01`)" @click="show(otherYear(1))"><ChevronRight :size="18" aria-hidden="true" /></button>
      </div>
      <div class="months">
        <button v-for="m in months" :key="m" type="button" :aria-label="describe(m)" :title="describe(m)" :aria-pressed="m === month" :disabled="tooLate(m)" @click="choose(m)">
          {{ shortMonth(m, 'short') }}
          <span class="bars" aria-hidden="true"><i class="in" :style="{ height: `${((totals.get(m)?.income ?? 0) / most) * 100}%` }" /><i class="out" :style="{ height: `${((totals.get(m)?.expenses ?? 0) / most) * 100}%` }" /></span>
        </button>
      </div>
      <p class="key" aria-hidden="true"><i class="in" />In<i class="out" />Out</p>
    </PopoverButton>
    <button type="button" class="arrow" :aria-label="`Go to ${monthName(addMonths(month, 1))}`" :disabled="tooLate(addMonths(month, 1))" @click="month = addMonths(month, 1)"><ChevronRight :size="18" aria-hidden="true" /></button>
  </div>
</template>

<style scoped>
.month {
  display: inline-flex;
  align-items: center;
  height: 36px;
  border-radius: 18px;
  background: var(--raised);
  box-shadow: var(--shadow-small);
}
.month :deep(.name) {
  height: 100%;
  min-width: 108px;
  padding: 0;
  border: 0;
  background: none;
  font-size: 0.8125rem;
  font-weight: 600;
}
.month :deep(.name:hover) {
  color: var(--accent);
}
.arrow {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border: 0;
  border-radius: 50%;
  background: none;
  color: var(--ink-2);
}
.arrow:hover {
  color: var(--ink);
}
button:disabled {
  opacity: 0.35;
  cursor: default;
}
.year {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 1rem;
}
.months {
  display: grid;
  grid-template-columns: repeat(6, 88px);
  gap: 6px;
  margin-top: 8px;
}
.months button {
  display: grid;
  gap: 8px;
  height: 98px;
  padding: 9px 0 10px;
  border: 0;
  border-radius: 14px;
  background: var(--pill);
  font-size: 0.8125rem;
  font-weight: 600;
  text-align: center;
  color: var(--ink-2);
}
.months button:not(:disabled):hover {
  background: var(--selected);
}
.months [aria-pressed='true'],
.months [aria-pressed='true']:not(:disabled):hover {
  background: #17705a;
  color: #fff;
}
.bars {
  display: flex;
  align-items: flex-end;
  justify-content: center;
  gap: 2px;
  height: 52px;
}
.bars i {
  width: 14px;
  border-radius: 4px 4px 0 0;
}
.in {
  background: var(--accent);
}
.out {
  background: light-dark(#b98a3e, #f0c987);
}
[aria-pressed='true'] .in {
  background: #fff;
}
[aria-pressed='true'] .out {
  background: #f0c987;
}
.key {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 12px;
  font-size: 0.75rem;
  font-weight: 600;
  color: var(--ink-2);
}
.key i {
  width: 10px;
  height: 10px;
  border-radius: 3px;
}
.key .out {
  margin-left: 12px;
}
@media (width < 640px) {
  .months {
    grid-template-columns: repeat(4, minmax(0, 72px));
    justify-content: center;
  }
}
</style>
