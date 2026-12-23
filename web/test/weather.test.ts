import { expect, test } from 'bun:test'
import { mergeOutdoor, rainColumns } from '../app/utils/weather'

const H = 3600

test('outdoor temperature is interpolated onto scale readings', () => {
  const r = mergeOutdoor([H, H + 1800], [1, 2], [3, 4], { ts: [H, 2 * H], t: [10, 20] })
  expect(r).toEqual({ ts: [H, H + 1800], cell: [1, 2], box: [3, 4], outdoor: [10, 15] })
})

test('hours without a scale reading become their own points, long gaps stay empty', () => {
  const r = mergeOutdoor([10 * H], [5], [], { ts: [H, 20 * H], t: [1, 2] })
  expect(r).toEqual({ ts: [H, 10 * H, 20 * H], cell: [null, 5, null], box: [null, null, null], outdoor: [1, null, 2] })
})

test('without a scale the weather still draws', () => {
  expect(mergeOutdoor([], [], [], { ts: [H], t: [3] }).outdoor).toEqual([3])
})

test('rain is summed by day only for long periods', () => {
  const noon = new Date(2026, 4, 1, 12).getTime() / 1000
  const w = { ts: [noon + 3000, noon + H + 3000, noon + 24 * H], rain: [1, 2, null] }
  expect(rainColumns(w, 7)).toEqual({ daily: false, ts: [noon, noon + H], mm: [1, 2], total: 3 })
  expect(rainColumns(w, 30)).toEqual({ daily: true, ts: [noon - 12 * H], mm: [3], total: 3 })
  expect(rainColumns({ ts: [noon], rain: [null] }, 7)).toBeNull()
})
