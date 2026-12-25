<script setup lang="ts">
import { Moon, Sun } from '@lucide/vue'

import { useTheme } from '@/theme'

const { shown, toggle } = useTheme()
</script>

<template>
  <button type="button" :aria-label="shown === 'dark' ? 'Switch to the light theme' : 'Switch to the dark theme'" @click="toggle">
    <component :is="shown === 'dark' ? Sun : Moon" :size="18" aria-hidden="true" />
  </button>
</template>

<style scoped>
button {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  border: 0;
  border-radius: 50%;
  background: var(--raised);
  box-shadow: var(--shadow-small);
  color: var(--ink-2);
}
button:hover {
  color: var(--ink);
}
</style>
