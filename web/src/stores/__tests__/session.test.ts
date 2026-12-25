import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, expect, it } from 'vitest'

import { ANA, noAnswer, server, token } from '@/__tests__/server'
import { forgetToken } from '@/api/client'
import { useSession } from '@/stores/session'

const HINT = 'alir.signed-in'
beforeEach(() => {
  forgetToken()
  setActivePinia(createPinia())
})

async function loggedIn(more = {}) {
  const calls = server({ 'POST /auth/login': token(), 'GET /users/me': { body: ANA }, ...more })
  const session = useSession()
  await session.login('ana@example.com', 'a long password')
  return { session, calls }
}

it('asks nothing for a new visitor', async () => {
  const calls = server({})
  const session = useSession()
  await session.start()
  expect(calls).toEqual([])
  expect(session.user).toBeNull()
})

it('continues after a reload, and only once', async () => {
  localStorage.setItem(HINT, 'yes')
  const calls = server({ 'POST /auth/refresh': token(), 'GET /users/me': { body: ANA } })
  const session = useSession()
  await Promise.all([session.start(), session.start()])
  expect(session.user).toEqual(ANA)
  expect(calls).toHaveLength(2)
})

it('forgets a session that has ended', async () => {
  localStorage.setItem(HINT, 'yes')
  server({ 'POST /auth/refresh': { status: 401, body: {} } })
  const session = useSession()
  await session.start()
  expect(session).toMatchObject({ user: null, unavailable: false })
  expect(localStorage.getItem(HINT)).toBeNull()
})

it('does not log out when the server is down', async () => {
  localStorage.setItem(HINT, 'yes')
  server({ 'POST /auth/refresh': noAnswer })
  const session = useSession()
  await session.start()
  expect(session.unavailable).toBe(true)
  expect(localStorage.getItem(HINT)).toBe('yes')
})

it('logs out', async () => {
  const { session } = await loggedIn({ 'POST /auth/logout': { status: 204 } })
  expect(session.user).toEqual(ANA)
  await session.logout()
  expect(session.user).toBeNull()
  expect(localStorage.getItem(HINT)).toBeNull()
})

it('stays logged in when the logout did not reach the server', async () => {
  const { session } = await loggedIn({ 'POST /auth/logout': noAnswer })
  await expect(session.logout()).rejects.toMatchObject({ status: 0 })
  expect(session.user).toEqual(ANA)
})

it('notices a logout in another tab', async () => {
  const { session } = await loggedIn()
  localStorage.removeItem(HINT)
  window.dispatchEvent(new StorageEvent('storage', { key: HINT, newValue: null }))
  expect(session.user).toBeNull()
})
