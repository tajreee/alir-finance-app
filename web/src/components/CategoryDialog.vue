<script setup lang="ts">
import { computed, reactive } from 'vue'

import { type Category, type CategoryIcon, type CategoryKind, createCategory, updateCategory } from '@/api/ledger'
import BaseButton from '@/components/BaseButton.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import FormField from '@/components/FormField.vue'
import LookBadge from '@/components/LookBadge.vue'
import ModalDialog from '@/components/ModalDialog.vue'
import { required, useForm } from '@/form'
import { CATEGORY_ICONS, categoryLook } from '@/looks'
import { useLedger } from '@/stores/ledger'

/** Without a category, it adds a new one. */
const props = defineProps<{ category?: Category }>()
const emit = defineEmits<{ close: [] }>()

const ledger = useLedger()
const values = reactive({ name: props.category?.name ?? '', kind: (props.category?.kind ?? 'EXPENSE') as string, icon: (props.category?.icon ?? 'LABEL') as string })
/** The general icon already has the colour of this category. A new category gets one when it is saved. */
const icons = computed(() => Object.entries(CATEGORY_ICONS).map(([value, look]) => ({ value, label: look.label, look: value === 'LABEL' && props.category ? categoryLook({ id: props.category.id, icon: value }) : look })))

// Two categories cannot have the same name, so trying again never adds a second one.
const { errors, message, busy, submit } = useForm(values, { name: required('Enter a name.'), kind: () => '', icon: () => '' }, async () => {
  const name = values.name.trim()
  const icon = values.icon as CategoryIcon
  if (props.category) await updateCategory(props.category.id, { name, icon })
  else await createCategory({ name, kind: values.kind as CategoryKind, icon })
  void ledger.changed()
  emit('close')
})
</script>

<template>
  <ModalDialog :title="category ? 'Change category' : 'Add a category'" @close="emit('close')">
    <form novalidate @submit.prevent="submit">
      <FormField v-model="values.name" label="Name" name="name" maxlength="100" autocomplete="off" autofocus :error="errors.name" @input="errors.name = ''" />
      <FormField v-if="!category" v-model="values.kind" label="For" name="kind" type="select"><option value="EXPENSE">Expenses</option><option value="INCOME">Income</option></FormField>
      <fieldset>
        <legend>Icon</legend>
        <label v-for="item in icons" :key="item.value" :title="item.label"><input v-model="values.icon" type="radio" name="icon" class="visually-hidden" :value="item.value" :aria-label="item.label" /><LookBadge :look="item.look" :size="38" /></label>
      </fieldset>
      <ErrorMessage :message />
      <BaseButton type="submit" :busy>{{ busy ? 'Saving…' : category ? 'Save' : 'Add category' }}</BaseButton>
    </form>
  </ModalDialog>
</template>

<style scoped>
form {
  display: grid;
  gap: 14px;
}
fieldset {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(48px, 1fr));
  gap: 4px;
  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
}
legend {
  margin-bottom: 6px;
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--ink-2);
}
label {
  position: relative; /* keeps the hidden input here, so that focus does not scroll the dialog */
  display: grid;
  place-items: center;
  padding-block: 5px;
  border-radius: 14px;
  cursor: pointer;
}
label:hover {
  background: var(--field);
}
label:has(:checked) {
  background: var(--selected);
  box-shadow: inset 0 0 0 2px var(--accent);
}
label:has(:focus-visible) {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}
</style>
