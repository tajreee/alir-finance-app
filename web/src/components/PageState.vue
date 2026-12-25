<script setup lang="ts">
import BaseButton from '@/components/BaseButton.vue'

defineProps<{ state: 'loading' | 'failed' }>()
const emit = defineEmits<{ retry: [] }>()
</script>

<template>
  <div class="state" :class="state" role="status">
    <template v-if="state === 'loading'">Loading…</template>
    <template v-else>
      <p>We could not load this. Your data is safe.</p>
      <BaseButton kind="secondary" @click="emit('retry')">Try again</BaseButton>
    </template>
  </div>
</template>

<style scoped>
.state {
  display: grid;
  gap: 12px;
  justify-items: center;
  padding: 48px 16px;
  color: var(--ink-2);
}
/* Only if it takes long: a short flash is worse than nothing. */
.loading {
  animation: appear 200ms 400ms both;
}
@keyframes appear {
  from {
    opacity: 0;
  }
}
</style>
