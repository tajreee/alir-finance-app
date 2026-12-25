<script setup lang="ts">
import { Calendar, Pencil } from '@lucide/vue'
import { computed, nextTick, onWatcherCleanup, reactive, ref, useTemplateRef, watch } from 'vue'

import { type Budget, listBudgets } from '@/api/budgets'
import { ApiError } from '@/api/client'
import { type Category, createTransaction, deleteTransaction, replaceTransaction, type Transaction, type TransactionDetails } from '@/api/ledger'
import AmountInput from '@/components/AmountInput.vue'
import BaseButton from '@/components/BaseButton.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import FormField from '@/components/FormField.vue'
import LookBadge from '@/components/LookBadge.vue'
import ModalDialog from '@/components/ModalDialog.vue'
import NotePaper from '@/components/NotePaper.vue'
import { monthOf, today } from '@/dates'
import { required, useForm } from '@/form'
import { ACCOUNT_TYPES, categoryLook, TRANSFER } from '@/looks'
import { rupiah, toSen, toText } from '@/money'
import { effect } from '@/overview'
import { useLedger } from '@/stores/ledger'
import { useSession } from '@/stores/session'

/** Without a transaction, it records a new one. */
const props = defineProps<{ transaction?: Transaction }>()
const emit = defineEmits<{ close: [] }>()

const TYPES = [
  { value: 'EXPENSE', label: 'Expense' },
  { value: 'INCOME', label: 'Income' },
  { value: 'TRANSFER', label: 'Transfer' },
] as const

const ledger = useLedger()
const session = useSession()
const amount = useTemplateRef('amount')
const old = props.transaction

const values = reactive({
  type: (old?.type ?? 'EXPENSE') as string,
  amount: old ? toText(old.amount) : '',
  categoryId: old?.categoryId ?? '',
  accountId: old?.accountId ?? ledger.open[0]?.id ?? '',
  toAccountId: old?.toAccountId ?? '',
  date: old?.date ?? today(session.user!.timezone),
  description: old?.description ?? '',
})
let saved = JSON.stringify(values)
const label = computed(() => TYPES.find((type) => type.value === values.type)!.label.toLowerCase())
const transfer = computed(() => values.type === 'TRANSFER')

// Archived ones cannot be chosen any more, unless this transaction has them already.
const accounts = computed(() => ledger.accounts.filter((a) => !a.archived || a.id === old?.accountId || a.id === old?.toAccountId))
const categories = computed(() => {
  const all = ledger.categories.filter((c) => c.kind === values.type && (!c.archived || c.id === old?.categoryId))
  const last = (category: Category) => Number(category.name.startsWith('Other'))
  return all.sort((a, b) => last(a) - last(b))
})
const category = computed(() => categories.value.find((c) => c.id === values.categoryId))
const look = computed(() => (transfer.value ? TRANSFER : categoryLook(category.value)))

const { errors, message, busy, submit } = useForm(
  values,
  {
    type: () => '',
    amount: (text) => (toSen(text) > 0 ? '' : 'Enter an amount above Rp 0.'),
    categoryId: () => (transfer.value || category.value ? '' : 'Choose a category.'),
    accountId: required('Choose an account.'),
    toAccountId: (id) => (!transfer.value ? '' : !id ? 'Choose an account.' : id === values.accountId ? 'Choose a different account.' : ''),
    date: (date) => (/^(19[7-9]\d|20\d\d|2100)-/.test(date) ? '' : 'Choose a date.'),
    description: () => '',
  },
  save,
)

