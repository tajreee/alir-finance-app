import { ref } from 'vue'

import { read, write } from '@/storage'

const KEY = 'alir.no-shortcut'

/** Whether N starts a new transaction. It can be turned off, because someone who dictates text would press it by accident. */
export const shortcut = ref(read(KEY) === null)

export function setShortcut(on: boolean) {
  shortcut.value = on
  write(KEY, on ? null : 'yes')
}

/** Whether a key press means "new transaction", and not a letter of a text. */
export function isShortcut(event: KeyboardEvent): boolean {
  const target = event.target as HTMLElement
  return shortcut.value && event.key.toLowerCase() === 'n' && !event.ctrlKey && !event.metaKey && !event.altKey && !event.repeat && !target.closest('input, select, textarea, dialog') && !document.querySelector('dialog[open]')
}
