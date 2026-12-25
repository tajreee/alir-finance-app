import { expect, it } from 'vitest'

import { ribbon, rosette } from '@/guilloche'

const points = (path: string) => [...path.matchAll(/(-?[\d.]+) (-?[\d.]+)(?=[CZM]|$)/g)].map(([, x, y]) => [Number(x), Number(y)] as const)

it('keeps the flower inside its limit and closes every line', () => {
  const path = rosette(100, { lines: 4, petals: 6, depth: 0.3, middle: 0.6 })
  expect(path.match(/M/g)).toHaveLength(4)
  expect(path.match(/Z/g)).toHaveLength(4)
  expect(Math.max(...points(path).map(([x, y]) => Math.hypot(x, y)))).toBeLessThanOrEqual(97.6) // 60 + 1.25 * 30, and rounding
})

it('draws the band from edge to edge', () => {
  const x = points(ribbon(500, 20, 3, 4)).map(([x]) => x)
  expect([Math.min(...x), Math.max(...x)]).toEqual([0, 500])
})
