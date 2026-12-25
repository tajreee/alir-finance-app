<script setup lang="ts">
import { reactive } from 'vue'

import { type Category, type CategoryKind, createCategory, updateCategory } from '@/api/ledger'
import BaseButton from '@/components/BaseButton.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import FormField from '@/components/FormField.vue'
import ModalDialog from '@/components/ModalDialog.vue'
import { required, useForm } from '@/form'
import { keepLook } from '@/looks'
import { useLedger } from '@/stores/ledger'

/** Without a category, it adds a new one. */
const props = defineProps<{ category?: Category }>()
const emit = defineEmits<{ close: [] }>()

const ledger = useLedger()
const values = reactive({ name: props.category?.name ?? '', kind: (props.category?.kind ?? 'EXPENSE') as string })

// Two categories cannot have the same name, so trying again never adds a second one.
const { errors, message, busy, submit } = useForm(values, { name: required('Enter a name.'), kind: () => '' }, async () => {
  const name = values.name.trim()
  if (props.category) {
    keepLook(props.category)
    await updateCategory(props.category.id, { name })
  } else await createCategory({ name, kind: values.kind as CategoryKind })
  void ledger.changed()
  emit('close')
})
</script>

<template>
  <ModalDialog :title="category ? 'Rename category' : 'Add a category'" @close="emit('close')">
    <form novalidate @submit.prevent="submit">
      <FormField v-model="values.name" label="Name" name="name" maxlength="100" autocomplete="off" autofocus :error="errors.name" @input="errors.name = ''" />
      <FormField v-if="!category" v-model="values.kind" label="For" name="kind" type="select"><option value="EXPENSE">Expenses</option><option value="INCOME">Income</option></FormField>
      <ErrorMessage :message />
      <BaseButton type="submit" :busy>{{ busy ? 'Saving…' : category ? 'Save name' : 'Add category' }}</BaseButton>
    </form>
  </ModalDialog>
</template>

<style scoped>
form {
  display: grid;
  gap: 14px;
}
</style>
