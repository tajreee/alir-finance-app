<script setup lang="ts">
import { useTemplateRef } from 'vue'

import AmountInput from '@/components/AmountInput.vue'
import FormField from '@/components/FormField.vue'
import LookBadge from '@/components/LookBadge.vue'
import NotePaper from '@/components/NotePaper.vue'
import type { Entry } from '@/entry-form'
import { ACCOUNT_TYPES, categoryLook } from '@/looks'
import { rupiah } from '@/money'
import { useLedger } from '@/stores/ledger'

/** `text` is below the amount, and `percent` fills the bar above it. */
defineProps<{ form: Entry; errors: Record<string, string>; text?: string | null; percent?: number | null }>()

const TYPES = [
  { value: 'EXPENSE', label: 'Expense' },
  { value: 'INCOME', label: 'Income' },
  { value: 'TRANSFER', label: 'Transfer' },
]
const ledger = useLedger()
const amount = useTemplateRef('amount')
defineExpose({ focus: () => amount.value?.$el.focus() })
</script>

<!-- What a transaction and a recurring rule have in common: type, amount, category and accounts. -->
<template>
  <fieldset class="types">
    <legend class="visually-hidden">Type</legend>
    <label v-for="type in TYPES" :key="type.value"><input v-model="form.values.type" type="radio" name="type" class="visually-hidden" :value="type.value" @change="errors.categoryId = ''" />{{ type.label }}</label>
  </fieldset>

  <NotePaper class="note" :class="{ invalid: errors.amount }" :color="form.look.value.color">
    <span class="category"><span class="icon"><component :is="form.look.value.icon" :size="20" aria-hidden="true" /></span>{{ form.transfer.value ? 'Transfer' : (form.category.value?.name ?? 'No category yet') }}</span>
    <label class="visually-hidden" for="amount">Amount in rupiah</label>
    <span class="amount"><span aria-hidden="true">Rp</span><AmountInput id="amount" ref="amount" v-model="form.values.amount" name="amount" placeholder="0" autofocus :class="{ long: form.values.amount.length > 11 }" :aria-invalid="!!errors.amount" aria-describedby="amount-text" @input="errors.amount = ''" /></span>
    <span v-if="percent != null && !errors.amount" class="limit" aria-hidden="true"><i :style="{ width: `${Math.min(100, percent)}%` }" /></span>
    <span id="amount-text" class="text">{{ errors.amount || text }}</span>
  </NotePaper>

  <fieldset v-if="!form.transfer.value" class="categories" role="radiogroup" :aria-invalid="!!errors.categoryId" aria-describedby="category-error">
    <legend>Category</legend>
    <span v-if="errors.categoryId" id="category-error" class="error">{{ errors.categoryId }}</span>
    <label v-for="item in form.categories.value" :key="item.id">
      <input v-model="form.values.categoryId" type="radio" name="category" class="visually-hidden" :value="item.id" @change="errors.categoryId = ''" />
      <LookBadge :look="categoryLook(item)" :size="38" /><span>{{ item.name }}</span>
    </label>
  </fieldset>

  <FormField v-model="form.values.accountId" :label="form.transfer.value ? 'From' : form.values.type === 'INCOME' ? 'Paid into' : 'Paid from'" name="accountId" type="select" :icon="ACCOUNT_TYPES[ledger.account(form.values.accountId)?.type ?? 'BANK'].icon" :error="errors.accountId" @change="errors.accountId = ''">
    <option v-for="account in form.accounts.value" :key="account.id" :value="account.id">{{ account.name }} ({{ rupiah(account.balance) }})</option>
  </FormField>
  <FormField v-if="form.transfer.value" v-model="form.values.toAccountId" label="To" name="toAccountId" type="select" :icon="ACCOUNT_TYPES[ledger.account(form.values.toAccountId)?.type ?? 'BANK'].icon" :error="errors.toAccountId" @change="errors.toAccountId = ''">
    <option value="" disabled>Choose an account</option>
    <option v-for="account in form.accounts.value" :key="account.id" :value="account.id">{{ account.name }} ({{ rupiah(account.balance) }})</option>
  </FormField>
</template>

<style scoped>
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
</style>
