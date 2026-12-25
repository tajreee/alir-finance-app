import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import { ANA, server } from '@/__tests__/server'
import { newRouter, nextPage } from '@/router'
import { useSession } from '@/stores/session'

beforeEach(() => {
  setActivePinia(createPinia())
  server({})
})

async function open(path: string) {
  const router = newRouter(createMemoryHistory())
  await router.push(path)
  return router.currentRoute.value
}

it.each(['/', '/transactions', '/accounts', '/budgets', '/reports', '/recurring', '/settings'])('needs a login for %s', async (path) => {
  expect((await open(path)).name).toBe('login')
})

it('remembers the page for after the login', async () => {
  expect((await open('/reports?year=2026')).query).toEqual({ next: '/reports?year=2026' })
})

it.each(['/login', '/register'])('skips %s when logged in', async (path) => {
  useSession().user = ANA
  expect((await open(path)).name).toBe('overview')
})

it('sets the title of the tab', async () => {
  await open('/register')
  expect(document.title).toBe('Create an account - Alir')
})

it('shows a page for unknown addresses', async () => {
  expect((await open('/nothing/here')).name).toBe('not-found')
})

it.each([
  ['/reports?year=2026', '/reports?year=2026'],
  [undefined, '/'],
  [['/a', '/b'], '/'],
  ['https://evil.example', '/'],
  ['//evil.example', '/'],
  ['/\\evil.example', '/'],
  ['javascript:alert(1)', '/'],
])('after the login, %s leads to %s', (next, page) => {
  expect(nextPage(next)).toBe(page)
})
