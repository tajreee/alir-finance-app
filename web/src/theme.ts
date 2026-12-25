import { computed, readonly, ref } from 'vue'

import { read, write } from '@/storage'

/** "system" follows the computer. It is the default and is never stored. */
export type Theme = 'system' | 'light' | 'dark'

const KEY = 'alir.theme' // also read by the script in index.html
const computerIsDark = window.matchMedia('(prefers-color-scheme: dark)')

const chosen = ref<Theme>('system')
const computer = ref<'light' | 'dark'>(computerIsDark.matches ? 'dark' : 'light')
/** What is on the screen now. */
const shown = computed(() => (chosen.value === 'system' ? computer.value : chosen.value))

function apply(value: string | null) {
  chosen.value = value === 'light' || value === 'dark' ? value : 'system'
  const meta = document.querySelector<HTMLMetaElement>('meta[name="color-scheme"]')
  if (meta) meta.content = chosen.value === 'system' ? 'light dark' : chosen.value // tokens.css follows this
}

function setTheme(theme: Theme) {
  write(KEY, theme === 'system' ? null : theme)
  apply(theme)
}

/** Switches to the opposite of what is on the screen. If the computer uses that anyway, follow it again. */
function toggle() {
  const next = shown.value === 'dark' ? 'light' : 'dark'
  setTheme(next === computer.value ? 'system' : next)
}

apply(read(KEY))
computerIsDark.addEventListener('change', (event) => (computer.value = event.matches ? 'dark' : 'light'))
// Another tab changed it. The key is null when everything was cleared.
window.addEventListener('storage', (event) => {
  if (event.key === KEY || event.key === null) apply(read(KEY))
})

export function useTheme() {
  return { chosen: readonly(chosen), computer: readonly(computer), shown, toggle, setTheme }
}
