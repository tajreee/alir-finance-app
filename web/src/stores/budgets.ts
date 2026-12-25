import { defineStore } from 'pinia'
import { onWatcherCleanup, type Ref, ref, watch } from 'vue'

import * as api from '@/api/budgets'
import type { Transaction } from '@/api/ledger'
import { spentPerCategory } from '@/overview'
import { useLedger } from '@/stores/ledger'
import { useSession } from '@/stores/session'

const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))

/** The alerts that the user has not confirmed yet. The menu shows how many there are. */
export const useAlerts = defineStore('alerts', () => {
  const session = useSession()
  const ledger = useLedger()
  const unread = ref<api.Alert[]>([])
  /** Goes up when a limit was changed, which can cause an alert too. */
  const limits = ref(0)

  watch(
    [() => session.user?.id, () => ledger.changes, limits],
    async ([id], [before]) => {
      if (id !== before) unread.value = []
      if (!id) return
      let outdated = false
      onWatcherCleanup(() => (outdated = true))
      // budget-service hears about a transaction through Solace a moment later. So ask twice.
      for (const pause of id === before ? [500, 2500] : [0]) {
        await wait(pause)
        if (outdated) return
        const found = await api.listUnreadAlerts().catch(() => null) // the next change asks again
        if (outdated) return
        if (found) unread.value = found
      }
    },
    { immediate: true, flush: 'sync' },
  )

  /** Throws if it could not be saved. */
  async function confirm(alert: api.Alert) {
    await api.readAlert(alert.id)
    unread.value = unread.value.filter((other) => other.id !== alert.id)
  }

  return { unread, limits, confirm }
})

const TRIES = 5

/**
 * The budgets of a month. budget-service counts what was spent by itself, from the events of the ledger.
 * So right after a payment it can be a moment behind. As long as its numbers are not the same as in the
 * given transactions, this asks again.
 */
export function useBudgets(month: Ref<string>, transactions: Ref<Transaction[]>, loaded: Ref<string>) {
  const alerts = useAlerts()
  const budgets = ref<api.Budget[]>([])
  const state = ref<'loading' | 'ready' | 'failed'>('loading')
  const again = ref(0)
  let shown = ''

  watch(
    [month, transactions, loaded, () => alerts.limits, again],
    async ([wanted, items, itemsState]) => {
      let outdated = false
      onWatcherCleanup(() => (outdated = true))
      if (wanted !== shown) {
        budgets.value = []
        state.value = 'loading'
      }
      if (itemsState === 'loading') return
      const spent = spentPerCategory(items.filter((t) => t.date.startsWith(wanted)))
      for (let i = 0; i < TRIES; i++) {
        try {
          const found = await api.listBudgets(wanted)
          if (outdated) return
          budgets.value = found
          shown = wanted
          state.value = 'ready'
          if (itemsState === 'failed' || found.every((budget) => budget.spent === (spent.get(budget.categoryId) ?? 0))) return
        } catch {
          if (!outdated) state.value = 'failed'
          return
        }
        await wait(700)
        if (outdated) return
      }
    },
    { immediate: true },
  )

  return { budgets, state, retry: () => again.value++ }
}
