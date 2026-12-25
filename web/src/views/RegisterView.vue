<script setup lang="ts">
import { reactive } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { ApiError } from '@/api/client'
import BaseButton from '@/components/BaseButton.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import FormField from '@/components/FormField.vue'
import WelcomeCard from '@/components/WelcomeCard.vue'
import { email, required, useForm } from '@/form'
import WelcomeLayout from '@/layouts/WelcomeLayout.vue'
import { nextPage } from '@/router'
import { useSession } from '@/stores/session'
import { here, timezones } from '@/timezones'

const SHORTEST = 12 // the same rule as in user-service

const session = useSession()
const router = useRouter()
const route = useRoute()
const zones = timezones()

const values = reactive({ displayName: '', email: '', password: '', timezone: here() })
const rules = { displayName: required('Enter your name.'), email, password: longEnough, timezone: required('Choose a time zone.') }
const { errors, message, busy, leave, submit } = useForm(values, rules, async () => {
  const address = values.email.trim()
  try {
    await session.register({ email: address, password: values.password, displayName: values.displayName.trim(), currency: 'IDR', timezone: values.timezone })
  } catch (error) {
    if (error instanceof ApiError && error.status === 409) throw new ApiError(409, error.message, { email: 'This address already has an account. Log in instead.' })
    throw error
  }
  try {
    await session.login(address, values.password)
  } catch {
    // The account exists now, so sending this form again would fail.
    await router.replace({ name: 'login', query: { registered: 'yes' } })
    return
  }
  await router.replace(nextPage(route.query.next))
})

function longEnough(password: string): string {
  const length = [...password].length // counts an emoji as one character, as the server does
  return length >= SHORTEST ? '' : `Use at least ${SHORTEST} characters. You have ${length}.`
}
</script>

<template>
  <WelcomeLayout>
    <WelcomeCard title="Create an account" text="Other users cannot see your numbers.">
      <form novalidate @submit.prevent="submit">
        <FormField v-model="values.displayName" label="Name" name="displayName" autocomplete="name" maxlength="100" required :error="errors.displayName" @input="errors.displayName = ''" />
        <FormField v-model="values.email" label="Email" name="email" type="email" autocomplete="username" spellcheck="false" maxlength="254" required :error="errors.email" @blur="leave('email')" @input="errors.email = ''" />
        <FormField
          v-model="values.password"
          label="Password"
          name="password"
          type="password"
          autocomplete="new-password"
          maxlength="128"
          required
          :hint="errors.password ? undefined : 'At least 12 characters. A short sentence is easy to remember.'"
          :error="errors.password"
          @blur="leave('password')"
          @input="errors.password = ''"
        />
        <FormField v-model="values.timezone" label="Time zone" name="timezone" type="select" hint="We found this on your computer. Amounts are in rupiah." :error="errors.timezone" @change="errors.timezone = ''">
          <optgroup v-for="group in zones" :key="group.label" :label="group.label">
            <option v-for="zone in group.zones" :key="zone.value" :value="zone.value">{{ zone.label }}</option>
          </optgroup>
        </FormField>
        <ErrorMessage :message />
        <BaseButton type="submit" :busy>{{ busy ? 'Creating your account…' : 'Create account' }}</BaseButton>
      </form>
      <template #footer>
        Already have an account?
        <BaseButton kind="secondary" :to="{ name: 'login' }">Log in</BaseButton>
      </template>
    </WelcomeCard>
  </WelcomeLayout>
</template>
