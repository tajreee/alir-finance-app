import { request } from '@/api/client'
import type { components } from '@/api/ledger-service'
import type { components as reports } from '@/api/report-service'
import { lastDay } from '@/dates'

type Schemas = components['schemas']
export type Account = Schemas['Account']
export type AccountType = Schemas['AccountType']
export type Category = Schemas['Category']
export type Transaction = Schemas['Transaction']
export type TransactionDetails = Schemas['TransactionDetails']
export type NetWorth = reports['schemas']['NetWorth']

const PAGE = 100 // the most that the ledger sends at once

export const listAccounts = () => request<Account[]>('GET', '/accounts')
export const listCategories = () => request<Category[]>('GET', '/categories')
export const createAccount = (body: { name: string; type: AccountType; openingBalance: number }) => request<Account>('POST', '/accounts', { body })
export const updateAccount = (id: string, body: { name?: string; archived?: boolean }) => request<Account>('PATCH', `/accounts/${id}`, { body })
export const createTransaction = (body: TransactionDetails, idempotencyKey: string) => request<Transaction>('POST', '/transactions', { body, idempotencyKey })
export const replaceTransaction = (id: string, body: TransactionDetails) => request<Transaction>('PUT', `/transactions/${id}`, { body })
export const deleteTransaction = (id: string) => request<void>('DELETE', `/transactions/${id}`)
export const netWorth = (from: string, to: string) => request<NetWorth[]>('GET', `/reports/net-worth?from=${from}&to=${to}`)

/** All transactions of a month, newest first. */
export async function listTransactions(month: string): Promise<Transaction[]> {
  // By id, because a transaction that is added in the meantime moves the others to the next page.
  const found = new Map<string, Transaction>()
  for (let page = 0; ; page++) {
    const { items, total } = await request<Schemas['TransactionPage']>('GET', `/transactions?from=${month}-01&to=${lastDay(month)}&page=${page}&size=${PAGE}`)
    for (const item of items) found.set(item.id, item)
    if (items.length < PAGE || (page + 1) * PAGE >= total) return [...found.values()]
  }
}