const details = (): TransactionDetails => ({
  type: values.type as TransactionDetails['type'],
  accountId: values.accountId,
  toAccountId: transfer.value ? values.toAccountId : null,
  categoryId: transfer.value ? null : values.categoryId,
  amount: toSen(values.amount),
  date: values.date,
  description: values.description.trim(),
})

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
  void ledger.changed()
  if (button !== 'another') {
    emit('close')
    return
  }
  done.value = `Saved: ${entry.description || label.value}, ${rupiah(entry.amount)}`
  key = crypto.randomUUID()
  Object.assign(values, { amount: '', categoryId: '', description: '' })
  saved = JSON.stringify(values)
  await nextTick()
  amount.value?.$el.focus()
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
      <fieldset class="types">
        <legend class="visually-hidden">Type</legend>
        <label v-for="type in TYPES" :key="type.value"><input v-model="values.type" type="radio" name="type" class="visually-hidden" :value="type.value" @change="errors.categoryId = ''" />{{ type.label }}</label>
      </fieldset>

      <NotePaper class="note" :class="{ invalid: errors.amount }" :color="look.color">
        <span class="category"><span class="icon"><component :is="look.icon" :size="20" aria-hidden="true" /></span>{{ transfer ? 'Transfer' : (category?.name ?? 'No category yet') }}</span>
        <label class="visually-hidden" for="amount">Amount in rupiah</label>
        <span class="amount"><span aria-hidden="true">Rp</span><AmountInput id="amount" ref="amount" v-model="values.amount" name="amount" placeholder="0" autofocus :class="{ long: values.amount.length > 11 }" :aria-invalid="!!errors.amount" aria-describedby="amount-text" @input="errors.amount = ''" /></span>
        <span v-if="limit && !errors.amount" class="limit" aria-hidden="true"><i :style="{ width: `${Math.min(100, limit.percent)}%` }" /></span>
        <span id="amount-text" class="text">{{ errors.amount || limit?.text || after }}</span>
      </NotePaper>

      <fieldset v-if="!transfer" class="categories" role="radiogroup" :aria-invalid="!!errors.categoryId" aria-describedby="category-error">
        <legend>Category</legend>
        <span v-if="errors.categoryId" id="category-error" class="error">{{ errors.categoryId }}</span>
        <label v-for="item in categories" :key="item.id">
          <input v-model="values.categoryId" type="radio" name="category" class="visually-hidden" :value="item.id" @change="errors.categoryId = ''" />
          <LookBadge :look="categoryLook(item)" :size="38" /><span>{{ item.name }}</span>
        </label>
      </fieldset>

      <FormField v-model="values.accountId" :label="transfer ? 'From' : values.type === 'INCOME' ? 'Paid into' : 'Paid from'" name="accountId" type="select" :icon="ACCOUNT_TYPES[ledger.account(values.accountId)?.type ?? 'BANK'].icon" :error="errors.accountId" @change="errors.accountId = ''">
        <option v-for="account in accounts" :key="account.id" :value="account.id">{{ account.name }} ({{ rupiah(account.balance) }})</option>
      </FormField>
      <FormField v-if="transfer" v-model="values.toAccountId" label="To" name="toAccountId" type="select" :icon="ACCOUNT_TYPES[ledger.account(values.toAccountId)?.type ?? 'BANK'].icon" :error="errors.toAccountId" @change="errors.toAccountId = ''">
        <option value="" disabled>Choose an account</option>
        <option v-for="account in accounts" :key="account.id" :value="account.id">{{ account.name }} ({{ rupiah(account.balance) }})</option>
      </FormField>
      <div class="two">
        <FormField v-model="values.date" label="Date" name="date" type="date" min="1970-01-01" max="2100-12-31" :icon="Calendar" :error="errors.date" @input="errors.date = ''" />
        <FormField v-model="values.description" label="Description" name="description" placeholder="Optional" maxlength="500" autocomplete="off" :icon="Pencil" :error="errors.description" @input="errors.description = ''" />
      </div>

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
fieldset {
  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
}
.types {
  display: grid;
  flex: none;
  grid-template-columns: repeat(3, 1fr);
  padding: 4px;
  border-radius: 14px;
  background: light-dark(#eef3f0, #0f1b18);
}
.types label {
  padding-block: 8px;
  border-radius: 11px;
  font-weight: 600;
  text-align: center;
  color: var(--ink-2);
  cursor: pointer;
}
.types label:hover {
  color: var(--ink);
}
.types label:has(:checked) {
  background: var(--raised);
  box-shadow: 0 2px 6px rgb(10 46 40 / 12%);
  color: var(--ink);
}
label:has(:focus-visible) {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}
.note {
  display: flex;
  flex: none;
  flex-direction: column;
  min-height: 196px;
  margin-top: 8px;
  padding: 20px 22px;
  border-radius: 18px;
}
.note:focus-within {
  outline: 2px solid var(--accent);
  outline-offset: 3px;
}
.note.invalid {
  outline: 2.5px solid var(--bad-line);
  outline-offset: 3px;
}
.category {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 1rem;
  font-weight: 600;
}
.icon {
  display: grid;
  place-items: center;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  background: rgb(255 255 255 / 17%);
}
.amount {
  display: flex;
  align-items: baseline;
  gap: 12px;
  margin-block: auto;
  font-size: 1.5rem;
  font-weight: 600;
}
.amount input {
  width: 100%;
  min-width: 0;
  padding: 0;
  border: 0;
  outline: none;
  background: none;
  font-size: 3.125rem;
  line-height: 1.25;
  font-weight: 700;
  letter-spacing: -0.03em;
  caret-color: #fff;
}
.amount input.long {
  font-size: 2.125rem;
}
.amount input::placeholder {
  color: rgb(255 255 255 / 60%);
}
.text {
  min-height: 20px;
  font-size: 0.8125rem;
  line-height: 20px;
  font-weight: 600;
}
.limit {
  height: 6px;
  margin-bottom: 8px;
  border-radius: 3px;
  background: rgb(255 255 255 / 25%);
}
.limit i {
  display: block;
  height: 100%;
  border-radius: 3px;
  background: #fff;
}
.categories {
  position: relative;
  display: grid;
  flex: none;
  grid-template-columns: repeat(auto-fill, minmax(88px, 1fr));
  gap: 6px;
  margin-block: 8px;
}
legend {
  margin-bottom: 8px;
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--ink-2);
}
.error {
  position: absolute;
  top: -26px; /* next to the legend, which is above the box of the fieldset */
  right: 0;
  font-size: 0.8125rem;
  font-weight: 600;
  color: var(--bad);
}
.categories label {
  display: grid;
  justify-items: center;
  align-content: start;
  gap: 5px;
  min-width: 0;
  padding: 8px 2px;
  border-radius: 14px;
  font-size: 0.75rem;
  line-height: 1.35;
  text-align: center;
  overflow-wrap: anywhere;
  color: var(--ink-2);
  cursor: pointer;
}
.categories label:hover {
  background: var(--field);
}
.categories label:has(:checked) {
  background: var(--selected);
  font-weight: 600;
  color: var(--ink);
}
.two {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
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
