<script setup lang="ts">
import { computed, reactive, ref } from 'vue'

import { ApiError } from '@/api/client'
import { type Account, type AccountType, createAccount, updateAccount } from '@/api/ledger'
import AccountNote from '@/components/AccountNote.vue'
import BaseButton from '@/components/BaseButton.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'
import FormField from '@/components/FormField.vue'
import { required, useForm } from '@/form'
import { ACCOUNT_TYPES, accountColor } from '@/looks'
import { toSen } from '@/money'
import { isDebt, useLedger } from '@/stores/ledger'

/** Without an account, it adds a new one. */
const props = defineProps<{ account?: Account }>()
const emit = defineEmits<{ saved: [] }>()

const ledger = useLedger()
const values = reactive({ name: props.account?.name ?? '', type: (props.account?.type ?? 'BANK') as string, openingBalance: '' })
const type = computed(() => values.type as AccountType)
const debt = computed(() => isDebt(type.value))
const ticked = ref(props.account?.savings ?? false)
const savings = computed(() => ticked.value && !debt.value)
/** The ledger stores money that is owed as a negative number. Nobody should have to know that. */
const balance = computed(() => props.account?.balance ?? (debt.value ? 0 - toSen(values.openingBalance) : toSen(values.openingBalance)))

// The new account goes to the end of the list, so the preview has the colour that it will get.
const color = computed(() => {
  const account = props.account ?? ({ id: '', type: type.value } as Account)
  return accountColor(account, props.account ? ledger.accounts : [...ledger.accounts, account])
})

const { errors, message, busy, submit } = useForm(values, { name: required('Enter a name.'), type: () => '', openingBalance: () => '' }, async (button) => {
  const name = values.name.trim()
  if (props.account) {
    await updateAccount(props.account.id, button === 'archive' ? { archived: !props.account.archived } : { name, savings: savings.value })
  } else {
    try {
      await createAccount({ name, type: type.value, openingBalance: balance.value, savings: savings.value })
    } catch (error) {
      if (!(error instanceof ApiError) || error.status !== 0) throw error
      void ledger.changed()
      throw new ApiError(0, 'The server did not answer. Look at your accounts before you try again: it may have been added.')
    }
  }
  void ledger.changed()
  emit('saved')
})
</script>

<template>
  <form novalidate @submit.prevent="submit">
    <AccountNote class="preview" :name="values.name || 'Your account'" :type :balance :color :savings aria-hidden="true" />
    <FormField v-model="values.name" label="Name" name="name" :placeholder="account ? undefined : 'For example BCA'" maxlength="100" autocomplete="off" autofocus :error="errors.name" @input="errors.name = ''" />
    <template v-if="!account">
      <FormField v-model="values.type" label="Type" name="accountType" type="select" :error="errors.type">
        <option v-for="(item, value) in ACCOUNT_TYPES" :key="value" :value>{{ item.label }}</option>
      </FormField>
      <FormField v-model="values.openingBalance" :label="debt ? 'How much do you owe now?' : 'How much is in it now?'" name="openingBalance" type="amount" placeholder="0" hint="You cannot change this later. Only transactions change it." :error="errors.openingBalance" @input="errors.openingBalance = ''" />
    </template>
    <label v-if="!debt" class="savings"><input v-model="ticked" type="checkbox" name="savings" /><span><strong>These are savings</strong>They count in your net worth, but not in “Available to spend”.</span></label>
    <p v-if="account">{{ account.archived ? 'This account is archived. You cannot choose it for new transactions.' : 'If you do not use it any more, archive it. Its transactions stay, and its money still counts in your net worth.' }}</p>
    <ErrorMessage :message />
    <div class="buttons">
      <BaseButton type="submit" value="save" :busy>{{ busy ? 'Saving…' : account ? 'Save' : 'Add account' }}</BaseButton>
      <BaseButton v-if="account" kind="secondary" type="submit" value="archive" :busy>{{ account.archived ? 'Use it again' : 'Archive' }}</BaseButton>
    </div>
  </form>
</template>

<style scoped>
form {
  display: grid;
  gap: 12px;
}
.preview {
  min-height: 168px;
  margin-bottom: 8px;
}
p {
  font-size: 0.8125rem;
  color: var(--ink-2);
}
.savings {
  display: flex;
  gap: 12px;
  padding-block: 6px;
  font-size: 0.8125rem;
  color: var(--ink-2);
  cursor: pointer;
}
.savings input {
  flex: none;
  width: 18px;
  height: 18px;
  margin: 1px 0 0;
  accent-color: #17705a;
}
.savings strong {
  display: block;
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--ink);
}
.buttons {
  display: flex;
  gap: 12px;
}
.buttons > * {
  flex: 1;
  min-height: 48px;
}
</style>
