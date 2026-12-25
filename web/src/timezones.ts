/** The time zone of this computer, such as "Asia/Jakarta". */
export const here = () => Intl.DateTimeFormat().resolvedOptions().timeZone

/** The zones of Indonesia first, then all others by name. `chosen` is always one of them. */
export function timezones(chosen = here()): { label: string; zones: { value: string; label: string }[] }[] {
  const indonesia = [
    { value: 'Asia/Jakarta', label: 'Jakarta (WIB)' },
    { value: 'Asia/Makassar', label: 'Makassar (WITA)' },
    { value: 'Asia/Jayapura', label: 'Jayapura (WIT)' },
  ]
  // The browser's list may leave out the zone that the computer itself uses, such as "UTC".
  const others = new Set([...Intl.supportedValuesOf('timeZone'), 'UTC', here(), chosen])
  for (const zone of indonesia) others.delete(zone.value)
  return [
    { label: 'Indonesia', zones: indonesia },
    { label: 'Other places', zones: [...others].sort().map((zone) => ({ value: zone, label: zone.replaceAll('_', ' ') })) },
  ]
}
