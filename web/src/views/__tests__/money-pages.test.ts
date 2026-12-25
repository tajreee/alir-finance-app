import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import App from '@/App.vue'
import { ACCOUNTS, ANA, CATEGORIES, noAnswer, server, token, transaction } from '@/__tests__/server'
import { forgetToken } from '@/api/client'
import type { RecurringRule } from '@/api/ledger'
import { newRouter } from '@/router'
import { useSession } from '@/stores/session'

enableAutoUnmount(afterEach)
beforeEach(() => {
  forgetToken()
  vi.useFakeTimers({ now: new Date('2026-12-25T05:00:00Z'), toFake: ['Date'] })
})
afterEach(() => vi.useRealTimers())

const LIST = 'GET /transactions?from=2026-12-01&to=2026-12-31&page=0&size=100'
const ITEMS = [
  transaction(),
  transaction({ id: 'pay', type: 'INCOME', categoryId: 'salary', amount: 900_000_000, description: 'Pay' }),
  transaction({ id: 'move', type: 'TRANSFER', categoryId: null, toAccountId: 'card', amount: 20_000_000, date: '2026-12-20', description: '' }),
  transaction({ id: 'dinner', accountId: 'card', amount: 32_700_000, date: '2026-12-20', description: 'Dinner' }),
]
const plain = (text: string) => text.replaceAll('\u00a0', ' ')

async function open(path: string, answers: Parameters<typeof server>[0] = {}) {
  const calls = server({
    'POST /auth/refresh': token(),
    'GET /accounts': { body: ACCOUNTS },
    'GET /categories': { body: CATEGORIES },
    [LIST]: { body: { items: ITEMS, total: ITEMS.length } },
    'GET /reports/net-worth?from=2026-01&to=2026-12': { body: [{ month: '2026-11', assets: 0, liabilities: 0, netWorth: 5_000_000 }, { month: '2026-12', assets: 0, liabilities: 0, netWorth: 7_100_000 }] },
    'GET /budgets?month=2026-12': { body: [] },
    'GET /budget-alerts?unread=true': { body: [] },
    'GET /recurring-rules': { body: [] },
    'GET /transactions?from=2026-12-01&page=0&size=100': { body: { items: ITEMS, total: ITEMS.length } },
    ...answers,
  })
  const pinia = createPinia()
  setActivePinia(pinia)
  useSession().user = ANA
  const history = createMemoryHistory()
  history.replace(path)
  const router = newRouter(history)
  const page = mount(App, { global: { plugins: [pinia, router] }, attachTo: document.body })
  await vi.waitFor(() => expect(page.find('main h1').exists()).toBe(true), 5000) // the first time, all files are loaded
  await flushPromises()
  const button = (text: string, inside = page.element) => {
    const found = [...inside.querySelectorAll('button')].find((b) => [b.textContent!.trim(), plain(b.getAttribute('aria-label') ?? '')].includes(text))
    if (!found) throw new Error(`no button "${text}"`)
    return found
  }
  const press = async (text: string) => {
    const all = page.element.parentElement!.querySelectorAll('dialog')
    button(text, (all[all.length - 1] as HTMLElement | undefined) ?? page.element.parentElement!).click()
    await flushPromises()
  }
  const sent = (name: string) => calls.filter((call) => call.name === name)
  const text = (selector: string) => plain(page.get(selector).text())
  return { page, press, sent, text, router }
}

const budget = (values = {}) => ({ categoryId: 'food', categoryName: 'Food', limit: 50_000_000, spent: 37_700_000, percent: 75, ...values })
const BUDGETS = 'GET /budgets?month=2026-12'

