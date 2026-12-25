/** The calculations behind the overview and the budgets. Amounts are in sen. */
import type { Budget } from '@/api/budgets'
import type { RecurringRule, Transaction } from '@/api/ledger'
import { addDays, addMonths, lastDay, monthOf } from '@/dates'

type Movement = Pick<Transaction, 'type' | 'accountId' | 'amount'> & { toAccountId?: string | null }

/** How much a transaction changes the money in a group of accounts. A transfer inside the group changes nothing. */
export function effect(t: Movement, accounts: Set<string>): number {
  const own = accounts.has(t.accountId) ? t.amount : 0
  if (t.type === 'INCOME') return own
  return (t.toAccountId && accounts.has(t.toAccountId) ? t.amount : 0) - own
}

export interface Planned extends Movement {
  date: string
  title: string
  categoryId: string | null
}

export interface Balances {
  /** Before the first day. */
  start: number
  days: { date: string; balance: number; /** Has not happened yet. */ expected: boolean }[]
}

/**
 * What a group of accounts had at the end of each day of a month.
 *
 * The ledger only says what they have now, counting everything it knows, also for later dates. So this
 * goes backwards: without all transactions since the month began, it is the balance at the start.
 *
 * @param now everything in the accounts today
 * @param transactions everything since the first day of the month, also after the month
 * @param planned what will be recorded by recurring rules
 */
export function balances(month: string, today: string, now: number, accounts: Set<string>, transactions: Transaction[], planned: Planned[]): Balances {
  const start = now - transactions.reduce((sum, t) => sum + effect(t, accounts), 0)
  const perDay = new Map<string, number>()
  for (const t of [...transactions, ...planned]) perDay.set(t.date, (perDay.get(t.date) ?? 0) + effect(t, accounts))
  const days: Balances['days'] = []
  let balance = start
  for (let date = `${month}-01`; monthOf(date) === month; date = addDays(date, 1)) {
    balance += perDay.get(date) ?? 0
    days.push({ date, balance, expected: date > today })
  }
  return { start, days }
}

/** What the rules will record until `until`. `from` is tomorrow: what should have happened before is moved there. */
export function plan(rules: RecurringRule[], from: string, until: string): Planned[] {
  const result: Planned[] = []
  for (const rule of rules) {
    if (rule.paused) continue
    // A date in the past is recorded by the ledger at any moment.
    for (let date = rule.nextDate; date && date <= until && (!rule.endDate || date <= rule.endDate); date = following(rule, date)) {
      result.push({ ...rule, date: date < from ? from : date, title: rule.description })
    }
  }
  return result.sort((a, b) => a.date.localeCompare(b.date))
}

export function following(rule: Pick<RecurringRule, 'frequency' | 'startDate'>, date: string): string {
  if (rule.frequency === 'DAILY') return addDays(date, 1)
  if (rule.frequency === 'WEEKLY') return addDays(date, 7)
  const month = addMonths(monthOf(date), rule.frequency === 'MONTHLY' ? 1 : 12)
  // A rule for the 31st uses the last day of a shorter month, and the 31st again after that.
  const day = `${month}-${rule.startDate.slice(8)}`
  return day > lastDay(month) ? lastDay(month) : day
}

/** The expenses of each category. */
export function spentPerCategory(transactions: Transaction[]): Map<string, number> {
  const result = new Map<string, number>()
  for (const t of transactions) if (t.type === 'EXPENSE' && t.categoryId) result.set(t.categoryId, (result.get(t.categoryId) ?? 0) + t.amount)
  return result
}

export const WARNING = 80 // percent, the same as in budget-service

export function level(percent: number): 'over' | 'warning' | 'fine' {
  return percent > 100 ? 'over' : percent >= WARNING ? 'warning' : 'fine'
}

const THOUSAND = 100_000 // Rp 1.000 in sen
const FIRST_DAYS = 5 // before that, one bigger payment would make any forecast nonsense

/** What a budget looks like today, in the month that is still running. */
export function outlook(budget: Pick<Budget, 'limit' | 'spent'>, today: string) {
  const day = Number(today.slice(8))
  const all = Number(lastDay(monthOf(today)).slice(8))
  const left = budget.limit - budget.spent
  const daysLeft = all - day
  return {
    left,
    daysLeft,
    /** In whole thousands, because nobody plans with Rp 58.583. */
    perDay: left > 0 && daysLeft > 0 ? Math.floor(left / daysLeft / THOUSAND) * THOUSAND : 0,
    /** Percent of the limit at the end of the month, if it goes on like this. */
    forecast: day < FIRST_DAYS ? null : Math.round(((budget.spent / day) * all * 100) / budget.limit),
  }
}

export interface Tile<T> {
  item: T
  x: number
  y: number
  width: number
  height: number
}

/**
 * Divides a rectangle into tiles. Their areas are exactly in proportion to the values, and their shapes
 * as close to a square as possible (a "squarified treemap"). The values must be sorted, largest first.
 */
export function treemap<T>(items: { item: T; value: number }[], width: number, height: number): Tile<T>[] {
  const total = items.reduce((sum, i) => sum + i.value, 0)
  if (total <= 0 || width <= 0 || height <= 0) return []
  const rest = items.filter((i) => i.value > 0).map((i) => ({ item: i.item, area: (i.value / total) * width * height }))
  const tiles: Tile<T>[] = []
  let [x, y, w, h] = [0, 0, width, height]
  while (rest.length > 0) {
    const side = Math.min(w, h)
    // Add tiles to this row as long as that makes the worst shape in it better.
    const row = [rest.shift()!]
    while (rest.length > 0 && worst([...row, rest[0]!], side) <= worst(row, side)) row.push(rest.shift()!)
    const thickness = row.reduce((sum, t) => sum + t.area, 0) / side
    let offset = 0
    for (const { item, area } of row) {
      const length = area / thickness
      tiles.push(w >= h ? { item, x, y: y + offset, width: thickness, height: length } : { item, x: x + offset, y, width: length, height: thickness })
      offset += length
    }
    if (w >= h) [x, w] = [x + thickness, w - thickness]
    else [y, h] = [y + thickness, h - thickness]
  }
  return tiles
}

function worst(row: { area: number }[], side: number): number {
  const thickness = row.reduce((sum, t) => sum + t.area, 0) / side
  return Math.max(...row.map(({ area }) => Math.max(area / thickness ** 2, thickness ** 2 / area)))
}
