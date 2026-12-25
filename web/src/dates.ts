/**
 * Dates are texts such as "2026-12-25" and months such as "2026-12", as in the services. They have no
 * time and no time zone. Only "today" depends on where the user is.
 */
export function today(timezone: string): string {
  // Swedish dates are written exactly like this.
  return new Intl.DateTimeFormat('sv-SE', { timeZone: timezone }).format(new Date())
}

export const monthOf = (date: string) => date.slice(0, 7)
export const isMonth = (value: unknown): value is string => typeof value === 'string' && /^(19[7-9]\d|20\d\d)-(0[1-9]|1[0-2])$/.test(value)

export const isDate = (value: string) => /^(19[7-9]\d|20\d\d|2100)-\d\d-\d\d$/.test(value)

export function addMonths(month: string, count: number): string {
  const date = utc(`${month}-01`)
  date.setUTCMonth(date.getUTCMonth() + count)
  return date.toISOString().slice(0, 7)
}

export function addDays(date: string, count: number): string {
  const result = utc(date)
  result.setUTCDate(result.getUTCDate() + count)
  return result.toISOString().slice(0, 10)
}

export const lastDay = (month: string) => addDays(`${addMonths(month, 1)}-01`, -1)

/** The weeks of a month, from Monday to Sunday. Days of other months are null. */
export function weeks(month: string): (string | null)[][] {
  const before = (utc(`${month}-01`).getUTCDay() + 6) % 7
  const days: (string | null)[] = Array(before).fill(null)
  for (let day = `${month}-01`; monthOf(day) === month; day = addDays(day, 1)) days.push(day)
  while (days.length % 7) days.push(null)
  return Array.from({ length: days.length / 7 }, (_, week) => days.slice(week * 7, week * 7 + 7))
}

/** "December 2026" */
export const monthName = (month: string) => format(`${month}-01`, { month: 'long', year: 'numeric' })
/** "December", or "Dec" */
export const shortMonth = (month: string, style: 'long' | 'short' = 'long') => format(`${month}-01`, { month: 'long' }).slice(0, style === 'short' ? 3 : undefined)
/** "23 Dec 2026" */
export const shortDate = (date: string) => `${Number(date.slice(8))} ${shortMonth(monthOf(date), 'short')} ${date.slice(0, 4)}`
/** "23 December" */
export const dayName = (date: string) => format(date, { day: 'numeric', month: 'long' })
export const weekday = (date: string) => format(date, { weekday: 'long' })
/** "Today", "Yesterday" or "Wednesday, 23 December" */
export function dayTitle(date: string, now: string): string {
  if (date === now) return 'Today'
  if (date === addDays(now, -1)) return 'Yesterday'
  return `${weekday(date)}, ${dayName(date)}`
}

const utc = (date: string) => new Date(`${date}T00:00:00Z`)
const format = (date: string, options: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat('en-GB', { ...options, timeZone: 'UTC' }).format(utc(date))

/** "morning", "afternoon" or "evening", where the user is. */
export function partOfDay(timezone: string): string {
  const hour = Number(new Intl.DateTimeFormat('en-GB', { timeZone: timezone, hour: '2-digit', hourCycle: 'h23' }).format(new Date()))
  return hour >= 4 && hour < 12 ? 'morning' : hour >= 12 && hour < 18 ? 'afternoon' : 'evening'
}

export const daysBetween = (from: string, to: string) => Math.round((utc(to).getTime() - utc(from).getTime()) / 86_400_000)
