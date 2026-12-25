import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'

import * as api from '@/api/ledger'
import { useSession } from '@/stores/session'

export const isDebt = (type: api.AccountType) => type === 'CREDIT_CARD' || type === 'LOAN'

const TRIES = 30 // one per second
const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))

/** The accounts and categories. Many pages need them, so they are loaded once and kept here. */
export const useLedger = defineStore('ledger', () => {
  const session = useSession()
  const accounts = ref<api.Account[]>([])
  const categories = ref<api.Category[]>([])
  const state = ref<'loading' | 'ready' | 'failed'>('loading')
  /** The user registered a moment ago, and the ledger does not know them yet. */
  const preparing = ref(false)
  /** Goes up whenever something was saved. Pages watch it to load their transactions again. */
  const changes = ref(0)

  const open = computed(() => accounts.value.filter((account) => !account.archived))
  const netWorth = computed(() => sum(accounts.value))
  const have = computed(() => sum(accounts.value.filter((account) => !isDebt(account.type))))
  const owe = computed(() => 0 - sum(accounts.value.filter((account) => isDebt(account.type))))

  /** Loads everything for the user who is logged in now. */
  async function load() {
    const id = session.user?.id
    // While we wait, the user may log out, and someone else may log in. They must not see this answer.
    const outdated = () => session.user?.id !== id
    state.value = 'loading'
    try {
      for (let i = 0; i < TRIES; i++) {
        const [newAccounts, newCategories] = await Promise.all([api.listAccounts(), api.listCategories()])
        if (outdated()) return
        accounts.value = newAccounts
        categories.value = newCategories
        // Everybody has categories. None means that the ledger has not heard of this new user yet:
        // the event from user-service is still on its way through Solace.
        preparing.value = newCategories.length === 0
        if (!preparing.value) {
          state.value = 'ready'
          return
        }
        await wait(1000)
        if (outdated()) return
      }
      state.value = 'failed'
    } catch {
      if (!outdated()) state.value = 'failed'
    }
  }

  /** After something was saved: the balances are different now. */
  async function changed() {
    changes.value++
    await load()
  }

  /** One account is different, but no money moved: nothing has to be loaded again. */
  function put(account: api.Account) {
    accounts.value = accounts.value.map((old) => (old.id === account.id ? account : old))
  }

  watch(
    () => session.user?.id,
    (id) => {
      accounts.value = []
      categories.value = []
      preparing.value = false
      if (id) void load()
    },
    { immediate: true, flush: 'sync' }, // before a page can show something of the previous user
  )

  const account = (id: string | null | undefined) => accounts.value.find((a) => a.id === id)
  const category = (id: string | null | undefined) => categories.value.find((c) => c.id === id)

  return { accounts, categories, open, state, preparing, changes, netWorth, have, owe, load, changed, put, account, category }
})

const sum = (accounts: api.Account[]) => accounts.reduce((total, account) => total + account.balance, 0)
