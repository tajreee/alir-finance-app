import { expect, it } from 'vitest'

import { transaction } from '@/__tests__/server'
import type { RecurringRule } from '@/api/ledger'
import { daysBetween } from '@/dates'
import { balances, effect, level, outlook, plan, spentPerCategory, treemap } from '@/overview'

const pool = new Set(['bca', 'cash'])
const rule = (values: Partial<RecurringRule>): RecurringRule => ({ id: 'r', type: 'EXPENSE', accountId: 'bca', toAccountId: null, categoryId: 'food', amount: 100, description: 'Rent', frequency: 'MONTHLY', startDate: '2026-01-31', endDate: null, nextDate: '2026-12-31', paused: false, pausedReason: null, createdAt: '', ...values })
const dates = (r: Partial<RecurringRule>, from: string, until: string) => plan([rule(r)], from, until).map((p) => p.date)

it.each([
  ['an expense', { type: 'EXPENSE' }, -5],
  ['income', { type: 'INCOME' }, 5],
  ['an expense from another account', { type: 'EXPENSE', accountId: 'savings' }, 0],
  ['a transfer inside', { type: 'TRANSFER', toAccountId: 'cash' }, 0],
  ['a transfer to savings', { type: 'TRANSFER', toAccountId: 'savings' }, -5],
  ['a transfer from savings', { type: 'TRANSFER', accountId: 'savings', toAccountId: 'cash' }, 5],
] as const)('counts %s', (_name, values, result) => expect(effect(transaction({ ...values, amount: 5 }), pool) + 0).toBe(result))

it('goes back from today to every day of the month', () => {
  const items = [
    transaction({ date: '2027-01-02', amount: 7 }), // known already, but after the month
    transaction({ date: '2026-12-28', amount: 10 }),
    transaction({ date: '2026-12-25', type: 'INCOME', amount: 500 }),
    transaction({ date: '2026-12-01', amount: 300 }),
  ]
  // 1000 at the start: - 300 + 500 - 10 - 7 = 1183 is what the ledger says
  const { start, days } = balances('2026-12', '2026-12-25', 1183, pool, items, [{ ...transaction({ date: '2026-12-30', amount: 90 }), title: 'Rent' }])
  expect(start).toBe(1000)
  expect(days).toHaveLength(31)
  expect([1, 24, 25, 27, 28, 29, 30, 31].map((day) => days[day - 1]!.balance)).toEqual([700, 700, 1200, 1200, 1190, 1190, 1100, 1100])
  expect(days.filter((day) => day.expected)).toHaveLength(6)
})

it('plans what the rules will record', () => {
  expect(dates({}, '2026-12-25', '2027-04-30')).toEqual(['2026-12-31', '2027-01-31', '2027-02-28', '2027-03-31', '2027-04-30'])
  expect(dates({ frequency: 'WEEKLY', nextDate: '2026-12-26' }, '2026-12-25', '2027-01-10')).toEqual(['2026-12-26', '2027-01-02', '2027-01-09'])
  expect(dates({ frequency: 'DAILY', nextDate: '2026-12-30' }, '2026-12-25', '2027-01-01')).toEqual(['2026-12-30', '2026-12-31', '2027-01-01'])
  expect(dates({ frequency: 'YEARLY', startDate: '2024-02-29', nextDate: '2027-02-28' }, '2026-12-25', '2028-12-31')).toEqual(['2027-02-28', '2028-02-29'])
  expect(dates({ endDate: '2027-01-15' }, '2026-12-25', '2027-04-30')).toEqual(['2026-12-31'])
  expect(dates({ paused: true }, '2026-12-25', '2027-04-30')).toEqual([])
  expect(dates({ nextDate: null }, '2026-12-25', '2027-04-30')).toEqual([])
  expect(dates({ nextDate: '2026-12-24', frequency: 'YEARLY' }, '2026-12-25', '2026-12-31')).toEqual(['2026-12-25'])
})

it('adds up only expenses', () => {
  const items = [transaction({ amount: 1 }), transaction({ amount: 2 }), transaction({ type: 'INCOME', categoryId: 'salary' }), transaction({ type: 'TRANSFER', categoryId: null })]
  expect([...spentPerCategory(items)]).toEqual([['food', 3]])
})

it.each([[79, 'fine'], [80, 'warning'], [100, 'warning'], [101, 'over']])('calls %d%% %s', (percent, result) => expect(level(percent)).toBe(result))

it('looks at the rest of the month', () => {
  const million = 100_000_000
  expect(outlook({ limit: 2.5 * million, spent: 2.1485 * million }, '2026-12-25')).toEqual({ left: 35_150_000, daysLeft: 6, perDay: 5_800_000, forecast: 107 })
  expect(outlook({ limit: million, spent: 1.5 * million }, '2026-12-25')).toMatchObject({ left: -0.5 * million, perDay: 0 })
  expect(outlook({ limit: million, spent: 0 }, '2026-12-31')).toMatchObject({ daysLeft: 0, perDay: 0, forecast: 0 })
  expect(outlook({ limit: million, spent: million }, '2026-12-04').forecast).toBeNull()
})

it('fills the whole area with tiles of the right size', () => {
  const values = [3200, 2148, 1015, 835, 764, 623, 486]
  const tiles = treemap(values.map((value) => ({ item: value, value })), 704, 288)
  const total = values.reduce((a, b) => a + b)
  for (const t of tiles) {
    expect((t.width * t.height) / (704 * 288)).toBeCloseTo(t.item / total, 6)
    expect([t.x >= -1e-6, t.y >= -1e-6, t.x + t.width <= 704.001, t.y + t.height <= 288.001]).toEqual([true, true, true, true])
    expect(Math.max(t.width / t.height, t.height / t.width)).toBeLessThan(4)
  }
  for (const [i, a] of tiles.entries()) for (const b of tiles.slice(i + 1)) expect(a.x + a.width <= b.x + 1e-6 || b.x + b.width <= a.x + 1e-6 || a.y + a.height <= b.y + 1e-6 || b.y + b.height <= a.y + 1e-6).toBe(true)
  expect(treemap([], 10, 10)).toEqual([])
  expect(treemap([{ item: 1, value: 5 }], 10, 20)).toEqual([{ item: 1, x: 0, y: 0, width: 10, height: 20 }])
})

it('counts days', () => expect([daysBetween('2026-12-25', '2027-01-01'), daysBetween('2026-12-25', '2026-12-25')]).toEqual([7, 0]))
