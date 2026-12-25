<script setup lang="ts">
import { computed, ref } from 'vue'

import type { NetWorth } from '@/api/ledger'
import { smooth, ticks } from '@/chart'
import { monthName, shortMonth } from '@/dates'
import { rupiah, short } from '@/money'

const props = defineProps<{ months: NetWorth[] }>()

const scale = computed(() => ticks(props.months.map((m) => m.netWorth)))
// Positions in percent, so the chart fits every width and the text keeps its size.
const x = (i: number) => (props.months.length === 1 ? 50 : 2 + (i * 96) / (props.months.length - 1))
const y = (value: number) => {
  const [low, high] = [scale.value[0]!, scale.value.at(-1)!]
  return high === low ? 100 : 100 - ((value - low) / (high - low)) * 100
}
const line = computed(() => smooth(props.months.map((m, i) => [x(i), y(m.netWorth)])))
const area = computed(() => `${line.value}L${x(props.months.length - 1)} ${y(0)}L${x(0)} ${y(0)}Z`)

const pointed = ref<number | null>(null)
const shown = computed(() => pointed.value ?? props.months.length - 1)
function point(event: PointerEvent) {
  const box = (event.currentTarget as HTMLElement).getBoundingClientRect()
  const position = ((event.clientX - box.left) / box.width) * 100
  pointed.value = props.months.reduce((best, _, i) => (Math.abs(x(i) - position) < Math.abs(x(best) - position) ? i : best), 0)
}
</script>

<template>
  <figure>
    <div class="plot" aria-hidden="true" @pointermove="point" @pointerdown="point" @pointerleave="pointed = null">
      <div v-for="tick in scale" :key="tick" class="tick" :class="{ zero: tick === 0 }" :style="{ top: `${y(tick)}%` }"><span>{{ short(tick) }}</span></div>
      <svg viewBox="0 0 100 100" preserveAspectRatio="none">
        <defs>
          <linearGradient id="net-worth" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="var(--accent)" stop-opacity=".25" /><stop offset="1" stop-color="var(--accent)" stop-opacity="0" /></linearGradient>
        </defs>
        <path :d="area" fill="url(#net-worth)" />
        <path :d="line" class="line" />
      </svg>
      <div v-if="pointed !== null" class="ruler" :style="{ left: `${x(shown)}%` }" />
      <div class="dot" :style="{ left: `${x(shown)}%`, top: `${y(months[shown]!.netWorth)}%` }" />
      <div v-if="pointed !== null" class="tip" :style="{ left: `clamp(70px, ${x(shown)}%, 100% - 70px)`, top: `${y(months[shown]!.netWorth)}%` }">{{ monthName(months[shown]!.month) }}<strong>{{ rupiah(months[shown]!.netWorth) }}</strong></div>
      <span v-for="(m, i) in months" :key="m.month" class="month" :class="{ on: i === shown }" :style="{ left: `${x(i)}%` }">{{ shortMonth(m.month, 'short') }}</span>
    </div>
    <table class="visually-hidden">
      <caption>Net worth at the end of each month</caption>
      <tbody><tr v-for="m in months" :key="m.month"><th scope="row">{{ monthName(m.month) }}</th><td>{{ rupiah(m.netWorth) }}</td></tr></tbody>
    </table>
  </figure>
</template>

<style scoped>
figure {
  position: relative;
  margin: 0;
  padding: 10px 0 28px 48px;
}
.plot {
  position: relative;
  height: 196px;
  touch-action: pan-y;
}
.tick {
  position: absolute;
  right: 0;
  left: 0;
  border-top: 1px solid var(--rule);
}
.tick.zero {
  border-color: var(--line);
}
.tick span {
  position: absolute;
  top: -9px;
  right: 100%;
  margin-right: 10px;
  font-size: 0.75rem;
  line-height: 18px;
  color: var(--ink-3);
}
svg {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  overflow: visible;
}
.line {
  fill: none;
  stroke: var(--accent);
  stroke-width: 2.75;
  stroke-linecap: round;
  vector-effect: non-scaling-stroke;
}
.dot {
  position: absolute;
  width: 14px;
  height: 14px;
  border: 2px solid var(--surface);
  border-radius: 50%;
  background: var(--accent);
  translate: -50% -50%;
}
.ruler {
  position: absolute;
  inset-block: 0;
  border-left: 1px solid var(--line);
}
.tip {
  position: absolute;
  z-index: 1;
  display: grid;
  padding: 6px 12px;
  border-radius: 10px;
  background: var(--raised);
  box-shadow: 0 6px 20px rgb(0 0 0 / 20%);
  font-size: 0.75rem;
  white-space: nowrap;
  color: var(--ink-2);
  translate: -50% calc(-100% - 14px);
  pointer-events: none;
}
.tip strong {
  font-size: 0.875rem;
  color: var(--ink);
}
.month {
  position: absolute;
  top: calc(100% + 8px);
  font-size: 0.75rem;
  color: var(--ink-3);
  translate: -50%;
}
.month.on {
  font-weight: 600;
  color: var(--ink);
}
@media (width < 560px) {
  .month:nth-of-type(even):not(.on) {
    visibility: hidden;
  }
}
</style>
