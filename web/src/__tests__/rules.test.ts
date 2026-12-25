import { expect, it } from 'vitest'

import type { RecurringRule } from '@/api/ledger'
import { averageMonth, nextMonthly, ordinal, rhythm } from '@/rules'

it.each([[1, '1st'], [2, '2nd'], [3, '3rd'], [4, '4th'], [11, '11th'], [12, '12th'], [13, '13th'], [21, '21st'], [22, '22nd'], [23, '23rd'], [30, '30th'], [31, '31st']])('writes %d as %s', (day, text) => expect(ordinal(day)).toBe(text))

it.each([
  ['DAILY', '2026-12-25', 'Every day'],
  ['WEEKLY', '2026-12-25', 'Every Friday'],
  ['MONTHLY', '2026-12-25', 'Every month on the 25th'],
  ['MONTHLY', '2026-12-31', 'Every month on the 31st or the last day'],
  ['YEARLY', '2026-03-14', 'Every year on 14 March'],
] as const)('describes %s from %s', (frequency, startDate, text) => expect(rhythm({ frequency, startDate })).toBe(text))

it.each([
  ['2026-12-25', '2026-12-25', '2027-01-25'],
  ['2026-12-28', '2026-12-25', '2027-01-28'], // recorded for a later day
  ['2026-09-03', '2026-12-25', '2027-01-03'],
  ['2026-11-25', '2026-12-25', '2026-12-25'], // today
  ['2027-01-31', '2027-01-31', '2027-02-28'],
])('repeats %s, seen on %s, on %s', (date, today, next) => expect(nextMonthly(date, today)).toBe(next))

it('calculates an average month from active rules only', () => {
  const rule = (values: Partial<RecurringRule>) => ({ type: 'EXPENSE', frequency: 'MONTHLY', nextDate: '2027-01-01', paused: false, ...values }) as RecurringRule
  expect(averageMonth([rule({ type: 'INCOME', amount: 1_000_000 }), rule({ frequency: 'YEARLY', amount: 1_200_000 }), rule({ frequency: 'WEEKLY', amount: 12_000 }), rule({ type: 'TRANSFER', amount: 200_000 }), rule({ amount: 5, paused: true }), rule({ amount: 5, nextDate: null })])).toEqual({ income: 1_000_000, fixed: 152_100, transfers: 200_000, free: 647_900 })
})