describe('overview', () => {
  it('shows what can be spent today, and the numbers of the month', async () => {
    const later = transaction({ id: 'later', date: '2026-12-28', amount: 1_000_000 })
    const { page, text } = await open('/', { 'GET /transactions?from=2026-12-01&page=0&size=100': { body: { items: [later, ...ITEMS], total: 5 } } })
    expect(text('h1')).toBe('Good afternoon, Ana')
    expect(text('.available')).toBe('Rp 110.000') // the ledger already counts the Rp 10.000 of the 28th
    expect(page.findAll('.hero dd').map((d) => plain(d.text()))).toEqual(['Rp 9.000.000', 'Rp 387.000', 'Rp 8.613.000'])
    expect(text('.from')).toContain('You still owe Rp 30.000.')
    expect(text('.planned')).toContain('LunchIn 3 days')
  })

  it('leaves out the accounts that the user does not want to count', async () => {
    const savings = { ...ACCOUNTS[0], id: 'savings', name: 'Savings', balance: 500_000_000 }
    const { page, text, sent } = await open('/', {
      'GET /accounts': { body: [...ACCOUNTS, savings] },
      'PATCH /accounts/savings': [{ body: { ...savings, savings: true } }, { status: 503, body: {} }, { body: savings }],
    })
    const tick = async (on: boolean) => {
      await page.findAll('.choice input')[1]!.setValue(on)
      await flushPromises()
    }
    expect(text('.available')).toBe('Rp 5.100.000')
    expect(page.findAll('.choice').map((c) => plain(c.text()))).toEqual(['BCARp 100.000', 'SavingsRp 5.000.000']) // no card, nothing archived
    await tick(false)
    expect(text('.available')).toBe('Rp 100.000')
    await tick(true) // the ledger does not answer
    expect(text('.available')).toBe('Rp 100.000')
    expect((page.findAll('.choice input')[1]!.element as HTMLInputElement).checked).toBe(false)
    expect(text('.popover [role=alert]')).not.toBe('')
    await tick(true)
    expect(text('.available')).toBe('Rp 5.100.000')
    expect(text('.popover [role=alert]')).toBe('')
    expect(sent('PATCH /accounts/savings').map((call) => call.body)).toEqual([{ savings: true }, { savings: false }, { savings: false }])
    expect(sent('GET /accounts')).toHaveLength(1)
  })

  it('leads from a category to its transactions', async () => {
    const { page } = await open('/', { [BUDGETS]: { body: [budget()] } })
    expect(page.get('.tile a').attributes('href')).toBe('/transactions?month=2026-12&category=food')
    expect(plain(page.get('.tile a').attributes('title')!)).toBe('Food: Rp 377.000, 75% of Rp 500.000')
  })

  it('says what needs attention', async () => {
    const rule = { id: 'gym', type: 'EXPENSE', accountId: 'old', toAccountId: null, categoryId: 'food', amount: 1, description: 'Gym', frequency: 'MONTHLY', startDate: '2026-01-28', endDate: null, nextDate: null, paused: true, pausedReason: 'accountId is archived', createdAt: '' }
    const { page } = await open('/', { [BUDGETS]: { body: [budget({ limit: 40_000_000, percent: 94 }), budget({ categoryId: 'pets', categoryName: 'Pets', limit: 100, spent: 0, percent: 0 })] }, 'GET /recurring-rules': { body: [rule, { ...rule, id: 'mine', pausedReason: null }] } })
    expect(page.findAll('main .problem').map((c) => plain(c.text()))).toEqual(['Rp 23.000 left for 6 daysFood has used 94%', 'Gym is pausedSomething it needs was archived'])
  })

  it('works without budgets, rules and reports', async () => {
    const down = { status: 502, body: {} }
    const { text } = await open('/', { [BUDGETS]: down, 'GET /recurring-rules': down, 'GET /budget-alerts?unread=true': down })
    expect(text('.available')).toBe('Rp 100.000')
  })

  it('shows how an earlier month ended', async () => {
    const november = transaction({ id: 'november', date: '2026-11-10', amount: 1_000_000 })
    const { page, text } = await open('/?month=2026-11', { 'GET /transactions?from=2026-11-01&page=0&size=100': { body: { items: [...ITEMS, november], total: 5 } }, 'GET /budgets?month=2026-11': { body: [] } })
    expect(text('.hero h2')).toBe('What you had at the end of November 2026')
    // 100.000 now, without December's + 9.000.000 - 50.000 - 200.000
    expect(text('.available')).toBe('−Rp 8.650.000')
    expect(page.find('main .problem').exists()).toBe(false)
    expect(page.findAll('.latest .row strong').map((r) => r.text())).toEqual(['Lunch'])
  })

  it('does not open a month in the future', async () => {
    const { page } = await open('/?month=2027-03')
    expect(page.text()).toContain('Available to spend')
    expect(page.get('[aria-label="Go to January 2027"]').attributes('disabled')).toBeDefined()
  })

  it('helps on the first day', async () => {
    const { page, press, sent } = await open('/', { 'GET /accounts': { body: [] }, 'POST /accounts': { status: 201, body: ACCOUNTS[0] } })
    expect(page.text()).toContain('Where is your money now?')
    await page.get('#name').setValue('BCA')
    await page.get('#openingBalance').setValue('12500000')
    await press('Add account')
    expect(sent('POST /accounts')[0]!.body).toEqual({ name: 'BCA', type: 'BANK', openingBalance: 1_250_000_000, savings: false })
    expect(sent('GET /accounts').length).toBeGreaterThan(1)
  })
})

