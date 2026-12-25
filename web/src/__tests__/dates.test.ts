import { afterEach, expect, it, vi } from 'vitest'

import { addDays, addMonths, dayTitle, isMonth, lastDay, monthName, shortDate, shortMonth, today, weeks } from '@/dates'

afterEach(() => vi.useRealTimers())

it('knows that it is already tomorrow in Jakarta', () => {
  vi.useFakeTimers({ now: new Date('2026-12-31T18:00:00Z') })
  expect([today('Asia/Jakarta'), today('UTC')]).toEqual(['2027-01-01', '2026-12-31'])
})

it('counts over the end of a year and in leap years', () => {
  expect([addMonths('2026-12', 1), addMonths('2026-01', -1), addMonths('2026-12', -11)]).toEqual(['2027-01', '2025-12', '2026-01'])
  expect([lastDay('2026-02'), lastDay('2028-02'), lastDay('2026-12')]).toEqual(['2026-02-28', '2028-02-29', '2026-12-31'])
  expect(addDays('2026-12-31', 1)).toBe('2027-01-01')
})

it('names days', () => {
  expect(['2026-12-25', '2026-12-24', '2026-12-23', '2026-12-26'].map((day) => dayTitle(day, '2026-12-25'))).toEqual(['Today', 'Yesterday', 'Wednesday, 23 December', 'Saturday, 26 December'])
  expect([monthName('2026-12'), shortMonth('2026-09', 'short'), shortDate('2026-06-05')]).toEqual(['December 2026', 'Sep', '5 Jun 2026'])
})

it('puts the days below the right weekday', () => {
  const december = weeks('2026-12')
  expect(december[0]).toEqual([null, '2026-12-01', '2026-12-02', '2026-12-03', '2026-12-04', '2026-12-05', '2026-12-06'])
  expect(december.at(-1)).toEqual(['2026-12-28', '2026-12-29', '2026-12-30', '2026-12-31', null, null, null])
  expect(weeks('2027-02')).toHaveLength(4)
})

it.each([['2026-12', true], ['2026-13', false], ['2026-1', false], ['1969-12', false], ['2026-12&x=1', false], [undefined, false]])('checks the month %s', (value, valid) => expect(isMonth(value)).toBe(valid))
