<script setup lang="ts">
import { TriangleAlert } from '@lucide/vue'

defineProps<{ message: string }>()
</script>

<template>
  <!-- The element is always there: screen readers only announce changes inside an element they know. -->
  <div role="alert">
    <p v-if="message"><TriangleAlert :size="18" aria-hidden="true" />{{ message }}</p>
  </div>
</template>

<style scoped>
p {
  display: flex;
  gap: 10px;
  padding: 12px 16px;
  border-radius: var(--radius-control);
  background: var(--bad-surface);
  font-weight: 600;
  color: var(--bad);
}
svg {
  flex: none;
  margin-top: 1px;
}
</style>
