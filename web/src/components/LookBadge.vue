<script setup lang="ts">
import type { Look } from '@/looks'

defineProps<{ look: Look; size?: number }>()
</script>

<template>
  <span class="badge" :style="{ '--c': look.color, '--size': `${size ?? 36}px` }"><component :is="look.icon" aria-hidden="true" /></span>
</template>

<style scoped>
.badge {
  display: grid;
  place-items: center;
  flex: none;
  width: var(--size);
  height: var(--size);
  border-radius: calc(var(--size) * 0.3);
  background: linear-gradient(color-mix(in srgb, var(--c), white 14%), var(--c));
  color: #fff;
}
svg {
  width: 50%;
  height: 50%;
}
</style>
