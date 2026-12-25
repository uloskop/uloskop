import { expect, test } from 'bun:test'
import { readOffer } from '../../scripts/check-prices'
import { inKc, localParts, parts, tools } from '../app/data/parts'

test('reads price and stock from product pages', () => {
  expect(readOffer('{"price":47,"availability":"http://schema.org/InStock"}')).toEqual({ price: 47, stock: 'InStock' })
  expect(readOffer('<meta itemprop="price" content="120.00"><link href="https://schema.org/OutOfStock">')).toEqual({ price: 120, stock: 'OutOfStock' })
  expect(readOffer('<h1>nic</h1>')).toEqual({ price: undefined, stock: undefined })
})

test('the English list never falls back to Czech shops', () => {
  const shops = localParts(tools, true).flatMap(p => p.links ?? []).map(l => l.shop)
  expect(shops).not.toContain('Alza')
  expect(shops).not.toContain('Hadex')
})

test('at most three shops per part, cheapest first', () => {
  for (const p of [...parts, ...tools, ...localParts([...parts, ...tools], true)]) {
    const sums = new Map<string, number>()
    for (const l of p.links ?? []) sums.set(l.shop, (sums.get(l.shop) ?? 0) + (inKc(l) || Infinity))
    expect(sums.size).toBeLessThanOrEqual(3)
    expect([...sums.values()]).toEqual([...sums.values()].sort((a, b) => (a === b ? 0 : a - b)))
  }
})