describe('budgets', () => {
  const alert = { id: 'a1', categoryId: 'food', categoryName: 'Food', month: '2026-12', threshold: 80, limit: 50_000_000, spent: 40_000_000, createdAt: '', read: false }

  it('shows what is left', async () => {
    const { page, text } = await open('/budgets', { [BUDGETS]: { body: [budget()] } })
    expect(text('.hero .left')).toBe('Rp 123.000')
    expect(text('.list .right')).toBe('Rp 123.000 leftRp 20.000 a day for 6 days')
    expect(text('.forecast')).toBe('Food93%')
    expect(page.find('.without').exists()).toBe(false) // Pets is archived
  })

  it('asks again until budget-service has heard about the last payment', async () => {
    const { text, sent } = await open('/budgets', { [BUDGETS]: [{ body: [budget({ spent: 0, percent: 0 })] }, { body: [budget()] }] })
    expect(text('.list .top p')).toBe('Rp 0 of Rp 500.000')
    await vi.waitFor(() => expect(text('.list .top p')).toBe('Rp 377.000 of Rp 500.000'), 3000)
    expect(sent(BUDGETS)).toHaveLength(2)
  })

  it('sets the first limit', async () => {
    const { page, press, sent, text } = await open('/budgets', { 'PUT /budgets/food': { status: 204 } })
    expect(text('.empty h2')).toBe('Set your first limit')
    await press('Set a limit for Food')
    expect(text('dialog .category')).toBe('FoodYou spent Rp 377.000 in December.')
    await press('Save limit')
    expect(text('#limit-error')).toBe('Enter an amount above Rp 0.')
    await page.get('#limit').setValue('300000')
    expect(text('dialog .category')).toBe('FoodYou are already Rp 77.000 over this in December.')
    await press('Save limit')
    expect(sent('PUT /budgets/food')[0]!.body).toEqual({ limit: 30_000_000 })
    expect(sent(BUDGETS)).toHaveLength(2)
    expect(page.find('dialog').exists()).toBe(false)
  })

  it('removes a limit after a question', async () => {
    const { press, sent } = await open('/budgets', { [BUDGETS]: { body: [budget()] }, 'DELETE /budgets/food': { status: 204 } })
    await press('Change the limit for Food')
    await press('Remove')
    expect(sent('DELETE /budgets/food')).toEqual([])
    await press('Remove limit')
    expect(sent('DELETE /budgets/food')).toHaveLength(1)
  })

  it('shows alerts in the menu until they are confirmed', async () => {
    const { page, press, sent, text } = await open('/budgets', { 'GET /budget-alerts?unread=true': { body: [alert] }, 'POST /budget-alerts/a1/read': [{ status: 502, body: { detail: 'No answer.' } }, { status: 204 }] })
    await vi.waitFor(() => expect(page.get('nav b').attributes('aria-label')).toBe('1 new alert'))
    expect(text('.alerts li span')).toBe('Food used 80% of its limit in December: Rp 400.000 of Rp 500.000.')
    await press('Got it: Food, 80%')
    expect(text('.alerts [role=alert]')).toBe('No answer.')
    await press('Got it: Food, 80%')
    expect(sent('POST /budget-alerts/a1/read')).toHaveLength(2)
    expect(page.find('nav b').exists()).toBe(false)
  })

  it('says nothing about days in a month that is over', async () => {
    const { page, text } = await open('/budgets?month=2026-11', { 'GET /transactions?from=2026-11-01&to=2026-11-30&page=0&size=100': { body: { items: [], total: 0 } }, 'GET /budgets?month=2026-11': { body: [budget({ spent: 0, percent: 0 })] } })
    expect(text('.list .right')).toBe('Rp 500.000 left0% used')
    expect(page.find('.forecast').exists()).toBe(false)
  })
})

describe('the key N', () => {
  const type = async (target: EventTarget, values = {}) => {
    target.dispatchEvent(new KeyboardEvent('keydown', { key: 'n', bubbles: true, ...values }))
    await flushPromises()
  }

  it('starts a transaction, but not while someone types', async () => {
    const { page } = await open('/transactions')
    await type(page.get('.filter select').element)
    await type(document.body, { ctrlKey: true })
    expect(page.find('dialog').exists()).toBe(false)
    await type(document.body)
    expect(page.findAll('dialog')).toHaveLength(1)
    await type(document.body)
    expect(page.findAll('dialog')).toHaveLength(1)
  })

  it('can be turned off', async () => {
    const { page, router } = await open('/settings')
    await page.get('.check input').setValue(false)
    await type(document.body)
    expect(page.find('dialog').exists()).toBe(false)
    await page.get('.check input').setValue(true)
    await type(document.body)
    expect(page.find('dialog').exists()).toBe(true)
    expect(router.currentRoute.value.name).toBe('settings')
  })
})

