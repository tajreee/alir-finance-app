import { beforeEach, expect, it, vi } from 'vitest'

let computerIsDark: EventTarget & { matches?: boolean }
const meta = document.head.appendChild(document.createElement('meta'))
meta.name = 'color-scheme'

beforeEach(() => vi.resetModules())

async function load(computer: 'light' | 'dark', stored?: string) {
  if (stored) localStorage.setItem('alir.theme', stored)
  computerIsDark = Object.assign(new EventTarget(), { matches: computer === 'dark' })
  vi.stubGlobal('matchMedia', () => computerIsDark)
  return (await import('@/theme')).useTheme()
}
function computerChanges(theme: 'light' | 'dark') {
  computerIsDark.dispatchEvent(Object.assign(new Event('change'), { matches: theme === 'dark' }))
}

it('follows the computer at first', async () => {
  const theme = await load('dark')
  expect([theme.shown.value, meta.content]).toEqual(['dark', 'light dark'])
  computerChanges('light')
  expect(theme.shown.value).toBe('light')
})

it('remembers a choice, also when the computer changes', async () => {
  const theme = await load('light')
  theme.toggle()
  expect([meta.content, localStorage.getItem('alir.theme')]).toEqual(['dark', 'dark'])
  computerChanges('dark')
  computerChanges('light')
  expect(theme.shown.value).toBe('dark')
})

it('follows the computer again after switching back', async () => {
  const theme = await load('light', 'dark')
  theme.toggle()
  expect([theme.chosen.value, meta.content, localStorage.getItem('alir.theme')]).toEqual(['system', 'light dark', null])
})

it('takes over a change from another tab', async () => {
  const theme = await load('light')
  localStorage.setItem('alir.theme', 'dark')
  window.dispatchEvent(new StorageEvent('storage', { key: 'alir.theme' }))
  expect(theme.shown.value).toBe('dark')
})

it('ignores a stored value that makes no sense', async () => {
  expect((await load('light', 'purple')).chosen.value).toBe('system')
})
