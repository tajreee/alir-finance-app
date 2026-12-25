/**
 * Talks to the gateway.
 *
 * The access token is kept only in memory: JavaScript from an attacker could read localStorage. The
 * refresh token is in a cookie that JavaScript cannot see at all. After a reload the memory is empty,
 * and the cookie gives us a new access token.
 */

const TIMEOUT = 15_000 // a little longer than the gateway waits for a service
const EARLY = 30_000 // get a new token before the old one expires on its way

/** What went wrong, in words that can be shown to the user. */
export class ApiError extends Error {
  constructor(
    /** The HTTP status, or 0 if the server did not answer at all. */
    readonly status: number,
    message: string,
    /** One message per invalid field. */
    readonly fields: Record<string, string> = {},
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

interface AccessToken {
  accessToken: string
  expiresIn: number
}

interface Options {
  body?: unknown
  /** False for requests that need no login. */
  auth?: boolean
  /** The server carries out requests with the same key only once, so repeating one is safe. */
  idempotencyKey?: string
}

let token: { value: string; expiresAt: number } | null = null
let refreshing: Promise<boolean> | null = null
let onSessionEnd = () => {}

/** Is called when the session has ended and the user must log in again. */
export function whenSessionEnds(callback: () => void) {
  onSessionEnd = callback
}

export function forgetToken() {
  token = null
}

export async function login(email: string, password: string) {
  remember(await send<AccessToken>('POST', '/auth/login', { email, password }))
}

/** Sends a request and returns the answer. Throws an ApiError if anything goes wrong. */
export async function request<T>(method: string, path: string, { body, auth = true, idempotencyKey }: Options = {}): Promise<T> {
  if (!auth) return send<T>(method, path, body)
  if (!token || Date.now() > token.expiresAt - EARLY) await refreshOrEnd()
  try {
    return await send<T>(method, path, body, token!.value, idempotencyKey)
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 401) throw error
    // Refused before anything was done, so sending it again is safe.
    await refreshOrEnd()
    return send<T>(method, path, body, token!.value, idempotencyKey)
  }
}

async function refreshOrEnd() {
  if (await refresh()) return
  onSessionEnd()
  throw new ApiError(401, 'Please log in again.')
}

/**
 * Gets a new access token. Returns false if the session has ended.
 *
 * A refresh token works only once: using it twice looks like theft, and the server ends the session.
 * So only one refresh may run at a time, in this tab (the shared promise) and in all others (the lock).
 */
export function refresh(): Promise<boolean> {
  refreshing ??= navigator.locks
    .request('alir.refresh', async () => {
      try {
        remember(await send<AccessToken>('POST', '/auth/refresh'))
        return true
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) {
          token = null
          return false
        }
        throw error // the server is not available, but the session may still be fine
      }
    })
    .finally(() => (refreshing = null))
  return refreshing
}

function remember(answer: AccessToken) {
  token = { value: answer.accessToken, expiresAt: Date.now() + answer.expiresIn * 1000 }
}

async function send<T>(method: string, path: string, body?: unknown, accessToken?: string, idempotencyKey?: string): Promise<T> {
  const headers = new Headers()
  if (body !== undefined) headers.set('Content-Type', 'application/json')
  if (accessToken) headers.set('Authorization', `Bearer ${accessToken}`)
  if (idempotencyKey) headers.set('Idempotency-Key', idempotencyKey)
  let response: Response
  try {
    response = await fetch(`/api/v1${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: AbortSignal.timeout(TIMEOUT),
    })
  } catch {
    throw new ApiError(0, 'The server did not answer. Please try again in a moment.')
  }
  if (!response.ok) throw await toError(response)
  return (response.status === 204 ? undefined : await response.json()) as T
}

/** The services describe errors in the RFC 9457 format. Something in between may answer without it. */
async function toError(response: Response): Promise<ApiError> {
  const problem = (await response.json().catch(() => ({}))) as {
    detail?: string
    errors?: { field: string; message: string }[]
  }
  let message = problem.detail ?? 'Something went wrong. Please try again.'
  const wait = Number(response.headers.get('Retry-After'))
  if (response.status === 429 && wait > 60) message = `Too many attempts. Please try again in ${Math.ceil(wait / 60)} minutes.`
  return new ApiError(response.status, message, Object.fromEntries((problem.errors ?? []).map((e) => [e.field, e.message])))
}
