import { defineStore } from 'pinia'
import { ref } from 'vue'

import { forgetToken, login as getToken, refresh, request, whenSessionEnds } from '@/api/client'
import type { components } from '@/api/user-service'
import { read, write } from '@/storage'

export type User = components['schemas']['User']
export type Registration = components['schemas']['RegisterRequest']

/**
 * Only says that there may be a session, so that a new visitor does not cause a pointless request.
 * It contains nothing secret.
 */
const HINT = 'alir.signed-in'

export const useSession = defineStore('session', () => {
  const user = ref<User | null>(null)
  /** The server could not tell us whether there is a session. */
  const unavailable = ref(false)
  let starting: Promise<void> | null = null

  /** Continues the session after a reload. Runs once, however often it is called. */
  function start(): Promise<void> {
    starting ??= resume()
    return starting
  }

  async function resume() {
    if (!read(HINT)) return
    try {
      if (await refresh()) await loadUser()
      else end()
    } catch {
      // If the session had ended, the hint would be gone.
      unavailable.value = read(HINT) !== null
    }
  }

  async function loadUser() {
    user.value = await request<User>('GET', '/users/me')
    write(HINT, 'yes')
  }

  async function login(email: string, password: string) {
    await getToken(email, password)
    await loadUser()
  }

  /** Creates the account. It does not log in. */
  async function register(registration: Registration) {
    await request<User>('POST', '/auth/register', { body: registration, auth: false })
  }

  async function change(profile: { displayName: string; timezone: string }) {
    user.value = await request<User>('PATCH', '/users/me', { body: profile })
  }

  /** Throws if the server did not answer: the session is then still open, and the user should know. */
  async function logout() {
    await request('POST', '/auth/logout', { auth: false })
    end()
  }

  function end() {
    forgetToken()
    user.value = null
    write(HINT, null) // other tabs notice this, see below
  }

  whenSessionEnds(end)
  window.addEventListener('storage', (event) => {
    if ((event.key === HINT || event.key === null) && read(HINT) === null && user.value) end()
  })

  return { user, unavailable, start, login, register, change, logout }
})