describe('new transaction', () => {
  const recorded = { status: 201, body: transaction() }
  async function start(answers: Parameters<typeof server>[0] = {}) {
    const opened = await open('/transactions', answers)
    await opened.press('Add transaction')
    const { page } = opened
    return { ...opened, choose: (name: string, value: string) => page.get(`dialog input[name=${name}][value=${value}]`).setValue() }
  }

  it('records an expense', async () => {
    const { page, choose, press, sent, text } = await start({ 'POST /transactions': recorded })
    expect(document.activeElement?.id).toBe('amount')
    await page.get('#amount').setValue('85000')
    await choose('category', 'food')
    await page.get('#description').setValue(' Lunch ')
    expect((page.get('#amount').element as HTMLInputElement).value).toBe('85.000')
    expect(text('#amount-text')).toBe('BCA after this: Rp 15.000')
    await press('Save expense')
    expect(sent('POST /transactions')[0]!.body).toEqual({ type: 'EXPENSE', accountId: 'bca', toAccountId: null, categoryId: 'food', amount: 8_500_000, date: '2026-12-25', description: 'Lunch' })
    expect(page.find('dialog').exists()).toBe(false)
    expect(sent('GET /accounts')).toHaveLength(2) // the balances are loaded again
    expect(sent(LIST)).toHaveLength(2)
  })

  it('offers only what can be used', async () => {
    const { page, choose } = await start()
    expect(page.findAll('#accountId option').map((o) => o.attributes('value'))).toEqual(['bca', 'card'])
    expect(page.findAll('input[name=category]').map((o) => o.attributes('value'))).toEqual(['food'])
    await choose('type', 'INCOME')
    expect(page.findAll('input[name=category]').map((o) => o.attributes('value'))).toEqual(['salary'])
  })

  it('shows how much of the limit is left', async () => {
    const { page, choose, text } = await start({ [BUDGETS]: { body: [budget()] } })
    await page.get('#amount').setValue('100000')
    await choose('category', 'food')
    expect(text('#amount-text')).toBe('95% of your limit. Rp 23.000 left after this.')
    await page.get('#amount').setValue('200000')
    expect(text('#amount-text')).toBe('115% of your limit. Rp 77.000 over it after this.')
    await choose('type', 'INCOME')
    expect(text('#amount-text')).toBe('BCA after this: Rp 300.000')
  })

  it('explains what is missing', async () => {
    const { page, press, sent, text } = await start()
    await press('Save expense')
    expect(text('#amount-text')).toBe('Enter an amount above Rp 0.')
    expect(text('#category-error')).toBe('Choose a category.')
    expect(document.activeElement?.id).toBe('amount')
    expect(sent('POST /transactions')).toEqual([])
    expect(page.find('dialog').exists()).toBe(true)
  })

  it('does not keep the category of an expense for income', async () => {
    const { page, choose, press, text } = await start()
    await page.get('#amount').setValue('1')
    await choose('category', 'food')
    await choose('type', 'INCOME')
    await press('Save income')
    expect(text('#category-error')).toBe('Choose a category.')
  })

  it('needs two different accounts for a transfer', async () => {
    const { page, choose, press, sent, text } = await start({ 'POST /transactions': recorded })
    await choose('category', 'food')
    await choose('type', 'TRANSFER')
    await page.get('#amount').setValue('50.000')
    await press('Save transfer')
    expect(text('#toAccountId-error')).toBe('Choose an account.')
    await page.get('#toAccountId').setValue('bca')
    await press('Save transfer')
    expect(text('#toAccountId-error')).toBe('Choose a different account.')
    await page.get('#toAccountId').setValue('card')
    await press('Save transfer')
    expect(sent('POST /transactions')[0]!.body).toMatchObject({ type: 'TRANSFER', accountId: 'bca', toAccountId: 'card', categoryId: null })
  })

  it('uses the same key when trying again, and a new one for the next entry', async () => {
    const { page, choose, press, sent, text } = await start({ 'POST /transactions': [{ status: 504, body: { detail: 'No answer.' } }, recorded, recorded] })
    const enter = async () => {
      await page.get('#amount').setValue('1000')
      await choose('category', 'food')
    }
    await enter()
    await press('Save and add another')
    expect(text('dialog [role=alert]')).toBe('No answer. Your entry is still here, and trying again will not record it twice.')
    await press('Save and add another')
    expect(text('dialog .end [role=status]')).toBe('Saved: expense, Rp 1.000')
    expect((page.get('#amount').element as HTMLInputElement).value).toBe('')
    await enter()
    await press('Save and add another')
    const [first, second, third] = sent('POST /transactions').map((call) => call.key)
    expect(first).toMatch(/^[\w-]{36}$/)
    expect(second).toBe(first)
    expect(third).not.toBe(first)
  })

  it('says so if the lost first try was saved and something was changed since', async () => {
    const { page, choose, press, text } = await start({ 'POST /transactions': [{ status: 502, body: {} }, { status: 409, body: { detail: 'Key used.' } }] })
    await page.get('#amount').setValue('1000')
    await choose('category', 'food')
    await press('Save expense')
    await page.get('#amount').setValue('2000')
    await press('Try again')
    expect(text('dialog [role=alert]')).toContain('Your first try was saved after all')
  })

  it('shows what the ledger does not like', async () => {
    const { page, choose, press, text } = await start({ 'POST /transactions': { status: 400, body: { detail: 'Invalid.', errors: [{ field: 'accountId', message: 'is archived' }] } } })
    await page.get('#amount').setValue('1000')
    await choose('category', 'food')
    await press('Save expense')
    expect(text('#accountId-error')).toBe('This is archived.')
  })

  it('asks before it throws an entry away', async () => {
    const { page, press } = await start()
    await page.get('#amount').setValue('1000')
    await press('Close')
    await press('Keep editing')
    expect((page.get('#amount').element as HTMLInputElement).value).toBe('1.000')
    await press('Close')
    await press('Close without saving')
    expect(page.find('dialog').exists()).toBe(false)
  })

  it('closes at once if nothing was entered', async () => {
    const { page, press } = await start()
    await press('Close')
    expect(page.find('dialog').exists()).toBe(false)
  })
})

