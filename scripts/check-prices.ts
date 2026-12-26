// Compares prices and stock in web/app/data/parts.ts with the shops: bun scripts/check-prices.ts
// Fails only on a real change; shops that block scripts are listed as RUČNĚ (check by hand).
import { localParts, parts, tools } from '../web/app/data/parts'

export function readOffer(html: string) {
  const price = html.match(/"price"\s*:\s*"?([\d.]+)|itemprop="price"[^>]*content="([\d.]+)/)
  const stock = html.match(/schema\.org\/(InStock|OutOfStock|SoldOut|Discontinued|PreOrder|BackOrder)/)
  return { price: price ? Number(price[1] ?? price[2]) : undefined, stock: stock?.[1] }
}

if (import.meta.main) {
  const all = [...parts, ...tools]
  const links = [...all, ...localParts(all, true)].flatMap(p => (p.links ?? []).map(l => ({ ...l, id: p.id })))
    .filter((l, i, list) => list.findIndex(o => o.url === l.url) === i)
  const lastVisit = new Map<string, Promise<unknown>>()
  const rows = await Promise.all(links.filter(l => l.price).map(async (l) => {
    // One page per second from each shop: LaskaKit answers 429 to a burst.
    // AffiliatePort links carry the shop's address; go straight there so the check is not counted as a click.
    const page = new URL(l.url).searchParams.get('sub_id5') ?? l.url
    const host = new URL(page).host
    const turn = (lastVisit.get(host) ?? Promise.resolve()).then(() => Bun.sleep(1000))
    lastVisit.set(host, turn)
    await turn
    const where = `${l.id} / ${l.shop}${l.label ? ` ${l.label}` : ''}`
    try {
      const res = await fetch(page, { headers: { 'user-agent': 'Mozilla/5.0' }, signal: AbortSignal.timeout(20_000) })
      const { price, stock } = readOffer(await res.text())
      if (!res.ok || !price) return `RUČNĚ   ${where}: cenu nejde přečíst (${res.status}) ${l.url}`
      // Euro prices of Czech shops move with the exchange rate.
      if (Math.abs(price - l.price!) >= (l.currency === 'EUR' ? Math.max(0.1, l.price! * 0.05) : 0.5)) return `CENA    ${where}: ${l.price} → ${price} ${l.url}`
      const soldOut = /vyprodáno|sold out/.test(l.label ?? '')
      if (stock && (stock !== 'InStock') !== soldOut) return `SKLAD   ${where}: ${stock} ${l.url}`
    }
    catch (e) { return `RUČNĚ   ${where}: ${(e as Error).message} ${l.url}` }
  }))
  const found = rows.filter(Boolean)
  console.log(found.join('\n') || 'Vše sedí.')
  console.log(`Zkontrolováno ${rows.length} odkazů. Po opravě změňte i pricesChecked.`)
  const unreadable = found.filter(r => r!.startsWith('RUČNĚ')).length
  if (found.length > unreadable || unreadable > rows.length / 2) process.exitCode = 1
}
