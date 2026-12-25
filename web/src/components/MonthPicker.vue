<script setup lang="ts">
import { ChevronLeft, ChevronRight } from '@lucide/vue'

import { addMonths, monthName } from '@/dates'

const month = defineModel<string>({ required: true })
</script>

<template>
  <div class="month" role="group" aria-label="Month">
    <button type="button" :aria-label="`Go to ${monthName(addMonths(month, -1))}`" @click="month = addMonths(month, -1)"><ChevronLeft :size="18" aria-hidden="true" /></button>
    <span aria-live="polite">{{ monthName(month) }}</span>
    <button type="button" :aria-label="`Go to ${monthName(addMonths(month, 1))}`" @click="month = addMonths(month, 1)"><ChevronRight :size="18" aria-hidden="true" /></button>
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
span {
  min-width: 108px;
  font-size: 0.8125rem;
  font-weight: 600;
  text-align: center;
}
button {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border: 0;
  border-radius: 50%;
  background: none;
  color: var(--ink-2);
}
button:hover {
  color: var(--ink);
}
</style>
