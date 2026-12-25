<script lang="ts">
import { ribbon, rosette } from '@/guilloche'

// Drawn once, not again for every visit.
const FLOWERS = [
  { path: rosette(620, { lines: 36, petals: 16, depth: 0.26, middle: 0.7 }), color: 'rgb(255 255 255 / 9%)' },
  { path: rosette(400, { lines: 30, petals: 12, depth: 0.3, middle: 0.64 }), color: 'rgb(143 227 194 / 17%)' },
  { path: rosette(230, { lines: 24, petals: 9, middle: 0.58 }), color: 'rgb(255 255 255 / 20%)' },
  { path: rosette(96, { lines: 18, petals: 6, depth: 0.36, middle: 0.54 }), color: 'rgb(240 201 135 / 40%)' },
]
const BAND = ribbon(1440, 70, 20, 7)
</script>

<script setup lang="ts">
import BrandMark from '@/components/BrandMark.vue'
import ThemeButton from '@/components/ThemeButton.vue'
</script>

<!-- The dark, engraved page around the login and the registration. -->
<template>
  <div class="page">
    <svg class="art" viewBox="0 0 1440 1024" preserveAspectRatio="xMaxYMid slice" aria-hidden="true">
      <g transform="translate(980 512)"><path v-for="flower in FLOWERS" :key="flower.color" :d="flower.path" :stroke="flower.color" /></g>
      <path transform="translate(0 960)" :d="BAND" stroke="rgb(255 255 255 / 8%)" />
    </svg>
    <header>
      <BrandMark on-dark />
      <ThemeButton class="theme" />
    </header>
    <main><slot /></main>
  </div>
</template>

<style scoped>
.page {
  position: relative;
  isolation: isolate;
  display: flex;
  flex-direction: column;
  min-height: 100dvh;
  padding: 52px clamp(20px, 6.4vw, 92px);
  overflow: hidden;
  background: linear-gradient(135deg, light-dark(#125a48, #0b3b30), light-dark(#071f1b, #040c0a));
}
.art {
  position: absolute;
  inset: 0;
  z-index: -1;
  width: 100%;
  height: 100%;
}
.art path {
  fill: none;
  stroke-width: 0.9;
}
header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.theme {
  width: 42px;
  height: 42px;
  background: rgb(255 255 255 / 12%);
  box-shadow: none;
  color: var(--on-panel);
}
.theme:hover {
  background: rgb(255 255 255 / 20%);
  color: var(--on-panel);
}
.theme:focus-visible {
  outline-color: var(--on-panel);
}
main {
  display: grid;
  flex: 1;
  align-items: center;
  justify-content: start;
  grid-template-columns: minmax(0, 440px);
  padding-block: 32px;
}
@media (width < 760px) {
  .page {
    padding-block: 24px;
  }
  main {
    justify-content: center;
  }
}
</style>
