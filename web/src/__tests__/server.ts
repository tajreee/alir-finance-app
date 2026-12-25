import { vi } from 'vitest'

import type { Account, Category, Transaction } from '@/api/ledger'

interface Answer {
  status?: number
  body?: unknown
  headers?: Record<string, string>
}
type Answers = Record<string, Answer | Answer[] | (() => never)>

export const ANA = { id: '1', email: 'ana@example.com', displayName: 'Ana', currency: 'IDR', timezone: 'Asia/Jakarta', createdAt: '2026-12-25T00:00:00Z' }
export const token = (value = 'token-1', expiresIn = 900) => ({ body: { accessToken: value, tokenType: 'Bearer', expiresIn } })

/**
 * Replaces the network. The key is "METHOD /path". A list gives one answer after the other, and the
 * last one again and again. Returns all calls. A request that no test expects fails.
 */
export function server(answers: Answers) {
  const calls: { name: string; authorization: string | null; key?: string; body: unknown }[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit) => {
    const name = `${init.method} ${url.replace('/api/v1', '')}`
    const headers = new Headers(init.headers)
    calls.push({ name, authorization: headers.get('Authorization'), key: headers.get('Idempotency-Key') ?? undefined, body: init.body ? JSON.parse(init.body as string) : undefined })
    const found = answers[name]
    if (!found) throw new Error(`unexpected request: ${name}`)
    if (typeof found === 'function') return found()
    const answer = Array.isArray(found) ? (found.length > 1 ? found.shift()! : found[0]!) : found
    return new Response(answer.body === undefined ? null : JSON.stringify(answer.body), { status: answer.status ?? 200, headers: answer.headers })
  })
  return calls
}

export const noAnswer = () => {
  throw new TypeError('Failed to fetch')
}

const account = { currency: 'IDR', openingBalance: 0, archived: false, savings: false, createdAt: '2026-12-01T00:00:00Z' }
export const ACCOUNTS: Account[] = [
  { ...account, id: 'bca', name: 'BCA', type: 'BANK', balance: 10_000_000 },
  { ...account, id: 'old', name: 'Old wallet', type: 'E_WALLET', balance: 100_000, archived: true },
  { ...account, id: 'card', name: 'Card', type: 'CREDIT_CARD', balance: -3_000_000 },
]
export const CATEGORIES: Category[] = [
  { id: 'salary', name: 'Salary', kind: 'INCOME', icon: 'WORK', archived: false },
  { id: 'food', name: 'Food', kind: 'EXPENSE', icon: 'FOOD', archived: false },
  { id: 'pets', name: 'Pets', kind: 'EXPENSE', icon: 'LABEL', archived: true },
]
export const transaction = (values: Partial<Transaction> = {}): Transaction => ({
  id: 'lunch',
  type: 'EXPENSE',
  accountId: 'bca',
  toAccountId: null,
  categoryId: 'food',
  amount: 5_000_000,
  currency: 'IDR',
  date: '2026-12-25',
  description: 'Lunch',
  createdAt: '2026-12-25T05:00:00Z',
  ...values,
})
