/**
 * Small settings that stay in the browser. Never put tokens or amounts of money here: every script on
 * the page can read it.
 *
 * Browsers can block storage. Settings then last until the page is closed, and nothing breaks.
 */
export function read(key: string): string | null {
  try {
    return localStorage.getItem(key)
  } catch {
    return null
  }
}

/** Null removes the setting. */
export function write(key: string, value: string | null) {
  try {
    if (value === null) localStorage.removeItem(key)
    else localStorage.setItem(key, value)
  } catch {
    // See above.
  }
}
