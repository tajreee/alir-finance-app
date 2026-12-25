import { onWatcherCleanup, type Ref, ref, watch } from 'vue'

import { listTransactions, type Transaction } from '@/api/ledger'
import { useLedger } from '@/stores/ledger'

/**
 * The transactions of a month. Loads them again when the month changes or something was saved.
 * With `andLater`, also everything after it.
 */
export function useTransactions(month: Ref<string>, andLater = false) {
  const ledger = useLedger()
  const transactions = ref<Transaction[]>([])
  const state = ref<'loading' | 'ready' | 'failed'>('loading')
  const again = ref(0)
  let shown = ''

  watch(
    [month, () => ledger.changes, again],
    async ([wanted]) => {
      let outdated = false // the answer for November may arrive after the one for December
      onWatcherCleanup(() => (outdated = true))
      if (wanted !== shown) {
        transactions.value = []
        state.value = 'loading'
      }
      try {
        const found = await listTransactions(wanted, andLater)
        if (outdated) return
        transactions.value = found
        shown = wanted
        state.value = 'ready'
      } catch {
        if (!outdated) state.value = 'failed'
      }
    },
    { immediate: true },
  )

  return { transactions, state, retry: () => again.value++ }
}
