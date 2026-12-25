import { expect, it } from 'vitest'

import { smooth, ticks } from '@/chart'

it.each([
  [[58, 12], [0, 20, 40, 60]],
  [[7], [0, 2, 4, 6, 8]],
  [[0, 0], [0]],
  [[-30, 45], [-40, -20, 0, 20, 40, 60]],
  [[-8, -3], [-8, -6, -4, -2, 0]],
])('chooses round numbers for %j', (values, expected) => expect(ticks(values).map((n) => n + 0)).toEqual(expected))

it('never swings above or below the values', () => {
  const path = smooth([[0, 10], [10, 10], [20, 90], [30, 90], [40, 20]])
  const y = [...path.matchAll(/(-?[\d.]+) (-?[\d.]+)/g)].map((m) => Number(m[2]))
  expect([Math.min(...y), Math.max(...y)]).toEqual([10, 90])
})
