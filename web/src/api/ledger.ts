import { request } from '@/api/client'
import type { components } from '@/api/ledger-service'
import type { components as reports } from '@/api/report-service'
import { lastDay } from '@/dates'

type Schemas = components['schemas']
export type Account = Schemas['Account']
export type AccountType = Schemas['AccountType']
export type Category = Schemas['Category']
export type CategoryIcon = Schemas['CategoryIcon']
export type Transaction = Schemas['Transaction']
export type TransactionDetails = Schemas['TransactionDetails']
export type RecurringRule = Schemas['RecurringRule']
export type RuleDetails = Schemas['RuleDetails']
export type CategoryKind = Schemas['CategoryKind']
export type CategoryReport = reports['schemas']['CategoryReport']
export type NetWorth = reports['schemas']['NetWorth']
export type IncomeStatement = reports['schemas']['IncomeStatement']

const PAGE = 100 // the most that the ledger sends at once

export const listAccounts = () => request<Account[]>('GET', '/accounts')
export const listCategories = () => request<Category[]>('GET', '/categories')
export const createAccount = (body: { name: string; type: AccountType; openingBalance: number; savings: boolean }) => request<Account>('POST', '/accounts', { body })
export const updateAccount = (id: string, body: { name?: string; archived?: boolean; savings?: boolean }) => request<Account>('PATCH', `/accounts/${id}`, { body })
export const createTransaction = (body: TransactionDetails, idempotencyKey: string) => request<Transaction>('POST', '/transactions', { body, idempotencyKey })
export const replaceTransaction = (id: string, body: TransactionDetails) => request<Transaction>('PUT', `/transactions/${id}`, { body })
export const deleteTransaction = (id: string) => request<void>('DELETE', `/transactions/${id}`)
export const netWorth = (from: string, to: string) => request<NetWorth[]>('GET', `/reports/net-worth?from=${from}&to=${to}`)

export const incomeStatement = (from: string, to: string) => request<IncomeStatement>('GET', `/reports/income-statement?from=${from}&to=${to}`)
export const categoryReport = (from: string, to: string) => request<CategoryReport>('GET', `/reports/categories?from=${from}&to=${to}`)
export const listRules = () => request<RecurringRule[]>('GET', '/recurring-rules')
export const createRule = (body: RuleDetails) => request<RecurringRule>('POST', '/recurring-rules', { body })
export const replaceRule = (id: string, body: RuleDetails) => request<RecurringRule>('PUT', `/recurring-rules/${id}`, { body })
export const pauseRule = (id: string, paused: boolean) => request<RecurringRule>('PATCH', `/recurring-rules/${id}`, { body: { paused } })
export const deleteRule = (id: string) => request<void>('DELETE', `/recurring-rules/${id}`)
export const createCategory = (body: { name: string; kind: CategoryKind; icon: CategoryIcon }) => request<Category>('POST', '/categories', { body })
export const updateCategory = (id: string, body: { name?: string; icon?: CategoryIcon; archived?: boolean }) => request<Category>('PATCH', `/categories/${id}`, { body })

/** All transactions of a month, newest first. With `andLater`, also everything after it. */
export async function listTransactions(month: string, andLater = false): Promise<Transaction[]> {
  const dates = `from=${month}-01${andLater ? '' : `&to=${lastDay(month)}`}`
  // By id, because a transaction that is added in the meantime moves the others to the next page.
  const found = new Map<string, Transaction>()
  for (let page = 0; ; page++) {
    const { items, total } = await request<Schemas['TransactionPage']>('GET', `/transactions?${dates}&page=${page}&size=${PAGE}`)
    for (const item of items) found.set(item.id, item)
    if (items.length < PAGE || (page + 1) * PAGE >= total) return [...found.values()]
  }
}
