<script setup lang="ts">
import BaseButton from '@/components/BaseButton.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import ModalDialog from '@/components/ModalDialog.vue'

defineProps<{ title: string; text: string; yes: string; no: string; busy?: boolean; problem?: string }>()
const emit = defineEmits<{ yes: []; no: [] }>()
</script>

<template>
  <ModalDialog :title @close="emit('no')">
    <p>{{ text }}</p>
    <ErrorMessage :message="problem ?? ''" />
    <div class="buttons">
      <BaseButton kind="danger" :busy @click="emit('yes')">{{ yes }}</BaseButton>
      <!-- The safe answer has the focus, so Enter does no harm. -->
      <BaseButton kind="secondary" autofocus @click="emit('no')">{{ no }}</BaseButton>
    </div>
  </ModalDialog>
</template>

<style scoped>
p {
  color: var(--ink-2);
}
[role='alert']:not(:empty) {
  margin-top: 12px;
}
.buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  justify-content: end;
  margin-top: 24px;
}
</style>
