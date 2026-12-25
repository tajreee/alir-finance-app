<script setup lang="ts">
import { Calendar, Pencil } from '@lucide/vue'
import { computed, nextTick, onWatcherCleanup, ref, useTemplateRef, watch } from 'vue'

import { type Budget, listBudgets } from '@/api/budgets'
import { ApiError } from '@/api/client'
import { createRule, createTransaction, deleteTransaction, replaceTransaction, type Transaction, type TransactionDetails } from '@/api/ledger'
import BaseButton from '@/components/BaseButton.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import EntryFields from '@/components/EntryFields.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import FormField from '@/components/FormField.vue'
import ModalDialog from '@/components/ModalDialog.vue'
import { isDate, monthOf, shortDate, today } from '@/dates'
import { useEntry } from '@/entry-form'
import { useForm } from '@/form'
import { rupiah, toSen } from '@/money'
import { effect } from '@/overview'
import { nextMonthly } from '@/rules'
import { useLedger } from '@/stores/ledger'
import { useSession } from '@/stores/session'

/** Without a transaction, it records a new one. */
const props = defineProps<{ transaction?: Transaction }>()
const emit = defineEmits<{ close: [] }>()

const ledger = useLedger()
const session = useSession()
const fields = useTemplateRef('fields')
const old = props.transaction
const now = today(session.user!.timezone)

const form = useEntry(old, { date: old?.date ?? now })
const values = form.values
let saved = JSON.stringify(values)
const label = computed(() => values.type.toLowerCase())

const { errors, message, busy, submit } = useForm(values, { ...form.rules, date: (date) => (isDate(date) ? '' : 'Choose a date.') }, save)
const details = (): TransactionDetails => ({ ...form.details(), date: values.date })

const repeat = ref(false)
/** The next time, if this is repeated every month. */
const next = computed(() => (isDate(values.date) ? nextMonthly(values.date, now) : ''))

/**
 * One key for this entry, until it is saved. If the answer gets lost, we do not know whether the ledger
 * recorded it. With the same key, trying again is safe: the ledger records it only once.
 */
let key = crypto.randomUUID()
const done = ref('')

async function save(button: string) {
  done.value = ''
  const entry = details()
  try {
    await (old ? replaceTransaction(old.id, entry) : createTransaction(entry, key))
  } catch (error) {
    throw explain(error)
  }
  if (!old && repeat.value) {
    try {
      await createRule({ ...form.details(), frequency: 'MONTHLY', startDate: next.value, endDate: null })
    } catch (error) {
      if (!(error instanceof ApiError)) throw error
      void ledger.changed()
      startAgain(entry)
      throw new ApiError(error.status, `Saved, but only once: the repetition could not be saved. You can add it on the page Recurring.`)
    }
  }
  void ledger.changed()
  if (button !== 'another') {
    emit('close')
    return
  }
  startAgain(entry)
  await nextTick()
  fields.value?.focus()
}

function startAgain(entry: TransactionDetails) {
  done.value = `Saved: ${entry.description || label.value}, ${rupiah(entry.amount)}`
  key = crypto.randomUUID()
  Object.assign(values, { amount: '', categoryId: '', description: '' })
  saved = JSON.stringify(values)
  repeat.value = false
}

function explain(error: unknown): unknown {
  if (!(error instanceof ApiError)) return error
  if (error.status === 0 || error.status >= 500) return new ApiError(error.status, `${error.message} Your entry is still here, and trying again will not record it twice.`)
  if (error.status === 409 && !old) {
    void ledger.changed()
    return new ApiError(409, 'Your first try was saved after all, without your last changes. Close this window and change it in the list.')
  }
  return error
}

/** What the account has after this. Null as long as there is no amount. */
const after = computed(() => {
  const account = ledger.account(values.accountId)
  if (!account || !toSen(values.amount)) return null
  const own = new Set([account.id])
  const balance = account.balance - (old ? effect(old, own) : 0) + effect(details(), own)
  return `${account.name} after this: ${rupiah(balance)}`
})

const budgets = ref<Budget[]>([])
watch(
  [() => monthOf(values.date), () => ledger.changes],
  async ([month, changes], [, before]) => {
    let outdated = false
    onWatcherCleanup(() => (outdated = true))
    // After "Save and add another", budget-service needs a moment to hear about the last entry.
    if (before !== undefined && changes !== before) await new Promise((resolve) => setTimeout(resolve, 1000))
    if (outdated || !month) return
    const found = await listBudgets(month).catch(() => []) // the form works without limits
    if (!outdated) budgets.value = found
  },
  { immediate: true },
)
/** How much of the limit is used after this, if the category has one. */
const limit = computed(() => {
  const budget = values.type === 'EXPENSE' && budgets.value.find((b) => b.categoryId === values.categoryId)
  if (!budget || !toSen(values.amount)) return null
  const counted = old?.categoryId === budget.categoryId && monthOf(old.date) === monthOf(values.date) ? old.amount : 0
  const spent = budget.spent - counted + toSen(values.amount)
  const percent = Math.floor((spent / budget.limit) * 100)
  const left = budget.limit - spent
  return { percent, text: `${percent}% of your limit. ${left < 0 ? `${rupiah(-left)} over it` : `${rupiah(left)} left`} after this.` }
})

