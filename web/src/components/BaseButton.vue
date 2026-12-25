<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'

const props = defineProps<{
  kind?: 'primary' | 'secondary' | 'danger'
  /** Makes it a link to another page. */
  to?: RouteLocationRaw
  /** Something is being sent. The button keeps the focus, but does nothing. */
  busy?: boolean
}>()

const attributes = computed(() => (props.to ? { to: props.to } : { type: 'button', 'aria-disabled': props.busy || undefined }))
</script>

<template>
  <component :is="to ? RouterLink : 'button'" class="button" :class="kind ?? 'primary'" v-bind="attributes"><slot /></component>
</template>

<style scoped>
.button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 44px;
  padding: 10px 20px;
  border: 1px solid transparent;
  border-radius: var(--radius-control);
  font-weight: 600;
  text-decoration: none;
  transition:
    filter 150ms var(--ease-out),
    background-color 150ms var(--ease-out),
    transform 150ms var(--ease-out);
}
.button:active {
  transform: translateY(1px);
}
.primary {
  background: var(--button) border-box;
  box-shadow: var(--shadow-button);
  color: #fff;
}
.primary:hover {
  filter: brightness(1.12);
}
.secondary {
  border-color: var(--line);
  background: var(--surface);
  color: var(--ink);
}
.secondary:hover {
  background: var(--pill);
}
.danger {
  background: light-dark(#b3261e, #c5453b);
  color: #fff;
}
.danger:hover {
  filter: brightness(1.1);
}
.button[aria-disabled] {
  cursor: progress;
  filter: saturate(0.5);
}
</style>
