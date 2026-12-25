import { expect, it } from 'vitest'

import { change, rupiah, short, tidy, toSen, toText } from '@/money'

const plain = (text: string) => text.replaceAll('\u00a0', ' ')

it.each([
  [0, 'Rp 0'],
  [5_000_000, 'Rp 50.000'],
  [125_000_050, 'Rp 1.250.000,50'],
  [5, 'Rp 0,05'],
  [-267_700_000, '−Rp 2.677.000'],
  [100_000_000_000_000, 'Rp 1.000.000.000.000'],
])('writes %d sen as %s', (sen, text) => expect(plain(rupiah(sen))).toBe(text))

it('shows a plus only for more', () => {
  expect([100, 0, -100].map((sen) => plain(change(sen)))).toEqual(['+Rp 1', 'Rp 0', '−Rp 1'])
})

it.each([
  [0, '0'],
  [2_000_000_000, '20M'],
  [150_000_000_00, '150M'],
  [250_000_000, '2,5M'],
  [-50_000_000, '−500K'],
  [120_000_000_000, '1,2B'],
])('shortens %d sen to %s', (sen, text) => expect(short(sen)).toBe(text))

it.each([
  ['', ''],
  ['8', '8'],
  ['8500', '8.500'],
  ['85.0000', '850.000'],
  ['Rp 1.250.000', '1.250.000'],
  ['007', '7'],
  ['0', '0'],
  ['85,', '85,'],
  ['85,5', '85,5'],
  ['85,50', '85,50'],
  ['85,000', '85.000'], // English
  ['1,250,000', '1.250.000'], // English
  ['-500', '500'],
  ['abc', ''],
  [',5', ''],
  ['9999999999999', '999.999.999.999'],
])('tidies "%s" to "%s"', (typed, text) => expect(tidy(typed)).toBe(text))

it('gives the same result when an English amount is typed one key after the other', () => {
  let text = ''
  for (const key of '1,250,000') text = tidy(text + key)
  expect(text).toBe('1.250.000')
})

it.each([
  ['', 0],
  ['85.000', 8_500_000],
  ['85.000,5', 8_500_050],
  ['85.000,05', 8_500_005],
  ['85,', 8_500],
])('reads "%s" as %d sen', (text, sen) => expect(toSen(text)).toBe(sen))

it('does not change an amount that is only opened and saved', () => {
  for (const sen of [1, 99, 100, 101, 8_500_050, 1_234_567_890, 99_999_999_999_999]) expect(toSen(tidy(toText(sen)))).toBe(sen)
})
