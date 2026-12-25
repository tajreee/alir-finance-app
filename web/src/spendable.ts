import { computed, ref } from 'vue'

import { ApiError } from '@/api/client'
import { updateAccount } from '@/api/ledger'
import { isDebt, useLedger } from '@/stores/ledger'

/** The accounts whose money is there to be spent: not debts and not savings. */
export function useSpendable() {
  const ledger = useLedger()
  const choices = computed(() => ledger.open.filter((account) => !isDebt(account.type)))
  const spendable = computed(() => choices.value.filter((account) => !account.savings))
  const problem = ref('')

  /** For a checkbox: ticked means that the money of this account counts. */
  async function count(id: string, box: HTMLInputElement) {
    problem.value = ''
    const savings = !box.checked
    box.disabled = true // one change at a time, or an old answer could win
    try {
      ledger.put(await updateAccount(id, { savings }))
    } catch (error) {
      box.checked = savings // nothing was saved
      if (!(error instanceof ApiError)) throw error
      problem.value = error.message
    } finally {
      box.disabled = false
    }
  }
  return { choices, spendable, count, problem }
}
