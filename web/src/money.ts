/**
 * Amounts are whole numbers of sen (Rp 1 = 100 sen), as in the services. Calculating with fractions
 * would slowly lose money: in JavaScript, 0.1 + 0.2 is not 0.3.
 */
const PER_RUPIAH = 100
const MOST_DIGITS = 12 // the ledger accepts up to Rp 1.000.000.000.000

/** For example "Rp 1.250.000", "−Rp 50.000" or "Rp 1.250,50". */
export function rupiah(sen: number): string {
  return `${sen < 0 ? '\u2212' : ''}Rp\u00a0${toText(Math.abs(sen))}`
}

/** Like rupiah(), but also shows a plus. */
export const change = (sen: number) => (sen > 0 ? '+' : '') + rupiah(sen)

/** For the scale of a chart, such as "20M" for 20 million. */
export function short(sen: number): string {
  const value = Math.abs(sen) / PER_RUPIAH
  const [divisor, unit] = value >= 1e9 ? [1e9, 'B'] : value >= 1e6 ? [1e6, 'M'] : value >= 1e3 ? [1e3, 'K'] : [1, '']
  return `${sen < 0 ? '\u2212' : ''}${String(Math.round((value / divisor) * 10) / 10).replace('.', ',')}${unit}`
}

/** What a form field shows for an amount, such as "1.250.000". */
export function toText(sen: number): string {
  const cents = sen % PER_RUPIAH
  return group(String(Math.floor(sen / PER_RUPIAH))) + (cents ? `,${String(cents).padStart(2, '0')}` : '')
}

/** Tidies what someone types into a field: "1250000" becomes "1.250.000". */
export function tidy(typed: string): string {
  let text = typed.replace(/[^\d,]/g, '')
  // Two digits after a comma are sen. More of them mean the English way of writing: 85,000.
  if (/,\d*,|,\d{3}/.test(text)) text = text.replaceAll(',', '')
  const [whole = '', cents] = text.split(',')
  const digits = whole.replace(/^0+(?=\d)/, '').slice(0, MOST_DIGITS)
  return group(digits) + (cents === undefined || digits === '' ? '' : `,${cents}`)
}

/** The amount in a tidy field. An empty field is 0. */
export function toSen(text: string): number {
  const [whole = '', cents = ''] = text.replaceAll('.', '').split(',')
  return Number(whole) * PER_RUPIAH + Number(cents.padEnd(2, '0'))
}

const group = (digits: string) => digits.replace(/\B(?=(\d{3})+$)/g, '.')
