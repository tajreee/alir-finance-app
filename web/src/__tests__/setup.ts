import { beforeEach, vi } from 'vitest'

// What a browser has and jsdom does not.
vi.stubGlobal('matchMedia', () => new EventTarget())
Object.defineProperty(navigator, 'locks', { value: { request: (_name: string, work: () => unknown) => Promise.resolve().then(work) } })

beforeEach(() => localStorage.clear())

// jsdom knows <dialog>, but cannot open it.
HTMLDialogElement.prototype.showModal = function () {
  this.open = true
  this.querySelector<HTMLElement>('[autofocus]')?.focus()
}
HTMLDialogElement.prototype.close = function () {
  this.open = false
}
