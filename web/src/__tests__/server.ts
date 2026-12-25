import { vi } from 'vitest'

interface Answer {
  status?: number
  body?: unknown
  headers?: Record<string, string>
}
type Answers = Record<string, Answer | Answer[] | (() => never)>

export const ANA = { id: '1', email: 'ana@example.com', displayName: 'Ana', currency: 'IDR', timezone: 'Asia/Jakarta', createdAt: '2026-12-25T00:00:00Z' }
export const token = (value = 'token-1', expiresIn = 900) => ({ body: { accessToken: value, tokenType: 'Bearer', expiresIn } })

/**
 * Replaces the network. The key is "METHOD /path". A list gives one answer after the other, and the
 * last one again and again. Returns all calls. A request that no test expects fails.
 */
export function server(answers: Answers) {
  const calls: { name: string; authorization: string | null; body: unknown }[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit) => {
    const name = `${init.method} ${url.replace('/api/v1', '')}`
    calls.push({ name, authorization: new Headers(init.headers).get('Authorization'), body: init.body ? JSON.parse(init.body as string) : undefined })
    const found = answers[name]
    if (!found) throw new Error(`unexpected request: ${name}`)
    if (typeof found === 'function') return found()
    const answer = Array.isArray(found) ? (found.length > 1 ? found.shift()! : found[0]!) : found
    return new Response(answer.body === undefined ? null : JSON.stringify(answer.body), { status: answer.status ?? 200, headers: answer.headers })
  })
  return calls
}

export const noAnswer = () => {
  throw new TypeError('Failed to fetch')
}
