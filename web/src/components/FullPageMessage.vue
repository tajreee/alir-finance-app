<script setup lang="ts">
import BrandMark from '@/components/BrandMark.vue'

defineProps<{ title: string; text: string }>()
</script>

<template>
  <main>
    <BrandMark />
    <h1>{{ title }}</h1>
    <p>{{ text }}</p>
    <slot />
  </main>
</template>

<style scoped>
main {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  justify-content: center;
  max-width: 480px;
  min-height: 100dvh;
  margin-inline: auto;
  padding: 24px;
}
h1 {
  margin-top: 28px;
}
p {
  margin: 6px 0 22px;
  font-size: 0.9375rem;
  color: var(--ink-2);
}
</style>
