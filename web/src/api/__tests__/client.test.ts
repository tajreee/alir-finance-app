import { beforeEach, describe, expect, it, vi } from 'vitest'

import { noAnswer, server, token } from '@/__tests__/server'

// The client keeps the token in the module, so every test gets a new copy.
let client: typeof import('@/api/client')
beforeEach(async () => {
  vi.resetModules()
  client = await import('@/api/client')
})

const ok = { body: { done: true } }
const unauthorized = { status: 401, body: { detail: 'Invalid access token.' } }

describe('tokens', () => {
  it('sends the access token and stores it nowhere', async () => {
    const calls = server({ 'POST /auth/login': token('secret'), 'GET /a': ok })
    await client.login('ana@example.com', 'a long password')
    expect(await client.request('GET', '/a')).toEqual({ done: true })
    expect(calls[1]).toMatchObject({ name: 'GET /a', authorization: 'Bearer secret' })
    expect(JSON.stringify({ ...localStorage, ...sessionStorage }) + document.cookie).not.toContain('secret')
  })

  it('refreshes only once for many requests at the same time', async () => {
    const calls = server({ 'POST /auth/refresh': token(), 'GET /a': ok, 'GET /b': ok, 'GET /c': ok })
    await Promise.all([client.request('GET', '/a'), client.request('GET', '/b'), client.request('GET', '/c')])
    expect(calls.filter((call) => call.name === 'POST /auth/refresh')).toHaveLength(1)
  })

  it('takes the lock that all tabs share', async () => {
    const lock = vi.spyOn(navigator.locks, 'request')
    server({ 'POST /auth/refresh': token() })
    await client.refresh()
    expect(lock).toHaveBeenCalledWith('alir.refresh', expect.any(Function))
  })

  it('gets a new token shortly before the old one expires', async () => {
    const calls = server({ 'POST /auth/login': token('old', 20), 'POST /auth/refresh': token('new'), 'GET /a': ok })
    await client.login('ana@example.com', 'a long password')
    await client.request('GET', '/a')
    expect(calls.at(-1)).toMatchObject({ authorization: 'Bearer new' })
  })

  it('repeats a refused request once with a new token', async () => {
    const calls = server({ 'POST /auth/login': token('old'), 'POST /auth/refresh': token('new'), 'POST /a': [unauthorized, ok] })
    await client.login('ana@example.com', 'a long password')
    expect(await client.request('POST', '/a', { body: { amount: 1 } })).toEqual({ done: true })
    expect(calls.slice(1)).toEqual([
      { name: 'POST /a', authorization: 'Bearer old', body: { amount: 1 } },
      { name: 'POST /auth/refresh', authorization: null, body: undefined },
      { name: 'POST /a', authorization: 'Bearer new', body: { amount: 1 } },
    ])
  })

  it('does not repeat forever', async () => {
    const calls = server({ 'POST /auth/refresh': token(), 'GET /a': unauthorized })
    await expect(client.request('GET', '/a')).rejects.toMatchObject({ status: 401 })
    expect(calls.filter((call) => call.name === 'GET /a')).toHaveLength(2)
  })

  it('reports the end of the session', async () => {
    server({ 'POST /auth/refresh': unauthorized })
    const ended = vi.fn()
    client.whenSessionEnds(ended)
    await expect(client.request('GET', '/a')).rejects.toMatchObject({ status: 401 })
    expect(ended).toHaveBeenCalledOnce()
  })

  it.each([
    ['is broken', { status: 503, body: {} }],
    ['does not answer', noAnswer],
  ])('keeps the session when the server %s', async (_name, answer) => {
    server({ 'POST /auth/refresh': answer })
    const ended = vi.fn()
    client.whenSessionEnds(ended)
    await expect(client.request('GET', '/a')).rejects.toBeInstanceOf(client.ApiError)
    expect(ended).not.toHaveBeenCalled()
  })
})

describe('errors', () => {
  const send = () => client.request('POST', '/a', { auth: false })

  it('reads the message and the fields', async () => {
    server({ 'POST /a': { status: 400, body: { detail: 'Some fields are invalid.', errors: [{ field: 'email', message: 'is too long' }] } } })
    await expect(send()).rejects.toMatchObject({ status: 400, message: 'Some fields are invalid.', fields: { email: 'is too long' } })
  })

  it('understands an answer without a description', async () => {
    vi.stubGlobal('fetch', async () => new Response('<html>Bad gateway</html>', { status: 502 }))
    await expect(send()).rejects.toMatchObject({ status: 502, message: 'Something went wrong. Please try again.', fields: {} })
  })

  it('says how long to wait after too many attempts', async () => {
    server({ 'POST /a': { status: 429, headers: { 'Retry-After': '840' }, body: { detail: 'Too many requests.' } } })
    await expect(send()).rejects.toMatchObject({ message: 'Too many attempts. Please try again in 14 minutes.' })
  })

  it('says when there is no answer', async () => {
    server({ 'POST /a': noAnswer })
    await expect(send()).rejects.toMatchObject({ status: 0 })
  })

  it('accepts an answer without content', async () => {
    server({ 'POST /a': { status: 204 } })
    expect(await send()).toBeUndefined()
  })
})
