// The only place with shop links. When a shop gives us an affiliate link, replace `url`
// and add `affiliate: true`: the label, the notice and rel="sponsored" then appear by themselves.
// At most three shops per part, cheapest first; commission never changes the order.
// Prices are with VAT, without postage. `bun scripts/check-prices.ts` compares them with the shops.
export const pricesChecked = '2026-12-24'
export interface ShopLink { shop: string, url: string, label?: string, price?: number, currency?: 'Kč' | 'USD', affiliate?: boolean }
export interface Part { id: string, name: string, qty: string, use: string, links?: ShopLink[] }

export const parts: Part[] = [
  { id: 'vaha', name: 'Plošinová váha Steinberg SBS-PF-150/10A, 150 kg, 50 × 40 cm', qty: '1', use: 'Rám, plošina a tenzometr', links: [{ shop: 'expondo', url: 'https://www.expondo.cz/steinberg-systems-plosinova-vaha-150-kg-10-g-50-x-40-cm-10030324', price: 1549 }] },
  { id: 'deska', name: 'LaskaKit Meteo Mini v4.1 (ESP32-C3), varianta s anténou PCB', qty: '1', use: 'Řídicí deska s Wi-Fi a solární nabíječkou', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/laskakit-meteo-mini/', price: 428 }] },
  { id: 'prevodnik', name: 'MIKROE Load Cell 2 Click (NAU7802)', qty: '1', use: 'Převodník pro tenzometr', links: [{ shop: 'MIKROE', url: 'https://www.mikroe.com/load-cell-2-click', price: 11, currency: 'USD' }] },
  { id: 'kabel-i2c', name: 'Kabel µŠup / STEMMA QT → Dupont samice, 4 piny', qty: '1', use: 'Propojení převodníku s deskou', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/--sup--stemma-qt--qwiic-jst-sh-4-pin-kabel-dupont-samice/', price: 28 }] },
  { id: 'kabel-teplomery', name: 'Kabel JST-SH 3pin, 10 cm, oboustranný', qty: '1', use: 'Přívod teploměrů do desky', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/jst-sh-3-1-0mm-3pin-konektor-s-kabelem-10cm--oboustranny/', price: 10 }] },
  { id: 'kabel-solar', name: 'Kabel JST-PH 2pin, varianta 20 cm', qty: '1', use: 'Přívod od zásuvky SP13 do desky', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/jst-ph-2-2mm-2pin-konektor-s-kabelem-female-male--10cm/', price: 8 }] },
  { id: 'baterie', name: 'Akumulátor LaskaKit Li-Ion 2×18650 1S2P, 6400 mAh, s ochranou', qty: '1', use: 'Napájení. Náhrada má tři články a rozměry 66 × 56 × 20 mm, ověřte si místo v krabici a polaritu.', links: [{ shop: 'LaskaKit', label: 'momentálně vyprodáno', url: 'https://www.laskakit.cz/geb-li-ion-baterie-2x18650-1s2p-3-7v-6400mah/', price: 298 }, { shop: 'LaskaKit', label: 'větší náhrada 9600 mAh', url: 'https://www.laskakit.cz/geb-li-ion-baterie-3x18650-1s3p-3-7v-9600mah/', price: 428 }] },
  { id: 'panel', name: 'Solární panel SP66-50W, 6 V / 6 W, s kabelem 4,9 m a držákem', qty: '1', use: 'Dobíjení', links: [{ shop: 'SMD LED žárovky', url: 'https://www.smdledzarovky.cz/sp66-50w-solarni-panel-6v-6w', price: 182 }] },
  { id: 'teplomery', name: 'Teplotní sonda DS18B20, vodotěsná, 100 cm', qty: '2', use: 'Teplota tenzometru a krabice', links: [
    { shop: 'Drátek', url: 'https://dratek.cz/arduino-platforma/848-vodeodolny-teplomer-pro-jednodeskove-pocitace-ds18b20-1m.html', price: 47 },
    { shop: 'LaskaKit', url: 'https://www.laskakit.cz/dallas-digitalni-vodotesne-cidlo-teploty-ds18b20-1m/', price: 54 },
    { shop: 'AliExpress', label: 'hledat', url: 'https://www.aliexpress.com/w/wholesale-DS18B20-waterproof-1m.html' },
  ] },
  { id: 'krabice', name: 'Vodotěsná krabička 158 × 90 × 60 mm, alespoň IP65', qty: '1', use: 'Kryt elektroniky', links: [{ shop: 'Drátek', url: 'https://dratek.cz/arduino-platforma/75062-vodotesna-krabicka-158-x-90-x-60-mm.html', price: 99 }, { shop: 'Hadex', url: 'https://www.hadex.cz/p/o165b-instalacni-krabicka-sp-f2-2-158x90x60mm-vodotesna', price: 120 }] },
  { id: 'konektor-vaha', name: 'Konektor SP13 IP68, 4 piny: zásuvka a vidlice', qty: '1+1', use: 'Odpojitelný kabel tenzometru', links: [
    { shop: 'LaskaKit', label: 'zásuvka', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-4p--panel/', price: 50 },
    { shop: 'LaskaKit', label: 'vidlice', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-4p--kabel/', price: 58 },
    { shop: 'GME', label: 'zásuvka', url: 'https://www.gme.cz/v/1519959/kls-l-kls15-w13a2-04-prumyslovy-konektor-4pin-ip68', price: 64 },
    { shop: 'GME', label: 'vidlice', url: 'https://www.gme.cz/v/1519952/kls-l-kls15-w13a1-04-prumyslovy-konektor-4pin-ip68', price: 64 },
    { shop: 'AliExpress', label: 'hledat', url: 'https://www.aliexpress.com/w/wholesale-SP13-IP68-connector-4-pin.html' },
  ] },
  { id: 'konektor-teplomer', name: 'Konektor SP13 IP68, 3 piny: zásuvka a vidlice', qty: '1+1', use: 'Odpojitelný teploměr na tenzometru', links: [
    { shop: 'LaskaKit', label: 'zásuvka', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-3p--panel/', price: 48 },
    { shop: 'LaskaKit', label: 'vidlice', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-3p--kabel/', price: 56 },
    { shop: 'GME', label: 'zásuvka', url: 'https://www.gme.cz/v/1519958/kls-l-kls15-w13a2-03-prumyslovy-konektor-3pin-ip68', price: 64 },
    { shop: 'GME', label: 'vidlice', url: 'https://www.gme.cz/v/1519951/kls-l-kls15-w13a1-03-prumyslovy-konektor-3pin-ip68', price: 64 },
    { shop: 'AliExpress', label: 'hledat', url: 'https://www.aliexpress.com/w/wholesale-SP13-IP68-connector-3-pin.html' },
  ] },
  { id: 'konektor-panel', name: 'Konektor SP13 IP68, 2 piny: zásuvka a vidlice', qty: '1+1', use: 'Odpojitelný solární panel', links: [
    { shop: 'LaskaKit', label: 'zásuvka', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-2p--panel/', price: 44 },
    { shop: 'LaskaKit', label: 'vidlice', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-2p--kabel/', price: 52 },
    { shop: 'GME', label: 'zásuvka', url: 'https://www.gme.cz/v/1519957/kls-l-kls15-w13a2-02-prumyslovy-konektor-2pin-ip68', price: 59 },
    { shop: 'GME', label: 'vidlice', url: 'https://www.gme.cz/v/1519950/kls-l-kls15-w13a1-02-prumyslovy-konektor-2pin-ip68', price: 59 },
    { shop: 'AliExpress', label: 'hledat', url: 'https://www.aliexpress.com/w/wholesale-SP13-IP68-connector-2-pin.html' },
  ] },
]

export const tools: Part[] = [
  { id: 'pajka', name: 'Páječka s regulací teploty, například Yihua 928D-V', qty: '1', use: 'Bez pájení váhu nesestavíte.', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/yihua-928d-v---digitalni-hrotova-pajka-s-regulaci-teploty/', price: 358 }] },
  { id: 'cin', name: 'Trubičkový cín 0,5 mm', qty: '1', use: 'Na konektory a propojku JP1', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/trubickova-pajka-sn-99-3-cu-0-7-0-5mm-50g/', price: 198 }] },
  { id: 'multimetr', name: 'Multimetr s prozváněčkou, například XL830L', qty: '1', use: 'Kontrola polarity a spojů', links: [{ shop: 'Hadex', url: 'https://www.hadex.cz/p/r119-multimetr-xl830l', price: 140 }] },
  { id: 'kleste', name: 'Odizolovací kleště na tenké vodiče, například iFixit (30–10 AWG)', qty: '1', use: 'Stažení izolace z kabelů. Běžné kleště od 0,2 mm² tenké vodiče konektorů JST nechytí.', links: [{ shop: 'Alza', url: 'https://www.alza.cz/hobby/ifixit-mandible-wire-strippers-d13073391.htm', price: 469 }] },
  { id: 'buzirky', name: 'Sada smršťovacích bužírek', qty: '1', use: 'Izolace každého spoje', links: [{ shop: 'Drátek', url: 'https://dratek.cz/arduino-platforma/1617-127-ks-sada-cernych-odolnych-smrstujicich-trubic.html', price: 45 }, { shop: 'LaskaKit', url: 'https://www.laskakit.cz/laskakit-sada-smrstovacich-buzirek-v-boxu-560ks/', price: 158 }] },
  { id: 'vrtacka', name: 'Vrtačka a stupňovitý vrták se stupněm 13 mm', qty: '1', use: 'Otvory pro konektory v krabici' },
]

export const hasAffiliate = [...parts, ...tools].some(p => p.links?.some(l => l.affiliate))

export const priceText = (l: ShopLink) => l.price ? `${l.price.toLocaleString('cs-CZ')} ${l.currency ?? 'Kč'}` : ''