describe('existing transaction', () => {
  async function start(row: number, answers: Parameters<typeof server>[0] = {}) {
    const opened = await open('/transactions', answers)
    await opened.page.findAll('.row')[row]!.trigger('click')
    await flushPromises()
    return opened
  }

  it('changes it, and counts the old amount only once', async () => {
    const { page, press, sent, text } = await start(0, { 'PUT /transactions/lunch': { body: transaction() } })
    expect(text('#amount-text')).toBe('BCA after this: Rp 100.000')
    await page.get('#amount').setValue('60000')
    expect(text('#amount-text')).toBe('BCA after this: Rp 90.000')
    await press('Save changes')
    expect(sent('PUT /transactions/lunch')[0]!.body).toMatchObject({ amount: 6_000_000, categoryId: 'food', description: 'Lunch' })
  })

  it('counts the old amount only once for the limit', async () => {
    const { text } = await start(0, { [BUDGETS]: { body: [budget()] } })
    expect(text('#amount-text')).toBe('75% of your limit. Rp 123.000 left after this.')
  })

  it('deletes it only after a question', async () => {
    const { page, press, sent } = await start(0, { 'DELETE /transactions/lunch': { status: 204 } })
    await press('Delete')
    expect(sent('DELETE /transactions/lunch')).toEqual([])
    expect(document.activeElement?.textContent).toBe('Keep it')
    await press('Delete')
    expect(sent('DELETE /transactions/lunch')).toHaveLength(1)
    expect(page.find('dialog').exists()).toBe(false)
  })

  it('stays open if it could not be deleted', async () => {
    const { press, text } = await start(0, { 'DELETE /transactions/lunch': noAnswer })
    await press('Delete')
    await press('Delete')
    expect(text('dialog dialog [role=alert]')).toContain('did not answer')
  })
})

describe('list', () => {
  it('groups by day and shows signs', async () => {
    const { page } = await open('/transactions')
    expect(page.findAll('.group h2').map((h) => plain(h.text()))).toEqual(['Today−Rp 50.000', 'Sunday, 20 December−Rp 327.000'])
    expect(page.findAll('.row').map((r) => plain(r.text()))).toEqual(['LunchFood · BCA−Rp 50.000', 'PaySalary · BCA+Rp 9.000.000', 'TransferBCA to CardRp 200.000', 'DinnerFood · Card−Rp 327.000'])
  })

  it.each([
    ['?account=card', ['Transfer', 'Dinner']], // also transfers to the account
    ['?category=food', ['Lunch', 'Dinner']],
    ['?day=2026-12-20', ['Transfer', 'Dinner']],
    ['?account=card&category=food&day=2026-12-25', []],
    ['?month=nonsense', ['Lunch', 'Pay', 'Transfer', 'Dinner']],
  ])('filters by the address %s', async (query, titles) => {
    const { page } = await open(`/transactions${query}`)
    expect(page.findAll('.row strong').map((r) => r.text())).toEqual(titles)
  })

  it('shows one day of the calendar, and all again', async () => {
    const { page, press, router } = await open('/transactions')
    await press('25 December: Rp 50.000 spent')
    expect(router.currentRoute.value.query).toEqual({ day: '2026-12-25' })
    expect(page.findAll('.row')).toHaveLength(2)
    await press('Show all days, not only 25 December')
    expect(page.findAll('.row')).toHaveLength(4)
  })

  it('opens another month', async () => {
    const { page, press } = await open('/transactions', { 'GET /transactions?from=2026-11-01&to=2026-11-30&page=0&size=100': { body: { items: [], total: 0 } } })
    await press('Go to November 2026')
    expect(page.text()).toContain('Nothing recorded in November 2026')
  })

  it('can be loaded again after a problem', async () => {
    const { page, press } = await open('/transactions', { [LIST]: [{ status: 502, body: {} }, { body: { items: ITEMS, total: 4 } }] })
    await press('Try again')
    expect(page.findAll('.row')).toHaveLength(4)
  })

  it('asks for an account first', async () => {
    const { page } = await open('/transactions', { 'GET /accounts': { body: [] } })
    expect(page.text()).toContain('Add an account first')
    expect(page.text()).not.toContain('Add transaction')
  })
})

