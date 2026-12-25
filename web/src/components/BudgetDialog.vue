<script setup lang="ts">
import { computed, reactive, ref } from 'vue'

import { ApiError } from '@/api/client'
import { type Budget, deleteBudget, setBudget } from '@/api/budgets'
import BaseButton from '@/components/BaseButton.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import FormField from '@/components/FormField.vue'
import LookBadge from '@/components/LookBadge.vue'
import ModalDialog from '@/components/ModalDialog.vue'
import { useForm } from '@/form'
import { categoryLook } from '@/looks'
import { rupiah, toSen, toText } from '@/money'
import { useAlerts } from '@/stores/budgets'
import { useLedger } from '@/stores/ledger'

/** Without a budget, the category gets its first limit. */
const props = defineProps<{ categoryId: string; budget?: Budget; spent: number; month: string }>()
const emit = defineEmits<{ close: [] }>()

const category = useLedger().category(props.categoryId)
const alerts = useAlerts()
const values = reactive({ limit: props.budget ? toText(props.budget.limit) : '' })

// Setting the same limit twice changes nothing, so trying again is always safe.
const { errors, message, busy, submit } = useForm(values, { limit: (text) => (toSen(text) > 0 ? '' : 'Enter an amount above Rp 0.') }, async () => {
  await setBudget(props.categoryId, toSen(values.limit))
  done()
})
function done() {
  alerts.limits++
  emit('close')
}

const result = computed(() => {
  const left = toSen(values.limit) - props.spent
  if (!toSen(values.limit)) return `You spent ${rupiah(props.spent)} in ${props.month}.`
  return left >= 0 ? `${rupiah(left)} left in ${props.month}.` : `You are already ${rupiah(-left)} over this in ${props.month}.`
})

const asking = ref(false)
const problem = ref('')
async function remove() {
  problem.value = ''
  try {
    await deleteBudget(props.categoryId)
  } catch (error) {
    if (!(error instanceof ApiError)) throw error
    if (error.status !== 404) {
      problem.value = error.message
      return
    }
  }
  done()
}
</script>

<template>
  <ModalDialog :title="budget ? 'Change limit' : 'Set a limit'" @close="emit('close')">
    <form novalidate @submit.prevent="submit">
      <p class="category"><LookBadge :look="categoryLook(category)" :size="46" /><span><strong>{{ category?.name ?? budget?.categoryName }}</strong>{{ result }}</span></p>
      <FormField v-model="values.limit" label="Limit for every month" name="limit" type="amount" placeholder="0" autofocus hint="You get an alert at 80% and at 100%." :error="errors.limit" @input="errors.limit = ''" />
      <ErrorMessage :message />
      <div class="buttons">
        <BaseButton type="submit" :busy>{{ busy ? 'Saving…' : 'Save limit' }}</BaseButton>
        <BaseButton v-if="budget" kind="secondary" class="remove" @click="asking = true">Remove</BaseButton>
      </div>
    </form>
    <ConfirmDialog v-if="asking" title="Remove this limit?" text="Its alerts will be deleted too. Your transactions stay." yes="Remove limit" no="Keep it" :problem @no="asking = false" @yes="remove" />
  </ModalDialog>
</template>

<style scoped>
form {
  display: grid;
  gap: 14px;
}
.category {
  display: flex;
  align-items: center;
  gap: 16px;
  color: var(--ink-2);
}
.category strong {
  display: block;
  font-size: 1rem;
  color: var(--ink);
}
.buttons {
  display: flex;
  gap: 12px;
}
.buttons > * {
  min-height: 48px;
}
.buttons > :first-child {
  flex: 1;
}
.remove {
  color: var(--bad);
}
</style>
