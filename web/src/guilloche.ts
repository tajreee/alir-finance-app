/**
 * The fine line patterns of a banknote ("guilloche"), as paths for an SVG. One wave is drawn many
 * times and shifted a little each time. Where the lines cross, a flower or a woven band appears.
 */
type Point = [x: number, y: number]

export interface RosetteShape {
  lines: number
  petals: number
  /** How deep the wave goes, and where its middle is, both as a part of the radius. */
  depth?: number
  middle?: number
}

/** A flower around the point 0,0. Its petals reach at most to radius * (middle + 1.25 * depth). */
export function rosette(radius: number, { lines, petals, depth = 0.34, middle = 0.62 }: RosetteShape): string {
  const steps = petals * 7
  return range(lines)
    .map((line) => {
      const shift = (2 * Math.PI * line) / lines
      return curve(
        range(steps).map((step) => {
          const t = (2 * Math.PI * step) / steps
          const r = radius * (middle + depth * Math.cos(petals * t + shift) * (1 - 0.25 * Math.cos(2 * petals * t)))
          return [r * Math.cos(t), r * Math.sin(t)]
        }),
        true,
      )
    })
    .join('')
}

/** Woven waves from left to right, around the height 0. */
export function ribbon(width: number, height: number, lines: number, waves: number): string {
  const steps = waves * 16
  return range(lines)
    .map((line) => {
      const shift = (Math.PI * line) / lines
      return curve(
        range(steps + 1).map((step) => {
          const t = (2 * Math.PI * step) / steps
          const wave = Math.sin(waves * t + shift * 2) * (0.55 + 0.45 * Math.sin(t / 2 + shift))
          return [(width * step) / steps, height * (wave + (line - lines / 2) * 0.06)]
        }),
        false,
      )
    })
    .join('')
}

/** A smooth line through all points (a Catmull-Rom spline, written as Bézier curves). */
function curve(points: Point[], closed: boolean): string {
  const count = points.length
  const at = (i: number) => points[closed ? (i + count) % count : Math.min(Math.max(i, 0), count - 1)]!
  let path = `M${round(at(0)[0])} ${round(at(0)[1])}`
  for (let i = 0; i < (closed ? count : count - 1); i++) {
    const [before, from, to, after] = [at(i - 1), at(i), at(i + 1), at(i + 2)]
    const numbers = [
      from[0] + (to[0] - before[0]) / 6,
      from[1] + (to[1] - before[1]) / 6,
      to[0] - (after[0] - from[0]) / 6,
      to[1] - (after[1] - from[1]) / 6,
      to[0],
      to[1],
    ]
    path += `C${numbers.map(round).join(' ')}`
  }
  return closed ? path + 'Z' : path
}

const range = (count: number) => Array.from({ length: count }, (_, i) => i)
const round = (value: number) => Math.round(value * 10) / 10