describe('accounts', () => {
  it('shows balances and what happened this month', async () => {
    const { page, text } = await open('/accounts')
    expect(text('.total')).toBe('Rp 71.000')
    expect(text('.difference')).toBe('+Rp 21.000 this month')
    expect(page.findAll('main .notes .note .text').map((n) => plain(n.text()))).toEqual(['In December: +Rp 9.000.000, −Rp 250.000', 'In December: +Rp 200.000, −Rp 327.000'])
    expect(text('.archived summary')).toBe('Archived (1)')
  })

  it('works without the report service', async () => {
    const { text } = await open('/accounts', { 'GET /reports/net-worth?from=2026-01&to=2026-12': { status: 502, body: {} } })
    expect(text('.no-chart')).toContain('not available')
    expect(text('.total')).toBe('Rp 71.000')
  })

  it('stores a debt as a negative amount', async () => {
    const { page, press, sent } = await open('/accounts?add=yes', { 'POST /accounts': { status: 201, body: ACCOUNTS[0] } })
    await page.get('#name').setValue(' Mandiri card ')
    await page.get('#accountType').setValue('CREDIT_CARD')
    expect(page.get('dialog').text()).toContain('How much do you owe now?')
    await page.get('#openingBalance').setValue('2677000')
    await press('Add account')
    expect(sent('POST /accounts')[0]!.body).toEqual({ name: 'Mandiri card', type: 'CREDIT_CARD', openingBalance: -267_700_000, savings: false })
    expect(page.find('dialog').exists()).toBe(false)
  })

  it('does not send minus zero for a new card', async () => {
    const { page, press, sent } = await open('/accounts?add=yes', { 'POST /accounts': { status: 201, body: ACCOUNTS[0] } })
    await page.get('#name').setValue('Card')
    await page.get('[name=savings]').setValue(true)
    await page.get('#accountType').setValue('LOAN')
    expect(page.find('[name=savings]').exists()).toBe(false)
    await press('Add account')
    expect(sent('POST /accounts')[0]!.body).toMatchObject({ openingBalance: 0, savings: false })
  })

  it('warns that a lost answer may mean a second account', async () => {
    const { page, press, sent, text } = await open('/accounts?add=yes', { 'POST /accounts': noAnswer })
    await page.get('#name').setValue('BCA')
    await press('Add account')
    expect(text('dialog [role=alert]')).toContain('it may have been added')
    expect(sent('GET /accounts')).toHaveLength(2)
  })

  it('renames and archives', async () => {
    const { page, press, sent, text } = await open('/accounts', { 'PATCH /accounts/bca': { body: ACCOUNTS[0] } })
    await press('Change BCA, Rp 100.000')
    await page.get('#name').setValue('BCA main')
    await page.get('[name=savings]').setValue(true)
    expect(text('dialog .preview')).toContain('Bank account, savings')
    await press('Save')
    await press('Change BCA, Rp 100.000')
    await press('Archive')
    expect(sent('PATCH /accounts/bca').map((call) => call.body)).toEqual([{ name: 'BCA main', savings: true }, { archived: true }])
  })
})

const RENT: RecurringRule = { id: 'rent', type: 'EXPENSE', accountId: 'bca', toAccountId: null, categoryId: 'food', amount: 320_000_000, description: 'Rent', frequency: 'MONTHLY', startDate: '2026-01-01', endDate: null, nextDate: '2027-01-01', paused: false, pausedReason: null, createdAt: '' }
const RULES = 'GET /recurring-rules'

