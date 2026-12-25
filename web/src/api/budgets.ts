import type { components } from '@/api/budget-service'
import { request } from '@/api/client'

export type Budget = components['schemas']['Budget']
export type Alert = components['schemas']['Alert']

export const listBudgets = (month: string) => request<Budget[]>('GET', `/budgets?month=${month}`)
export const setBudget = (categoryId: string, limit: number) => request<void>('PUT', `/budgets/${categoryId}`, { body: { limit } })
export const deleteBudget = (categoryId: string) => request<void>('DELETE', `/budgets/${categoryId}`)
export const listUnreadAlerts = () => request<Alert[]>('GET', '/budget-alerts?unread=true')
export const readAlert = (id: string) => request<void>('POST', `/budget-alerts/${id}/read`)
