import { computed, ref } from 'vue'

import { read, write } from '@/storage'
import { isDebt, useLedger } from '@/stores/ledger'

const KEY = 'alir.not-to-spend'

// The ledger does not know which accounts are savings, so this browser remembers it. Only ids, no amounts.
const excluded = ref(new Set((read(KEY) ?? '').split(',').filter(Boolean)))

/** The accounts whose money is there to be spent: not debts, and not what the user excluded, such as savings. */
export function useSpendable() {
  const ledger = useLedger()
  const choices = computed(() => ledger.open.filter((account) => !isDebt(account.type)))
  const spendable = computed(() => choices.value.filter((account) => !excluded.value.has(account.id)))

  function count(id: string, on: boolean) {
    const next = new Set(excluded.value)
    if (on) next.delete(id)
    else next.add(id)
    excluded.value = next
    write(KEY, next.size ? [...next].join(',') : null)
  }
  return { choices, spendable, count }
}
