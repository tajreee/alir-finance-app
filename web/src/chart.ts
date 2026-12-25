/** Round numbers for the scale of a chart, from below the lowest value (or 0) to above the highest. */
export function ticks(values: number[], most = 4): number[] {
  const low = Math.min(0, ...values)
  const high = Math.max(0, ...values)
  if (low === high) return [0]
  const rough = (high - low) / most
  const power = 10 ** Math.floor(Math.log10(rough))
  const step = [1, 2, 5, 10].map((n) => n * power).find((n) => n >= rough)!
  const first = Math.floor(low / step)
  return Array.from({ length: Math.ceil(high / step) - first + 1 }, (_, i) => (first + i) * step)
}

/**
 * A smooth line through points with equal distance, for an SVG. It never swings above or below the
 * values (a "monotone" curve), so it does not show money that was never there.
 */
export function smooth(points: [x: number, y: number][]): string {
  if (points.length === 0) return ''
  const slopes = points.slice(1).map(([x, y], i) => (y - points[i]![1]) / (x - points[i]![0]))
  const tangents = points.map((_, i) => {
    const [before, after] = [slopes[i - 1], slopes[i]]
    if (before === undefined || after === undefined) return before ?? after ?? 0
    return before * after <= 0 ? 0 : (2 * before * after) / (before + after)
  })
  return points.reduce((path, [x, y], i) => {
    if (i === 0) return `M${x} ${y}`
    const [x0, y0] = points[i - 1]!
    const third = (x - x0) / 3
    return `${path}C${x0 + third} ${y0 + tangents[i - 1]! * third} ${x - third} ${y - tangents[i]! * third} ${x} ${y}`
  }, '')
}
