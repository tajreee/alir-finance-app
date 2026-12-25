import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import App from '@/App.vue'
import { ANA, server, token } from '@/__tests__/server'
import { forgetToken } from '@/api/client'
import { newRouter } from '@/router'

enableAutoUnmount(afterEach)
beforeEach(forgetToken)

async function open(path: string, answers: Parameters<typeof server>[0] = {}) {
  const calls = server(answers)
  const history = createMemoryHistory()
  history.replace(path) // the address in the browser when the app starts
  const router = newRouter(history)
  const page = mount(App, { global: { plugins: [createPinia(), router] }, attachTo: document.body })
  await router.isReady()
  await flushPromises()
  const fill = async (values: Record<string, string>) => {
    for (const [name, value] of Object.entries(values)) await page.get(`#${name}`).setValue(value)
  }
  const submit = async () => {
    await page.get('form').trigger('submit')
    await flushPromises()
  }
  return { page, router, calls, fill, submit }
}

describe('login', () => {
  const answers = { 'POST /auth/login': token(), 'GET /users/me': { body: ANA } }

  it('opens the page that was asked for', async () => {
    const { router, calls, fill, submit } = await open('/reports', answers)
    await fill({ email: ' ana@example.com ', password: ' spaces are part of it ' })
    await submit()
    expect(calls[0]!.body).toEqual({ email: 'ana@example.com', password: ' spaces are part of it ' })
    await vi.waitFor(() => expect(router.currentRoute.value.path).toBe('/reports'), 5000) // the page is loaded first
  })

  it('checks the fields first and moves to the first problem', async () => {
    const { page, calls, submit } = await open('/login')
    await submit()
    expect(calls.filter((call) => call.name === 'POST /auth/login')).toEqual([])
    expect(page.get('#email-error').text()).toContain('Enter an email address')
    expect(page.get('#password').attributes('aria-describedby')).toBe('password-error')
    expect(document.activeElement?.id).toBe('email')
  })

  it('shows the answer of the server and keeps what was typed', async () => {
    const { page, fill, submit } = await open('/login', { 'POST /auth/login': { status: 401, body: { detail: 'Wrong email or password.' } } })
    await fill({ email: 'ana@example.com', password: 'wrong' })
    await submit()
    expect(page.get('[role=alert]').text()).toBe('Wrong email or password.')
    expect((page.get('#email').element as HTMLInputElement).value).toBe('ana@example.com')
  })

  it('sends a double click only once', async () => {
    const { page, calls, fill } = await open('/login', answers)
    await fill({ email: 'ana@example.com', password: 'a long password' })
    await Promise.all([page.get('form').trigger('submit'), page.get('form').trigger('submit')])
    await flushPromises()
    expect(calls.filter((call) => call.name === 'POST /auth/login')).toHaveLength(1)
  })

  it('can show the password', async () => {
    const { page } = await open('/login')
    await page.get('[aria-label="Show password"]').trigger('click')
    expect(page.get('#password').attributes('type')).toBe('text')
  })
})

describe('registration', () => {
  const values = { displayName: 'Ana', email: 'ana@example.com', password: 'a long password', timezone: 'Asia/Makassar' }

  it('creates the account and logs in', async () => {
    const { page, calls, fill, submit } = await open('/register', { 'POST /auth/register': { status: 201, body: ANA }, 'POST /auth/login': token(), 'GET /users/me': { body: ANA } })
    await fill(values)
    await submit()
    expect(calls[0]!.body).toEqual({ ...values, currency: 'IDR' })
    await vi.waitFor(() => expect(page.get('h1').text()).toBe('Welcome, Ana'), 5000)
  })

  it('explains a password that is too short', async () => {
    const { page, calls, fill, submit } = await open('/register')
    await fill({ ...values, password: '123456789' })
    await submit()
    expect(calls).toEqual([])
    expect(page.get('#password-error').text()).toBe('Use at least 12 characters. You have 9.')
  })

  it('says next to the field that the address is taken', async () => {
    const { page, fill, submit } = await open('/register', { 'POST /auth/register': { status: 409, body: { detail: 'Already registered.' } } })
    await fill(values)
    await submit()
    expect(page.get('#email-error').text()).toContain('already has an account')
  })

  it('shows errors of single fields from the server', async () => {
    const { page, fill, submit } = await open('/register', { 'POST /auth/register': { status: 400, body: { detail: 'Invalid.', errors: [{ field: 'timezone', message: 'Unknown time zone.' }] } } })
    await fill(values)
    await submit()
    expect(page.get('#timezone-error').text()).toBe('Unknown time zone.')
  })

  it('goes to the login if only the login failed', async () => {
    const { page, router, fill, submit } = await open('/register', { 'POST /auth/register': { status: 201, body: ANA }, 'POST /auth/login': { status: 503, body: {} } })
    await fill(values)
    await submit()
    expect(router.currentRoute.value.name).toBe('login')
    expect(page.text()).toContain('Your account is ready')
  })
})

it('says when the server does not answer', async () => {
  localStorage.setItem('alir.signed-in', 'yes')
  const { page } = await open('/', { 'POST /auth/refresh': { status: 502, body: {} } })
  expect(page.get('h1').text()).toBe('The server does not answer')
})
