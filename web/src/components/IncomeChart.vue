<script setup lang="ts">
import { computed, ref } from 'vue'

import type { IncomeStatement } from '@/api/ledger'
import { ticks } from '@/chart'
import { monthName, shortMonth } from '@/dates'
import { rupiah, short } from '@/money'

const props = defineProps<{ months: IncomeStatement['months'] }>()
const scale = computed(() => ticks(props.months.flatMap((m) => [m.income, m.expenses]), 3))
const top = computed(() => scale.value.at(-1) || 1)
const height = (value: number) => `${(value / top.value) * 100}%`
const pointed = ref<number | null>(null)
</script>

<template>
  <figure>
    <div class="plot" aria-hidden="true" @pointerleave="pointed = null">
      <div v-for="tick in scale" :key="tick" class="tick" :style="{ bottom: height(tick) }"><span>{{ short(tick) }}</span></div>
      <div v-for="(m, i) in months" :key="m.month" class="group" :class="{ on: i === months.length - 1, dim: pointed !== null && pointed !== i }" @pointerenter="pointed = i" @pointerdown="pointed = i">
        <i class="in" :style="{ height: height(m.income) }" /><i class="out" :style="{ height: height(m.expenses) }" />
        <span class="month">{{ shortMonth(m.month, 'short') }}</span>
        <div v-if="pointed === i" class="tip" :class="{ first: i < 2, last: i >= months.length - 2 && i >= 2 }">{{ monthName(m.month) }}<strong>{{ rupiah(m.income) }} in</strong><strong>{{ rupiah(m.expenses) }} out</strong></div>
      </div>
    </div>
    <table class="visually-hidden">
      <caption>Income and expenses per month</caption>
      <thead><tr><th scope="col">Month</th><th scope="col">Came in</th><th scope="col">Went out</th></tr></thead>
      <tbody><tr v-for="m in months" :key="m.month"><th scope="row">{{ monthName(m.month) }}</th><td>{{ rupiah(m.income) }}</td><td>{{ rupiah(m.expenses) }}</td></tr></tbody>
    </table>
  </figure>
</template>

<style scoped>
figure {
  position: relative;
  margin: 0;
  padding: 24px 0 30px 44px;
}
.plot {
  position: relative;
  display: flex;
  height: 204px;
}
.tick {
  position: absolute;
  right: 0;
  left: 0;
  border-bottom: 1px solid rgb(255 255 255 / 10%);
}
.tick span {
  position: absolute;
  right: 100%;
  bottom: -9px;
  margin-right: 10px;
  font-size: 0.75rem;
  line-height: 18px;
  color: var(--on-panel-2);
}
.group {
  position: relative;
  display: flex;
  flex: 1;
  min-width: 0; /* or twelve months would not fit on a phone */
  align-items: flex-end;
  justify-content: center;
  gap: 2px;
  padding-inline: 2px;
  transition: opacity 150ms;
}
.dim {
  opacity: 0.45;
}
.group i {
  flex: 0 1 22px;
  border-radius: 6px 6px 0 0;
}
.in {
  background: linear-gradient(var(--mint), rgb(143 227 194 / 72%));
}
.out {
  background: linear-gradient(var(--gold), rgb(240 201 135 / 72%));
}
.month {
  position: absolute;
  top: calc(100% + 8px);
  font-size: 0.75rem;
  color: var(--on-panel-2);
}
.on .month {
  font-weight: 700;
  color: #fff;
}
.tip {
  position: absolute;
  top: -14px;
  left: 50%;
  z-index: 1;
  display: grid;
  padding: 7px 12px;
  border-radius: 10px;
  background: #fff;
  box-shadow: 0 6px 20px rgb(0 0 0 / 30%);
  font-size: 0.75rem;
  white-space: nowrap;
  color: #4a5b56;
  translate: -50%;
  pointer-events: none;
}
.tip strong {
  font-size: 0.8125rem;
  color: #10201c;
}
.tip.first {
  left: 0;
  translate: 0;
}
.tip.last {
  right: 0;
  left: auto;
  translate: 0;
}
@media (width < 560px) {
  .group:nth-of-type(even) .month {
    visibility: hidden;
  }
}
</style>
