import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import App from '@/App.vue'
import { ACCOUNTS, ANA, CATEGORIES, noAnswer, server, token, transaction } from '@/__tests__/server'
import { forgetToken } from '@/api/client'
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
    expect(sent('POST /accounts')[0]!.body).toEqual({ name: 'Mandiri card', type: 'CREDIT_CARD', openingBalance: -267_700_000 })
    expect(page.find('dialog').exists()).toBe(false)
  })

  it('does not send minus zero for a new card', async () => {
    const { page, press, sent } = await open('/accounts?add=yes', { 'POST /accounts': { status: 201, body: ACCOUNTS[0] } })
    await page.get('#name').setValue('Card')
    await page.get('#accountType').setValue('LOAN')
    await press('Add account')
    expect(sent('POST /accounts')[0]!.body).toMatchObject({ openingBalance: 0 })
  })

  it('warns that a lost answer may mean a second account', async () => {
    const { page, press, sent, text } = await open('/accounts?add=yes', { 'POST /accounts': noAnswer })
    await page.get('#name').setValue('BCA')
    await press('Add account')
    expect(text('dialog [role=alert]')).toContain('it may have been added')
    expect(sent('GET /accounts')).toHaveLength(2)
  })

  it('renames and archives', async () => {
    const { page, press, sent } = await open('/accounts', { 'PATCH /accounts/bca': { body: ACCOUNTS[0] } })
    await press('Change BCA, Rp 100.000')
    await page.get('#name').setValue('BCA main')
    await press('Save name')
    await press('Change BCA, Rp 100.000')
    await press('Archive')
    expect(sent('PATCH /accounts/bca').map((call) => call.body)).toEqual([{ name: 'BCA main' }, { archived: true }])
  })
})
