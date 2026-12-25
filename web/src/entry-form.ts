import { computed, type ComputedRef, reactive } from 'vue'

import type { Account, Category, Transaction, TransactionDetails } from '@/api/ledger'
import { required, type Rule } from '@/form'
import { categoryLook, type Look, TRANSFER } from '@/looks'
import { toSen, toText } from '@/money'
import { useLedger } from '@/stores/ledger'

type Old = Pick<Transaction, 'type' | 'accountId' | 'toAccountId' | 'categoryId' | 'amount' | 'description'>
type Field = 'type' | 'amount' | 'categoryId' | 'accountId' | 'toAccountId' | 'description'

export interface Entry<More extends string = never> {
  values: Record<Field | More, string>
  rules: Record<Field, Rule>
  transfer: ComputedRef<boolean>
  accounts: ComputedRef<Account[]>
  categories: ComputedRef<Category[]>
  category: ComputedRef<Category | undefined>
  look: ComputedRef<Look>
  /** What the form means, for the ledger. */
  details: () => Omit<TransactionDetails, 'date'>
}

/** The values and rules that a transaction and a recurring rule share. EntryFields shows them. */
export function useEntry<More extends string>(old: Old | undefined, more: Record<More, string>): Entry<More> {
  const ledger = useLedger()
  const values = reactive({
    type: old?.type ?? 'EXPENSE',
    amount: old ? toText(old.amount) : '',
    categoryId: old?.categoryId ?? '',
    accountId: old?.accountId ?? ledger.open[0]?.id ?? '',
    toAccountId: old?.toAccountId ?? '',
    description: old?.description ?? '',
    ...more,
  }) as Record<Field | More, string>
  const transfer = computed(() => values.type === 'TRANSFER')

  // Archived ones cannot be chosen any more, unless this entry has them already.
  const accounts = computed(() => ledger.accounts.filter((a) => !a.archived || a.id === old?.accountId || a.id === old?.toAccountId))
  const categories = computed(() => {
    const last = (category: Category) => Number(category.name.startsWith('Other'))
    return ledger.categories.filter((c) => c.kind === values.type && (!c.archived || c.id === old?.categoryId)).sort((a, b) => last(a) - last(b))
  })
  const category = computed(() => categories.value.find((c) => c.id === values.categoryId))

  return {
    values,
    transfer,
    accounts,
    categories,
    category,
    look: computed(() => (transfer.value ? TRANSFER : categoryLook(category.value))),
    rules: {
      type: () => '',
      amount: (text) => (toSen(text) > 0 ? '' : 'Enter an amount above Rp 0.'),
      categoryId: () => (transfer.value || category.value ? '' : 'Choose a category.'),
      accountId: required('Choose an account.'),
      toAccountId: (id) => (!transfer.value ? '' : !id ? 'Choose an account.' : id === values.accountId ? 'Choose a different account.' : ''),
      description: () => '',
    },
    details: () => ({
      type: values.type as TransactionDetails['type'],
      accountId: values.accountId,
      toAccountId: transfer.value ? values.toAccountId : null,
      categoryId: transfer.value ? null : values.categoryId,
      amount: toSen(values.amount),
      description: values.description.trim(),
    }),
  }
}
