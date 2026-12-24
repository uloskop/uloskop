// Compares prices and stock in web/app/data/parts.ts with the shops: bun scripts/check-prices.ts
import { parts, tools } from '../web/app/data/parts'

export function readOffer(html: string) {
  const price = html.match(/"price"\s*:\s*"?([\d.]+)|itemprop="price"[^>]*content="([\d.]+)/)
  const stock = html.match(/schema\.org\/(InStock|OutOfStock|SoldOut|Discontinued|PreOrder|BackOrder)/)
  return { price: price ? Number(price[1] ?? price[2]) : undefined, stock: stock?.[1] }
}

if (import.meta.main) {
  const links = [...parts, ...tools].flatMap(p => (p.links ?? []).map(l => ({ ...l, id: p.id })))
  const rows = await Promise.all(links.filter(l => l.price).map(async (l) => {
    const where = `${l.id} / ${l.shop}${l.label ? ` ${l.label}` : ''}`
    try {
      const res = await fetch(l.url, { headers: { 'user-agent': 'Mozilla/5.0' }, signal: AbortSignal.timeout(20_000) })
      const { price, stock } = readOffer(await res.text())
      if (!res.ok || !price) return `RUČNĚ   ${where}: cenu nejde přečíst (${res.status}) ${l.url}`
      if (Math.abs(price - l.price!) >= 0.5) return `CENA    ${where}: ${l.price} → ${price} ${l.url}`
      if (stock && stock !== 'InStock') return `SKLAD   ${where}: ${stock} ${l.url}`
    }
    catch (e) { return `RUČNĚ   ${where}: ${(e as Error).message} ${l.url}` }
  }))
  const found = rows.filter(Boolean)
  console.log(found.join('\n') || 'Vše sedí.')
  console.log(`Zkontrolováno ${rows.length} odkazů. Po opravě změňte i pricesChecked.`)
  if (found.length) process.exitCode = 1
}