describe('recurring', () => {
  const pay = { ...RENT, id: 'pay', type: 'INCOME' as const, categoryId: 'salary', amount: 1_450_000_000, description: 'Pay', startDate: '2026-01-26', nextDate: '2026-12-26' }
  const gym = { ...RENT, id: 'gym', accountId: 'old', description: 'Gym', amount: 25_000_000, nextDate: null, paused: true, pausedReason: 'accountId is archived' }

  it('shows the rules, the average month and the plan', async () => {
    const { page, text } = await open('/recurring', { [RULES]: { body: [RENT, pay, gym] } })
    expect(text('.hero .income')).toBe('Rp 14.500.000')
    expect(page.findAll('.hero dd').map((d) => plain(d.text()))).toEqual(['Rp 3.200.000', 'Rp 0', 'Rp 11.300.000'])
    expect(page.findAll('.rule').map((r) => plain(r.text()))).toEqual(['PayEvery month on the 26th · BCA+Rp 14.500.000Tomorrow', 'RentEvery month on the 1st · BCARp 3.200.000Next: 1 Jan 2027'])
    // The payment of 26 December is not in January.
    expect(page.findAll('.planned-list li').map((l) => plain(l.text()))).toEqual(['Rent1 JanuaryRp 3.200.000', 'Pay26 January+Rp 14.500.000'])
    expect(text('.stopped')).toContain('Gym is pausedOld wallet was archived.')
  })

  it('adds a rule', async () => {
    const { page, press, sent, text } = await open('/recurring', { 'POST /recurring-rules': { status: 201, body: RENT } })
    await press('Add your first rule')
    await page.get('#amount').setValue('375000')
    await page.get('dialog input[name=category][value=food]').setValue()
    await page.get('#startDate').setValue('2026-12-24')
    await page.get('#endDate').setValue('2026-12-01')
    await press('Save rule')
    expect(text('#startDate-error')).toBe('Choose today or a later date.')
    expect(text('#endDate-error')).toBe('Choose a date after the first one.')
    await page.get('#startDate').setValue('2027-01-05')
    await page.get('#endDate').setValue('')
    await page.get('#description').setValue('Internet')
    expect(text('#amount-text')).toBe('Every month on the 5th')
    await press('Save rule')
    expect(sent('POST /recurring-rules')[0]!.body).toEqual({ type: 'EXPENSE', accountId: 'bca', toAccountId: null, categoryId: 'food', amount: 37_500_000, description: 'Internet', frequency: 'MONTHLY', startDate: '2027-01-05', endDate: null })
    expect(sent(RULES)).toHaveLength(2)
  })

  it('changes a rule that started in the past, pauses it and deletes it', async () => {
    const { page, press, sent } = await open('/recurring', { [RULES]: { body: [RENT] }, 'PUT /recurring-rules/rent': { body: RENT }, 'PATCH /recurring-rules/rent': { body: RENT }, 'DELETE /recurring-rules/rent': { status: 204 } })
    const edit = () => page.get('.rule').trigger('click')
    await edit()
    await page.get('#amount').setValue('3300000')
    await press('Save changes')
    expect(sent('PUT /recurring-rules/rent')[0]!.body).toMatchObject({ amount: 330_000_000, startDate: '2026-01-01' })
    expect(sent('PATCH /recurring-rules/rent')).toEqual([])
    await edit()
    await press('Pause')
    expect(sent('PATCH /recurring-rules/rent')[0]!.body).toEqual({ paused: true })
    await edit()
    await press('Delete')
    await press('Delete')
    expect(sent('DELETE /recurring-rules/rent')).toHaveLength(1)
  })

  it('repairs a rule that the ledger stopped', async () => {
    const { page, press, sent } = await open('/recurring', { [RULES]: { body: [gym] }, 'PUT /recurring-rules/gym': { body: gym }, 'PATCH /recurring-rules/gym': { body: gym } })
    await press('Repair Gym')
    await page.get('#accountId').setValue('bca')
    await press('Save and continue')
    expect(sent('PUT /recurring-rules/gym')[0]!.body).toMatchObject({ accountId: 'bca' })
    expect(sent('PATCH /recurring-rules/gym')[0]!.body).toEqual({ paused: false })
  })

  it('repeats a new transaction every month', async () => {
    const { page, press, sent, text } = await open('/transactions', { 'POST /transactions': { status: 201, body: transaction() }, 'POST /recurring-rules': [{ status: 201, body: RENT }, { status: 502, body: {} }] })
    const enter = async (date: string) => {
      await page.get('#amount').setValue('100000')
      await page.get('dialog input[name=category][value=food]').setValue()
      await page.get('#date').setValue(date)
      await page.get('.repeat input').setValue(true)
    }
    await press('Add transaction')
    await enter('2026-10-31')
    expect(text('.repeat')).toBe('Repeat every monthNext on 31 Dec 2026')
    await press('Save and add another')
    expect(sent('POST /recurring-rules')[0]!.body).toMatchObject({ frequency: 'MONTHLY', startDate: '2026-12-31', amount: 10_000_000 })
    // The second time, only the transaction can be saved. Trying again must not record it again.
    await enter('2026-12-25')
    await press('Save expense')
    expect(text('dialog [role=alert]')).toContain('Saved, but only once')
    expect((page.get('#amount').element as HTMLInputElement).value).toBe('')
    expect(sent('POST /transactions')).toHaveLength(2)
  })
})

