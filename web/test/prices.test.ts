import { expect, test } from 'bun:test'
import { readOffer } from '../../scripts/check-prices'
import { localParts, parts, promptUrl, tools } from '../app/data/parts'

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

test('one shop per part, on the English page at most two', () => {
  const shops = (p: typeof parts[number]) => new Set(p.links?.map(l => l.shop)).size
  for (const p of [...parts, ...tools]) expect(shops(p)).toBeLessThanOrEqual(1)
  for (const p of localParts([...parts, ...tools], true)) expect(shops(p)).toBeLessThanOrEqual(2)
})

test('Amazon affiliate links carry the tag and no typed-in price', () => {
  for (const l of [...parts, ...tools, ...localParts([...parts, ...tools], true)].flatMap(p => p.links ?? []).filter(l => l.shop.startsWith('Amazon')))
    expect([l.url.endsWith('?tag=uloskop-21'), l.affiliate, l.price]).toEqual([true, true, undefined])
})

test('the prompt shows the plain address first, our links labelled and no Amazon tag', () => {
  const url = (id: string, en: boolean, shop: string) => promptUrl(localParts([...parts, ...tools], en).find(p => p.id === id)!.links!.find(l => l.shop === shop)!, en)
  expect(url('vaha', false, 'expondo')).toMatch(/^https:\/\/www\.expondo\.cz\/\S+ \(affiliate odkaz: https:\/\/affiliateport\.\S+a=8660\S+\)$/)
  expect(url('panel', true, 'AliExpress')).toMatch(/^https:\/\/www\.aliexpress\.com\/\S+ \(affiliate link: https:\/\/affiliateport\.\S+a=8660\S+\)$/)
  for (const en of [true, false])
    for (const l of localParts([...parts, ...tools], en).flatMap(p => p.links ?? [])) expect(promptUrl(l, en)).not.toContain('tag=')
})
