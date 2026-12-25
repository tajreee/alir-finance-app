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
HTMLElement.prototype.hidePopover = () => {}
// jsdom does not calculate a layout, so every element is as large as the tiles on the overview.
vi.stubGlobal('ResizeObserver', class {
  constructor(private tell: (entries: unknown[]) => void) {}
  observe() {
    this.tell([{ contentRect: { width: 704, height: 288 } }])
  }
  disconnect() {}
})