describe('reports', () => {
  const income = (values = {}) => ({ body: { income: 1_000_000_000, expenses: 750_000_000, net: 250_000_000, months: [{ month: '2026-12', income: 1_000_000_000, expenses: 750_000_000, net: 250_000_000 }], ...values } })
  const reports = (from: string, to: string, values = {}) => ({
    [`GET /reports/income-statement?from=${from}&to=${to}`]: income(values),
    [`GET /reports/categories?from=${from}&to=${to}`]: { body: { kind: 'EXPENSE', total: 750_000_000, categories: [{ categoryId: 'food', name: 'Food', amount: 750_000_000, percent: 100 }] } },
    [`GET /reports/net-worth?from=${from}&to=${to}`]: { body: [{ month: from, netWorth: 100 }, { month: to, netWorth: 250_000_100 }] },
  })

  it('shows this year, and another time on request', async () => {
    const { page, text, router } = await open('/reports', { ...reports('2026-01', '2026-12'), ...reports('2026-10', '2026-12', { net: -5_000_000 }) })
    expect(text('.kept')).toBe('Rp 2.500.000')
    expect(text('.hero .text')).toBe('25% of everything that came in this year')
    expect(text('.growth')).toBe('Rp 2.500.000 more than at the end of January')
    expect(text('ol li')).toBe('Food 100%Rp 7.500.000')
    await page.get('input[name=range][value="3"]').setValue()
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ range: '3' })
    expect(text('.hero h2')).toBe('You spent more than came in')
    expect(text('.kept')).toBe('Rp 50.000')
  })

  it('can be loaded again after a problem', async () => {
    const answers = reports('2026-01', '2026-12')
    const name = 'GET /reports/categories?from=2026-01&to=2026-12'
    const { page, press } = await open('/reports', { ...answers, [name]: [{ status: 502, body: {} }, answers[name]!] })
    await press('Try again')
    expect(page.find('.kept').exists()).toBe(true)
  })
})

describe('settings', () => {
  it('changes the profile', async () => {
    const { page, press, sent, text } = await open('/settings', { 'PATCH /users/me': { body: { ...ANA, displayName: 'Anna', timezone: 'Asia/Makassar' } } })
    await page.get('#displayName').setValue(' Anna ')
    await page.get('#timezone').setValue('Asia/Makassar')
    await press('Save profile')
    expect(sent('PATCH /users/me')[0]!.body).toEqual({ displayName: 'Anna', timezone: 'Asia/Makassar' })
    expect(text('.user .name')).toBe('Anna')
    expect(text('.end [role=status]')).toBe('Saved')
  })

  it('adds, changes and archives categories', async () => {
    const { page, press, sent, text } = await open('/settings', {
      'POST /categories': [{ status: 409, body: { detail: 'You already have a category with this name.' } }, { status: 201, body: CATEGORIES[1] }],
      'PATCH /categories/food': { body: CATEGORIES[1] },
      'PATCH /categories/pets': { body: CATEGORIES[2] },
      'GET /categories': [{ body: CATEGORIES }, { body: CATEGORIES.map((c) => (c.id === 'food' ? { ...c, name: 'Makan', icon: 'COFFEE' } : c)) }],
    })
    expect(page.findAll('li strong').map((s) => s.text())).toEqual(['Food', 'Salary', 'Pets'])
    const green = page.get('li .badge').attributes('style')
    await press('Change Food')
    expect((page.get('[name=icon][value=FOOD]').element as HTMLInputElement).checked).toBe(true)
    await page.get('[name=icon][value=COFFEE]').setValue()
    await page.get('#name').setValue('Makan')
    await press('Save')
    expect(sent('PATCH /categories/food')[0]!.body).toEqual({ name: 'Makan', icon: 'COFFEE' })
    expect(text('li strong')).toBe('Makan')
    expect(page.get('li .badge').attributes('style')).not.toBe(green)
    await press('Add category')
    await page.get('#name').setValue('Salary')
    await press('Add category')
    expect(text('dialog [role=alert]')).toBe('You already have a category with this name.')
    await page.get('#name').setValue('Bonus')
    await page.get('#kind').setValue('INCOME')
    await press('Add category')
    expect(sent('POST /categories')[1]!.body).toEqual({ name: 'Bonus', kind: 'INCOME', icon: 'LABEL' })
    await press('Archive Makan')
    await press('Use Pets again')
    expect([sent('PATCH /categories/food')[1]!.body, sent('PATCH /categories/pets')[0]!.body]).toEqual([{ archived: true }, { archived: false }])
  })
})
