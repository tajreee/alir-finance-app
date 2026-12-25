import { beforeEach, vi } from 'vitest'

// What a browser has and jsdom does not.
vi.stubGlobal('matchMedia', () => new EventTarget())
Object.defineProperty(navigator, 'locks', { value: { request: (_name: string, work: () => unknown) => Promise.resolve().then(work) } })

beforeEach(() => localStorage.clear())