const asking = ref<'' | 'discard' | 'delete'>('')
function close(forced: boolean) {
  if (!forced && JSON.stringify(values) !== saved) asking.value = 'discard'
  else emit('close')
}

const deleting = ref(false)
const deleteProblem = ref('')
async function remove() {
  if (deleting.value) return
  deleting.value = true
  deleteProblem.value = ''
  try {
    await deleteTransaction(old!.id)
  } catch (error) {
    // If it is gone already, that is what the user wanted.
    if (!(error instanceof ApiError)) throw error
    if (error.status !== 404) {
      deleteProblem.value = error.message
      return
    }
  } finally {
    deleting.value = false
  }
  void ledger.changed()
  emit('close')
}
</script>

<template>
  <ModalDialog side :title="old ? 'Change transaction' : 'New transaction'" @close="close">
    <form novalidate @submit.prevent="submit">
      <EntryFields ref="fields" :form :errors :text="limit?.text ?? after" :percent="limit?.percent" />
      <div class="two">
        <FormField v-model="values.date" label="Date" name="date" type="date" min="1970-01-01" max="2100-12-31" :icon="Calendar" :error="errors.date" @input="errors.date = ''" />
        <FormField v-model="values.description" label="Description" name="description" placeholder="Optional" maxlength="500" autocomplete="off" :icon="Pencil" :error="errors.description" @input="errors.description = ''" />
      </div>

      <label v-if="!old" class="repeat"><span><strong>Repeat every month</strong><span v-if="repeat && next">Next on {{ shortDate(next) }}</span></span><input v-model="repeat" type="checkbox" role="switch" /></label>

      <div class="end">
        <ErrorMessage :message />
        <p role="status">{{ done }}</p>
        <div class="buttons">
          <BaseButton type="submit" value="close" :busy>{{ busy ? 'Saving…' : message ? 'Try again' : old ? 'Save changes' : `Save ${label}` }}</BaseButton>
          <BaseButton v-if="old" kind="secondary" class="delete" @click="asking = 'delete'">Delete</BaseButton>
          <BaseButton v-else kind="secondary" type="submit" value="another" :busy>Save and add another</BaseButton>
        </div>
      </div>
    </form>

    <ConfirmDialog v-if="asking === 'discard'" title="Close without saving?" text="What you entered will be lost." yes="Close without saving" no="Keep editing" @no="asking = ''" @yes="emit('close')" />
    <ConfirmDialog
      v-if="asking === 'delete'"
      title="Delete this transaction?"
      text="Your balances will be as if it had never happened. You cannot undo this."
      :yes="deleting ? 'Deleting…' : 'Delete'"
      no="Keep it"
      :busy="deleting"
      :problem="deleteProblem"
      @no="asking = ''"
      @yes="remove"
    />
  </ModalDialog>
</template>

<style scoped>
form {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 12px;
}
.two {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.repeat {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: 44px;
  cursor: pointer;
}
.repeat strong {
  font-weight: 600;
}
.repeat span span {
  margin-left: 10px;
  font-size: 0.8125rem;
  color: var(--ink-3);
}
.repeat input {
  position: relative;
  width: 44px;
  height: 24px;
  margin: 0;
  border-radius: 12px;
  background: var(--line);
  appearance: none;
  cursor: pointer;
  transition: background-color 150ms;
}
.repeat input::before {
  position: absolute;
  top: 3px;
  left: 3px;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: #fff;
  content: '';
  transition: translate 150ms var(--ease-out);
}
.repeat input:checked {
  background: #17705a;
}
.repeat input:checked::before {
  translate: 20px;
}
.end {
  display: grid;
  gap: 12px;
  margin-top: auto;
  padding-top: 8px;
}
.end p {
  font-weight: 600;
  color: var(--accent);
}
.buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}
.buttons > * {
  flex: 1 1 auto;
  min-height: 48px;
}
.delete {
  flex-grow: 0;
  color: var(--bad);
}
@media (width < 480px) {
  .two {
    grid-template-columns: 1fr;
  }
}
</style>
