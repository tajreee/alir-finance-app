<script setup lang="ts">
defineProps<{ title: string; text: string }>()
</script>

<template>
  <section>
    <h1>{{ title }}</h1>
    <p class="text">{{ text }}</p>
    <slot />
    <footer><slot name="footer" /></footer>
  </section>
</template>

<style scoped>
section {
  padding: clamp(24px, 8vw, 36px);
  border-radius: 26px;
  background: var(--surface);
  box-shadow: 0 30px 80px -12px rgb(4 18 15 / 50%);
}
h1 {
  font-size: 2rem;
  line-height: 1.3;
}
.text {
  margin: 4px 0 28px;
  font-size: 0.9375rem;
  color: var(--ink-2);
}
section :deep(form) {
  display: grid;
  gap: 16px;
}
section :deep(form .button) {
  min-height: 54px;
}
footer {
  display: grid;
  gap: 10px;
  margin-top: 32px;
  padding-top: 22px;
  border-top: 1px solid var(--rule);
  color: var(--ink-2);
}
</style>
