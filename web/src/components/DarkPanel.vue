<script setup lang="ts">
import { ribbon, rosette } from '@/guilloche'

const LARGE = rosette(250, { lines: 24, petals: 12, depth: 0.28, middle: 0.66 })
const SMALL = rosette(130, { lines: 18, petals: 8, middle: 0.58 })
const BAND = ribbon(1136, 40, 16, 6)
</script>

<!-- The dark panel with the engraved pattern, for the most important thing on a page. -->
<template>
  <section>
    <svg viewBox="0 0 1136 328" preserveAspectRatio="xMaxYMid slice" aria-hidden="true">
      <g transform="translate(986 70)"><path :d="LARGE" stroke-opacity=".09" /><path :d="SMALL" stroke-opacity=".13" /></g>
      <path transform="translate(0 316)" :d="BAND" stroke-opacity=".06" />
    </svg>
    <slot />
  </section>
</template>

<style scoped>
section {
  position: relative;
  isolation: isolate;
  padding: clamp(24px, 4vw, 40px);
  overflow: hidden;
  border-radius: var(--radius-panel);
  background: var(--panel);
  box-shadow: var(--shadow-card);
  color: var(--on-panel);
}
svg {
  position: absolute;
  inset: 0;
  z-index: -1;
  width: 100%;
  height: 100%;
  fill: none;
  stroke: #fff;
  stroke-width: 0.8;
}
</style>
