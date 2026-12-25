<script setup lang="ts">
import { nextTick } from 'vue'

import { tidy } from '@/money'

/** The amount as it is written, such as "85.000". Use toSen() to calculate with it. */
const text = defineModel<string>({ required: true })

async function input(event: Event) {
  const field = event.target as HTMLInputElement
  // Dots appear while someone types, which would move the cursor. Count what is behind it instead.
  const behind = count(field.value.slice(field.selectionStart ?? field.value.length))
  text.value = tidy(field.value)
  field.value = text.value // also if the tidy text is the same as before, for example after a letter
  await nextTick()
  let position = field.value.length
  while (position > 0 && count(field.value.slice(position)) < behind) position--
  field.setSelectionRange(position, position)
}
const count = (part: string) => part.replace(/[^\d,]/g, '').length
</script>

<template>
  <input :value="text" type="text" inputmode="decimal" autocomplete="off" @input="input" />
</template>
