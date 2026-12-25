<script setup lang="ts">
import { computed, ref } from 'vue'

import { dayName } from '@/dates'
import { rupiah } from '@/money'
import type { Balances } from '@/overview'

const props = defineProps<{ balances: Balances; today: string }>()

const days = computed(() => props.balances.days)
const values = computed(() => [props.balances.start, ...days.value.map((d) => d.balance)])
const high = computed(() => Math.max(1, ...values.value))
const low = computed(() => Math.min(0, ...values.value))
// Positions in percent. Each day is a step, because money does not change slowly.
const width = computed(() => 100 / days.value.length)
const middle = (i: number) => (i + 0.5) * width.value
const y = (value: number) => 100 - ((value - low.value) / (high.value - low.value)) * 100
const now = computed(() => days.value.findIndex((d) => d.date === props.today))
const known = computed(() => days.value.filter((d) => !d.expected).length)

const steps = (from: number, to: number) => days.value.slice(from, to).map((d, i) => `H${middle(from + i)}V${y(d.balance)}`).join('')
const line = computed(() => `M0 ${y(props.balances.start)}${steps(0, known.value)}${known.value === days.value.length ? 'H100' : ''}`)
const area = computed(() => `${line.value}V${y(0)}H0Z`)
const expected = computed(() => (known.value && known.value < days.value.length ? `M${middle(known.value - 1)} ${y(days.value[known.value - 1]!.balance)}${steps(known.value, days.value.length)}H100` : ''))

const lowest = computed(() => days.value.slice(0, known.value).reduce((best, d, i, all) => (d.balance < all[best]!.balance ? i : best), 0))
/** Only worth a label if the balance moved, and if it is not in the way of "Today". */
const showLowest = computed(() => known.value > 1 && days.value.some((d) => !d.expected && d.balance > days.value[lowest.value]!.balance) && lowest.value !== now.value)
const showToday = computed(() => now.value >= 0 && !(showLowest.value && Math.abs(middle(lowest.value) - middle(now.value)) < 20 && Math.abs(y(days.value[lowest.value]!.balance) - y(days.value[now.value]!.balance)) < 25))
/** Below the lowest point there is no line, so the label goes there if it fits above the days. */
const below = computed(() => y(days.value[lowest.value]!.balance) < 82)
const side = (i: number) => (middle(i) > 50 ? 'left' : 'right')

const pointed = ref<number | null>(null)
function point(event: PointerEvent) {
  const box = (event.currentTarget as HTMLElement).getBoundingClientRect()
  pointed.value = Math.min(days.value.length - 1, Math.max(0, Math.floor(((event.clientX - box.left) / box.width) * days.value.length)))
}
const labelled = (i: number) => i === 0 || i === days.value.length - 1 || ((i + 1) % 5 === 0 && i < days.value.length - 2)
</script>

<template>
  <figure>
    <div class="plot" aria-hidden="true" @pointermove="point" @pointerdown="point" @pointerleave="pointed = null">
      <svg viewBox="0 0 100 100" preserveAspectRatio="none">
        <defs>
          <linearGradient id="balance" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#8fe3c2" stop-opacity=".33" /><stop offset="1" stop-color="#8fe3c2" stop-opacity="0" /></linearGradient>
        </defs>
        <path :d="area" fill="url(#balance)" />
        <path :d="`M0 ${y(0)}H100`" class="zero" />
        <path :d="line" class="line" />
        <path v-if="expected" :d="expected" class="line expected" />
      </svg>
      <template v-if="showLowest">
        <i class="dot lowest" :style="{ left: `${middle(lowest)}%`, top: `${y(days[lowest]!.balance)}%` }" />
        <span class="label gold" :class="[side(lowest), { below }]" :style="{ left: `${middle(lowest)}%`, top: `${y(days[lowest]!.balance)}%` }">Lowest: {{ rupiah(days[lowest]!.balance) }}</span>
      </template>
      <template v-if="now >= 0">
        <i class="dot" :style="{ left: `${middle(now)}%`, top: `${y(days[now]!.balance)}%` }" />
        <span v-if="showToday" class="label" :class="side(now)" :style="{ left: `${middle(now)}%`, top: `${y(days[now]!.balance)}%` }">Today</span>
      </template>
      <template v-if="pointed !== null">
        <div class="ruler" :style="{ left: `${middle(pointed)}%` }" />
        <div class="tip" :style="{ left: `clamp(80px, ${middle(pointed)}%, 100% - 80px)` }">{{ dayName(days[pointed]!.date) }}{{ days[pointed]!.expected ? ', expected' : '' }}<strong>{{ rupiah(days[pointed]!.balance) }}</strong></div>
      </template>
      <template v-for="(d, i) in days" :key="d.date"><span v-if="labelled(i)" class="day" :class="{ on: i === now }" :style="{ left: `${middle(i)}%` }">{{ i + 1 }}</span></template>
    </div>
    <table class="visually-hidden">
      <caption>Money at the end of each day</caption>
      <tbody><tr v-for="d in days" :key="d.date"><th scope="row">{{ dayName(d.date) }}{{ d.expected ? ', expected' : '' }}</th><td>{{ rupiah(d.balance) }}</td></tr></tbody>
    </table>
  </figure>
</template>

<style scoped>
figure {
  position: relative;
  margin: 0;
  padding: 16px 0 30px;
}
.plot {
  position: relative;
  height: 150px;
  touch-action: pan-y;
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
  stroke: var(--mint);
  stroke-width: 2.5;
  stroke-linejoin: round;
  vector-effect: non-scaling-stroke;
}
.expected {
  stroke-width: 2;
  stroke-dasharray: 5 5;
}
.zero {
  stroke: rgb(255 255 255 / 18%);
  vector-effect: non-scaling-stroke;
}
.dot {
  position: absolute;
  width: 14px;
  height: 14px;
  border: 2px solid rgb(143 227 194 / 60%);
  border-radius: 50%;
  background: #fff;
  background-clip: padding-box;
  translate: -50% -50%;
}
.lowest {
  width: 11px;
  height: 11px;
  border-color: #0a2e28;
  background: var(--gold);
}
.label {
  position: absolute;
  font-size: 0.75rem;
  line-height: 18px;
  font-weight: 600;
  white-space: nowrap;
}
.label.left {
  translate: calc(-100% - 14px) -110%;
}
.label.right {
  translate: 14px -110%;
}
.label.left.below {
  translate: calc(-100% + 8px) 9px;
}
.label.right.below {
  translate: -8px 9px;
}
.gold {
  color: var(--gold);
}
.ruler {
  position: absolute;
  inset-block: 0;
  border-left: 1px solid rgb(255 255 255 / 35%);
}
.tip {
  position: absolute;
  top: -20px;
  z-index: 1;
  display: grid;
  padding: 6px 12px;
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
  font-size: 0.875rem;
  color: #10201c;
}
.day {
  position: absolute;
  top: calc(100% + 8px);
  font-size: 0.75rem;
  color: var(--on-panel-2);
  translate: -50%;
}
.day.on {
  font-weight: 700;
  color: #fff;
}
</style>
