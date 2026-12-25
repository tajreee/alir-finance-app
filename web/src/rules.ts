import type { RecurringRule } from '@/api/ledger'
import { dayName, weekday } from '@/dates'
import { following } from '@/overview'

export const FREQUENCIES = { DAILY: 'Every day', WEEKLY: 'Every week', MONTHLY: 'Every month', YEARLY: 'Every year' } as const

/** For example "Every month on the 25th". */
export function rhythm(rule: Pick<RecurringRule, 'frequency' | 'startDate'>): string {
  const day = Number(rule.startDate.slice(8))
  switch (rule.frequency) {
    case 'DAILY':
      return 'Every day'
    case 'WEEKLY':
      return `Every ${weekday(rule.startDate)}`
    case 'MONTHLY':
      return `Every month on the ${ordinal(day)}${day > 28 ? ' or the last day' : ''}`
    case 'YEARLY':
      return `Every year on ${dayName(rule.startDate)}`
  }
}

export function ordinal(day: number): string {
  const ending = day >= 11 && day <= 13 ? 'th' : (['th', 'st', 'nd', 'rd'][day % 10] ?? 'th')
  return `${day}${ending}`
}

/** The first date after `date` in a monthly rhythm that is not over yet. */
export function nextMonthly(date: string, today: string): string {
  const rule = { frequency: 'MONTHLY', startDate: date } as const
  let next = following(rule, date)
  while (next < today) next = following(rule, next)
  return next
}

const PER_MONTH = { DAILY: 365 / 12, WEEKLY: 365 / 7 / 12, MONTHLY: 1, YEARLY: 1 / 12 }

/** What the active rules mean for an average month, in whole rupiah. */
export function averageMonth(rules: RecurringRule[]) {
  const sum = (type: string) => Math.round(rules.reduce((total, rule) => total + (rule.type === type && isActive(rule) ? rule.amount * PER_MONTH[rule.frequency] : 0), 0) / 100) * 100
  const [income, fixed, transfers] = [sum('INCOME'), sum('EXPENSE'), sum('TRANSFER')]
  return { income, fixed, transfers, free: income - fixed - transfers }
}

export const isActive = (rule: RecurringRule) => !rule.paused && rule.nextDate !== null
