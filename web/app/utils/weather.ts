import type { Weather } from '~/types/api'

type Values = (number | null)[]

const MAX_GAP = 3 * 3600

/**
 * Puts the hourly outdoor temperature on the scale's time axis, so the legend shows all
 * temperatures at once. Hours without a scale reading are added as their own points.
 */
export function mergeOutdoor(ts: number[], cell: Values, box: Values, weather: Pick<Weather, 'ts' | 't'> | null) {
  if (!weather) return { ts, cell, box, outdoor: [] as Values }
  const w = weather.ts.flatMap((at, i) => weather.t[i] == null ? [] : [{ at, t: weather.t[i]! }])

  const points: { at: number, i: number }[] = ts.map((at, i) => ({ at, i }))
  let k = 0
  for (const { at } of w) {
    while (k < ts.length && ts[k]! < at - 3600) k++
    if (k >= ts.length || ts[k]! > at + 3600) points.push({ at, i: -1 })
  }
  points.sort((a, b) => a.at - b.at)

  let j = 0
  const outdoor = points.map(({ at }) => {
    while (j < w.length && w[j]!.at < at) j++
    const next = w[j]
    if (next?.at === at) return next.t
    const prev = w[j - 1]
    if (!prev || !next || next.at - prev.at > MAX_GAP) return null
    return prev.t + (next.t - prev.t) * (at - prev.at) / (next.at - prev.at)
  })
  const pick = (values: Values) => points.map(p => p.i < 0 ? null : values[p.i] ?? null)
  return { ts: points.map(p => p.at), cell: pick(cell), box: pick(box), outdoor }
}

/** Rain by hour for periods up to a week, by local day for longer ones. Null without rain data. */
export function rainColumns(weather: Pick<Weather, 'ts' | 'rain'>, days: number) {
  const daily = days > 7
  const sums = new Map<number, number>()
  weather.ts.forEach((at, i) => {
    const mm = weather.rain[i]
    if (mm == null) return
    const key = daily ? new Date(at * 1000).setHours(0, 0, 0, 0) / 1000 : at - at % 3600
    sums.set(key, (sums.get(key) ?? 0) + mm)
  })
  if (!sums.size) return null
  const mm = [...sums.values()]
  return { daily, ts: [...sums.keys()], mm, total: mm.reduce((a, b) => a + b, 0) }
}
