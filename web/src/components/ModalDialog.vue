<script setup lang="ts">
import { X } from '@lucide/vue'
import { onBeforeUnmount, onMounted, useId, useTemplateRef } from 'vue'

defineProps<{ title: string; side?: boolean }>()
/**
 * The user wants to close it. The parent decides, for example to ask about changes first. If `forced`
 * is true, the browser has already closed it: Chrome does that when Esc is pressed again and again.
 */
const emit = defineEmits<{ close: [forced: boolean] }>()

const dialog = useTemplateRef('dialog')
const id = useId()

// The browser does the hard part: the page behind cannot be used, Esc works, and the focus goes back
// to where it was. That last part needs close(), removing the element is not enough.
onMounted(() => dialog.value?.showModal())
onBeforeUnmount(() => dialog.value?.close())
</script>

<template>
  <dialog ref="dialog" :class="{ 'side-dialog': side }" :aria-labelledby="id" @cancel.self.prevent="emit('close', false)" @close.self="emit('close', true)">
    <header>
      <h1 :id>{{ title }}</h1>
      <button type="button" aria-label="Close" @click="emit('close', false)"><X :size="18" aria-hidden="true" /></button>
    </header>
    <slot />
  </dialog>
</template>

<style scoped>
dialog {
  width: min(480px, 100vw - 32px);
  max-width: none;
  max-height: calc(100dvh - 32px);
  padding: 24px 28px 28px;
  overflow-y: auto;
  overscroll-behavior: contain;
  border: 0;
  border-radius: 24px;
  background: var(--surface);
  box-shadow: 0 20px 60px -8px rgb(10 31 27 / 35%);
  color: var(--ink);
  transition:
    opacity 180ms var(--ease-out),
    translate 260ms var(--ease-out);
}
.side-dialog {
  height: calc(100dvh - 32px);
  margin: 16px 16px 16px auto;
}
.side-dialog[open] {
  display: flex;
  flex-direction: column;
}
@starting-style {
  dialog[open] {
    opacity: 0;
    translate: 0 12px;
  }
  .side-dialog[open] {
    translate: 32px 0;
  }
}
dialog::backdrop {
  overflow: hidden;
  overscroll-behavior: contain;
  background: light-dark(rgb(10 31 27 / 55%), rgb(4 10 8 / 72%));
}
header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
h1 {
  font-size: 1.25rem;
  line-height: 1.4;
}
button {
  display: grid;
  place-items: center;
  width: 36px;
  height: 36px;
  margin-right: -8px;
  border: 0;
  border-radius: 50%;
  background: var(--pill);
}
button:hover {
  background: var(--selected);
}
@media (width < 560px) {
  dialog {
    padding: 20px 16px;
  }
  .side-dialog {
    margin-inline: auto;
  }
}
</style>
