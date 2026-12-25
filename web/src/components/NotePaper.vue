<script lang="ts">
import { ribbon, rosette } from '@/guilloche'

const LARGE = rosette(153, { lines: 20, petals: 9, depth: 0.3, middle: 0.6 })
const SMALL = rosette(66, { lines: 14, petals: 6, depth: 0.36, middle: 0.56 })
const BAND = ribbon(366, 32, 12, 4)
const TINY = rosette(9, { lines: 4, petals: 5, middle: 0.56 })
</script>

<script setup lang="ts">
defineProps<{ color: string; tiny?: boolean }>()
</script>

<!-- Paper with engraved lines, as on a banknote. -->
<template>
  <div class="paper" :class="{ tiny }" :style="{ '--c': color }">
    <svg v-if="tiny" viewBox="0 0 28 18" aria-hidden="true"><path transform="translate(20 9)" :d="TINY" stroke-opacity=".55" stroke-width=".6" /></svg>
    <svg v-else viewBox="0 0 366 246" preserveAspectRatio="xMaxYMid slice" aria-hidden="true">
      <g transform="translate(314 74)"><path :d="LARGE" stroke-opacity=".23" /><path :d="SMALL" stroke-opacity=".34" /></g>
      <path transform="translate(0 222)" :d="BAND" stroke-opacity=".19" />
    </svg>
    <slot />
  </div>
</template>

<style scoped>
.paper {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  border-radius: 20px;
  background: linear-gradient(135deg, color-mix(in srgb, var(--c), white 8%), color-mix(in srgb, var(--c), black 24%));
  box-shadow: 0 14px 30px -10px color-mix(in srgb, var(--c), transparent 60%);
  color: #fff;
  transition: background-color 200ms;
}
svg {
  position: absolute;
  inset: 0;
  z-index: -1;
  width: 100%;
  height: 100%;
  fill: none;
  stroke: #fff;
  stroke-width: 0.75;
}
.tiny {
  flex: none;
  width: 28px;
  height: 18px;
  border-radius: 4px;
  box-shadow: none;
}
</style>
