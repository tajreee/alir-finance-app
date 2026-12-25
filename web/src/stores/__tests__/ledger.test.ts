import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { effectScope, ref } from 'vue'

import { ACCOUNTS, ANA, CATEGORIES, server, token, transaction } from '@/__tests__/server'
import { forgetToken } from '@/api/client'
import { listTransactions } from '@/api/ledger'
import { useTransactions } from '@/month'
import { useLedger } from '@/stores/ledger'
import { useSession } from '@/stores/session'

const refresh = { 'POST /auth/refresh': token() }
beforeEach(() => {
  forgetToken()
  setActivePinia(createPinia())
})
afterEach(() => vi.useRealTimers())

it('adds up what the user has and owes, including archived accounts', async () => {
  server({ ...refresh, 'GET /accounts': { body: ACCOUNTS }, 'GET /categories': { body: CATEGORIES } })
  useSession().user = ANA
  const ledger = useLedger()
  await flushPromises()
  expect(ledger).toMatchObject({ state: 'ready', have: 10_100_000, owe: 3_000_000, netWorth: 7_100_000 })
  expect(ledger.open.map((account) => account.name)).toEqual(['BCA', 'Card'])
})

it('waits until the ledger knows a new user', async () => {
  vi.useFakeTimers()
  server({ ...refresh, 'GET /accounts': { body: [] }, 'GET /categories': [{ body: [] }, { body: [] }, { body: CATEGORIES }] })
  useSession().user = ANA
  const ledger = useLedger()
  await vi.advanceTimersByTimeAsync(1500)
  expect(ledger.state).toBe('loading')
  await vi.advanceTimersByTimeAsync(1000)
  expect(ledger.state).toBe('ready')
})

it('forgets everything after a logout, also an answer that comes too late', async () => {
  let answer = (_: Response) => {}
  server({ ...refresh, 'GET /accounts': { body: ACCOUNTS }, 'GET /categories': { body: CATEGORIES } })
  const session = useSession()
  session.user = ANA
  const ledger = useLedger()
  await flushPromises()

  vi.stubGlobal('fetch', () => new Promise<Response>((resolve) => (answer = resolve)))
  void ledger.load()
  await flushPromises()
  session.user = null
  expect([ledger.accounts, ledger.categories]).toEqual([[], []])
  answer(new Response(JSON.stringify(ACCOUNTS)))
  await flushPromises()
  expect(ledger.accounts).toEqual([])
})

it('collects all pages of a month', async () => {
  const all = Array.from({ length: 130 }, (_, i) => transaction({ id: String(i) }))
  const page = (number: number) => `GET /transactions?from=2026-02-01&to=2026-02-28&page=${number}&size=100`
  // One was added between the two requests, so number 99 comes twice.
  server({ ...refresh, [page(0)]: { body: { items: all.slice(0, 100), total: 130 } }, [page(1)]: { body: { items: all.slice(99), total: 131 } } })
  expect((await listTransactions('2026-02')).map((t) => t.id)).toEqual(all.map((t) => t.id))
})

it('ignores the answer for a month that is no longer shown', async () => {
  const answers = new Map<string, (r: Response) => void>()
  vi.stubGlobal('fetch', (url: string) => (url.includes('/auth/') ? Promise.resolve(new Response(JSON.stringify(token().body))) : new Promise<Response>((resolve) => answers.set(url.match(/from=(\d+-\d+)/)![1]!, resolve))))
  const month = ref('2026-11')
  const page = effectScope().run(() => useTransactions(month))!
  await flushPromises()
  month.value = '2026-12'
  await flushPromises()
  const reply = (id: string) => new Response(JSON.stringify({ items: [transaction({ id })], total: 1 }))
  answers.get('2026-12')!(reply('december'))
  await flushPromises()
  answers.get('2026-11')!(reply('november'))
  await flushPromises()
  expect(page.transactions.value.map((t) => t.id)).toEqual(['december'])
})
