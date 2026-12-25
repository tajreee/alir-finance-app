<script setup lang="ts">
import { reactive } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import BaseButton from '@/components/BaseButton.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import FormField from '@/components/FormField.vue'
import WelcomeCard from '@/components/WelcomeCard.vue'
import { email, required, useForm } from '@/form'
import WelcomeLayout from '@/layouts/WelcomeLayout.vue'
import { nextPage } from '@/router'
import { useSession } from '@/stores/session'

const session = useSession()
const router = useRouter()
const route = useRoute()

const values = reactive({ email: '', password: '' })
const { errors, message, busy, leave, submit } = useForm(values, { email, password: required('Enter your password.') }, async () => {
  await session.login(values.email.trim(), values.password)
  await router.replace(nextPage(route.query.next))
})
</script>

<template>
  <WelcomeLayout>
    <WelcomeCard title="Log in" :text="route.query.registered ? 'Your account is ready. Log in to open it.' : 'See where your money went this month.'">
      <form novalidate @submit.prevent="submit">
        <FormField v-model="values.email" label="Email" name="email" type="email" autocomplete="username" spellcheck="false" required :error="errors.email" @blur="leave('email')" @input="errors.email = ''" />
        <FormField v-model="values.password" label="Password" name="password" type="password" autocomplete="current-password" required :error="errors.password" @input="errors.password = ''" />
        <ErrorMessage :message />
        <BaseButton type="submit" :busy>{{ busy ? 'Logging in…' : 'Log in' }}</BaseButton>
      </form>
      <template #footer>
        New here?
        <BaseButton kind="secondary" :to="{ name: 'register', query: route.query.next ? { next: route.query.next } : {} }">Create an account</BaseButton>
      </template>
    </WelcomeCard>
  </WelcomeLayout>
</template>
