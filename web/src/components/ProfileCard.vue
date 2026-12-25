<script setup lang="ts">
import { reactive, ref } from 'vue'

import BaseButton from '@/components/BaseButton.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import FormField from '@/components/FormField.vue'
import { required, useForm } from '@/form'
import { useSession } from '@/stores/session'
import { timezones } from '@/timezones'

const session = useSession()
const user = session.user!
const values = reactive({ displayName: user.displayName, timezone: user.timezone })
const zones = timezones(user.timezone)
const done = ref(false)

const { errors, message, busy, submit } = useForm(values, { displayName: required('Enter your name.'), timezone: required('Choose a time zone.') }, async () => {
  await session.change({ displayName: values.displayName.trim(), timezone: values.timezone })
  done.value = true
})
</script>

<template>
  <section class="card">
    <h2>Profile</h2>
    <form novalidate @submit.prevent="submit" @input="done = false">
      <FormField v-model="values.displayName" label="Name" name="displayName" autocomplete="name" maxlength="100" :error="errors.displayName" @input="errors.displayName = ''" />
      <FormField :model-value="user.email" label="Email" name="email" type="email" readonly hint="Cannot be changed yet" />
      <FormField v-model="values.timezone" label="Time zone" name="timezone" type="select" hint="Recurring payments start with your day" :error="errors.timezone">
        <optgroup v-for="group in zones" :key="group.label" :label="group.label"><option v-for="zone in group.zones" :key="zone.value" :value="zone.value">{{ zone.label }}</option></optgroup>
      </FormField>
      <FormField model-value="Indonesian rupiah" label="Currency" name="currency" readonly hint="Fixed, or existing amounts would become wrong" />
      <ErrorMessage :message />
      <div class="end"><BaseButton type="submit" :busy>{{ busy ? 'Saving…' : 'Save profile' }}</BaseButton><span role="status">{{ done ? 'Saved' : '' }}</span></div>
    </form>
  </section>
</template>

<style scoped>
form {
  display: grid;
  gap: 14px;
  margin-top: 14px;
}
form :deep([readonly]) {
  color: var(--ink-2);
}
.end {
  display: flex;
  align-items: center;
  gap: 16px;
}
.end span {
  font-weight: 600;
  color: var(--accent);
}
</style>
