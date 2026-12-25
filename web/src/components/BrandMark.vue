<script lang="ts">
import { rosette } from '@/guilloche'

const FLOWER = rosette(18, { lines: 5, petals: 5, depth: 0.32, middle: 0.58 })
</script>

<script setup lang="ts">
defineProps<{ onDark?: boolean }>()
</script>

<template>
  <span class="brand" :class="{ 'on-dark': onDark }">
    <svg viewBox="-21 -21 42 42" aria-hidden="true"><path :d="FLOWER" /></svg>
    Alir
  </span>
</template>

<style scoped>
.brand {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  font-size: 1.125rem;
  font-weight: 700;
  letter-spacing: -0.02em;
}
svg {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  background: var(--button);
}
path {
  fill: none;
  stroke: rgb(255 255 255 / 85%);
  stroke-width: 1.1;
}
.on-dark {
  gap: 14px;
  font-size: 1.375rem;
  color: var(--on-panel);
}
.on-dark svg {
  width: 42px;
  height: 42px;
  border-radius: 12px;
  background: rgb(255 255 255 / 12%);
}
</style>
