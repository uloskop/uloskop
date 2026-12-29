// The only place with shop links. When a shop gives us an affiliate link, replace `url`
// and add `affiliate: true`: rel="sponsored" then appears by itself. The one notice is at the top of the parts page.
// One shop per part, the cheapest we found; commission never decides it.
// Amazon forbids typed-in prices next to its affiliate links, so those links have no `price`.
// `en` is for the English page: shops that sell abroad in Europe, no US shops yet.
// Prices are with VAT, without postage. `bun scripts/check-prices.ts` compares them with the shops.
export const pricesChecked = '2026-12-29'
export interface ShopLink { shop: string, url: string, label?: string, price?: number, currency?: 'Kč' | 'USD' | 'EUR', affiliate?: boolean }
interface Text { name: string, use: string, links?: ShopLink[] }
export interface Part extends Text { id: string, /** File name, otherwise the drawing `id`.svg */ img?: string, qty: string, en: Text }

export const parts: Part[] = [
  { id: 'vaha', img: 'vaha.webp', name: 'Plošinová váha Steinberg SBS-PF-150/10A, 150 kg, 50 × 40 cm', qty: '1', use: 'Rám, plošina a tenzometr', links: [{ shop: 'expondo', url: 'https://affiliateport.scaletrk.com/click?o=1693&a=8660&sub_id5=https%3A%2F%2Fwww.expondo.cz%2Fsteinberg-systems-plosinova-vaha-150-kg-10-g-50-x-40-cm-10030324', price: 1549, affiliate: true }], en: { name: 'Steinberg SBS-PF-150/10A platform scale, 150 kg, 50 × 40 cm', use: 'Frame, platform and load cell', links: [
    { shop: 'expondo', label: 'Germany', url: 'https://www.expondo.de/steinberg-systems-plattformwaage-150-kg-10-g-50-x-40-cm-10030324', price: 59, currency: 'EUR' },
    { shop: 'expondo', label: 'Ireland', url: 'https://www.expondo.ie/steinberg-systems-platform-scale-150-kg-10-g-50-x-40-cm-10030324', price: 98, currency: 'EUR' },
  ] } },
  { id: 'deska', name: 'LaskaKit Meteo Mini v4.1 (ESP32-C3), varianta s anténou PCB', qty: '1', use: 'Řídicí deska s Wi-Fi a solární nabíječkou', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/laskakit-meteo-mini/', price: 428 }], en: { name: 'LaskaKit Meteo Mini v4.1 (ESP32-C3), version with the PCB antenna', use: 'Control board with Wi-Fi and a solar charger', links: [
    { shop: 'LaskaKit', url: 'https://www.laskakit.cz/en/laskakit-meteo-mini/', price: 17.49, currency: 'EUR' },
  ] } },
  { id: 'prevodnik', name: 'MIKROE Load Cell 2 Click (NAU7802)', qty: '1', use: 'Převodník pro tenzometr', links: [{ shop: 'MIKROE', url: 'https://www.mikroe.com/load-cell-2-click', price: 11, currency: 'USD' }], en: { name: 'MIKROE Load Cell 2 Click (NAU7802)', use: 'Load cell amplifier', links: [
    { shop: 'MIKROE', url: 'https://www.mikroe.com/load-cell-2-click', price: 11, currency: 'USD' },
  ] } },
  { id: 'kabel-i2c', name: 'Kabel µŠup / STEMMA QT → Dupont samice, 4 piny', qty: '1', use: 'Propojení převodníku s deskou', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/--sup--stemma-qt--qwiic-jst-sh-4-pin-kabel-dupont-samice/', price: 28 }], en: { name: 'µŠup / STEMMA QT → Dupont female cable, 4 pins', use: 'Connects the amplifier to the board', links: [
    { shop: 'LaskaKit', url: 'https://www.laskakit.cz/en/--sup--stemma-qt--qwiic-jst-sh-4-pin-kabel-dupont-samice/', price: 1.14, currency: 'EUR' },
  ] } },
  { id: 'kabel-teplomery', name: 'Kabel JST-SH 3pin, 10 cm, oboustranný', qty: '1', use: 'Přívod teploměrů do desky', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/jst-sh-3-1-0mm-3pin-konektor-s-kabelem-10cm--oboustranny/', price: 10 }], en: { name: 'JST-SH 3-pin cable, 10 cm, connectors on both ends', use: 'Connects the thermometers to the board', links: [
    { shop: 'LaskaKit', url: 'https://www.laskakit.cz/en/jst-sh-3-1-0mm-3pin-konektor-s-kabelem-10cm--oboustranny/', price: 0.41, currency: 'EUR' },
  ] } },
  { id: 'kabel-solar', name: 'Kabel JST-PH 2pin, varianta 20 cm', qty: '1', use: 'Přívod od zásuvky SP13 do desky', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/jst-ph-2-2mm-2pin-konektor-s-kabelem-female-male--10cm/', price: 8 }], en: { name: 'JST-PH 2-pin cable, 20 cm version', use: 'From the SP13 socket to the board', links: [
    { shop: 'LaskaKit', url: 'https://www.laskakit.cz/en/jst-ph-2-2mm-2pin-konektor-s-kabelem-female-male--10cm/', price: 0.33, currency: 'EUR' },
  ] } },
  { id: 'baterie', img: 'baterie.webp', name: 'Akumulátor LaskaKit Li-Ion 2×18650 1S2P, 6400 mAh, s ochranou', qty: '1', use: 'Napájení. Náhrada má tři články a rozměry 66 × 56 × 20 mm, ověřte si místo v krabici a polaritu.', links: [{ shop: 'LaskaKit', label: 'momentálně vyprodáno', url: 'https://www.laskakit.cz/geb-li-ion-baterie-2x18650-1s2p-3-7v-6400mah/', price: 298 }, { shop: 'LaskaKit', label: 'větší náhrada 9600 mAh', url: 'https://www.laskakit.cz/geb-li-ion-baterie-3x18650-1s3p-3-7v-9600mah/', price: 428 }], en: { name: 'LaskaKit Li-Ion battery 2×18650 1S2P, 6400 mAh, with protection', use: 'Power. The substitute has three cells and measures 66 × 56 × 20 mm, so check that it fits in the box, and check its polarity.', links: [
    { shop: 'LaskaKit', label: 'sold out for now', url: 'https://www.laskakit.cz/en/geb-li-ion-baterie-2x18650-1s2p-7-4v-3200mah/', price: 12.18, currency: 'EUR' },
    { shop: 'LaskaKit', label: 'larger substitute, 9600 mAh', url: 'https://www.laskakit.cz/en/geb-li-ion-baterie-3x18650-1s3p-11-1v-9600mah/', price: 17.49, currency: 'EUR' },
  ] } },
  { id: 'panel', img: 'panel.webp', name: 'Solární panel SP66-50W, 6 V / 6 W, s kabelem 4,9 m a držákem', qty: '1', use: 'Dobíjení. Na AliExpressu se nevyplatí: podobné panely tam stály víc nebo měly menší výkon a počítejte i s dovozními poplatky.', links: [{ shop: 'SMD LED žárovky', url: 'https://www.smdledzarovky.cz/sp66-50w-solarni-panel-6v-6w', price: 182 }], en: { name: 'SP66-50W solar panel, 6 V / 6 W, with a 4.9 m cable and a bracket', use: 'Charging. The Czech shop is the better buy if it delivers to you. On AliExpress choose the 6 V, 6 W version (the price shown is often for a smaller one) and count in import charges.', links: [
    { shop: 'SMD LED žárovky', url: 'https://www.smdledzarovky.cz/sp66-50w-solarni-panel-6v-6w', price: 182 },
    { shop: 'AliExpress', label: 'search', url: 'https://affiliateport.scaletrk.com/click?o=1346&a=8660&sub_id5=https%3A%2F%2Fwww.aliexpress.com%2Fw%2Fwholesale-6V-6W-solar-panel.html', affiliate: true },
  ] } },
  { id: 'teplomery', img: 'teplomery.webp', name: 'Teplotní sonda DS18B20, vodotěsná, 100 cm', qty: '2', use: 'Teplota tenzometru a krabice', links: [
    { shop: 'Drátek', url: 'https://dratek.cz/arduino-platforma/848-vodeodolny-teplomer-pro-jednodeskove-pocitace-ds18b20-1m.html', price: 47 },
  ], en: { name: 'DS18B20 temperature probe, waterproof, 100 cm', use: 'Temperature of the load cell and of the box', links: [
    { shop: 'LaskaKit', url: 'https://www.laskakit.cz/en/dallas-digitalni-vodotesne-cidlo-teploty-ds18b20-1m/', price: 2.21, currency: 'EUR' },
  ] } },
  { id: 'krabice', img: 'krabice.webp', name: 'Vodotěsná krabička 158 × 90 × 60 mm, alespoň IP65', qty: '1', use: 'Kryt elektroniky', links: [{ shop: 'Drátek', url: 'https://dratek.cz/arduino-platforma/75062-vodotesna-krabicka-158-x-90-x-60-mm.html', price: 99 }], en: { name: 'Waterproof box 158 × 90 × 60 mm, at least IP65', use: 'Houses the electronics', links: [
    { shop: 'Amazon.de', label: 'pack of 2', url: 'https://www.amazon.de/dp/B0DYP5CYL6?tag=uloskop-21', affiliate: true },
  ] } },
  { id: 'konektor-vaha', name: 'Konektor SP13 IP68, 4 piny: zásuvka a vidlice', qty: '1+1', use: 'Odpojitelný kabel tenzometru', links: [
    { shop: 'LaskaKit', label: 'zásuvka', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-4p--panel/', price: 50 },
    { shop: 'LaskaKit', label: 'vidlice', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-4p--kabel/', price: 58 },
  ], en: { name: 'SP13 IP68 connector, 4 pins: socket and plug', use: 'Detachable load cell cable', links: [
    { shop: 'LaskaKit', label: 'socket', url: 'https://www.laskakit.cz/en/konektor-sp13-ip68-13mm-4p--panel/', price: 2.04, currency: 'EUR' },
    { shop: 'LaskaKit', label: 'plug', url: 'https://www.laskakit.cz/en/konektor-sp13-ip68-13mm-4p--kabel/', price: 2.37, currency: 'EUR' },
  ] } },
  { id: 'konektor-teplomer', name: 'Konektor SP13 IP68, 3 piny: zásuvka a vidlice', qty: '1+1', use: 'Odpojitelný teploměr na tenzometru', links: [
    { shop: 'LaskaKit', label: 'zásuvka', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-3p--panel/', price: 48 },
    { shop: 'LaskaKit', label: 'vidlice', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-3p--kabel/', price: 56 },
  ], en: { name: 'SP13 IP68 connector, 3 pins: socket and plug', use: 'Detachable thermometer on the load cell', links: [
    { shop: 'LaskaKit', label: 'socket', url: 'https://www.laskakit.cz/en/konektor-sp13-ip68-13mm-3p--panel/', price: 1.96, currency: 'EUR' },
    { shop: 'LaskaKit', label: 'plug', url: 'https://www.laskakit.cz/en/konektor-sp13-ip68-13mm-3p--kabel/', price: 2.29, currency: 'EUR' },
  ] } },
  { id: 'konektor-panel', name: 'Konektor SP13 IP68, 2 piny: zásuvka a vidlice', qty: '1+1', use: 'Odpojitelný solární panel', links: [
    { shop: 'LaskaKit', label: 'zásuvka', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-2p--panel/', price: 44 },
    { shop: 'LaskaKit', label: 'vidlice', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-2p--kabel/', price: 52 },
  ], en: { name: 'SP13 IP68 connector, 2 pins: socket and plug', use: 'Detachable solar panel', links: [
    { shop: 'LaskaKit', label: 'socket', url: 'https://www.laskakit.cz/en/konektor-sp13-ip68-13mm-2p--panel/', price: 1.8, currency: 'EUR' },
    { shop: 'LaskaKit', label: 'plug', url: 'https://www.laskakit.cz/en/konektor-sp13-ip68-13mm-2p--kabel/', price: 2.13, currency: 'EUR' },
  ] } },
]

// `cheapTools`: what each tool must be able to do, with one example. `proTools`: the author's own pick,
// not tested yet. `sharedTools` are needed with both.
export const cheapTools: Part[] = [
  { id: 'pajka', img: 'pajka.webp', name: 'Páječka s nastavitelnou teplotou', qty: '1', use: 'Aspoň 350 °C a tenký hrot.', links: [{ shop: 'LaskaKit', label: 'například Yihua 928D-V', url: 'https://www.laskakit.cz/yihua-928d-v---digitalni-hrotova-pajka-s-regulaci-teploty/', price: 358 }], en: { name: 'Soldering iron with adjustable temperature', use: 'At least 350 °C and a fine tip.', links: [
    { shop: 'LaskaKit', label: 'such as the Yihua 928D-I', url: 'https://www.laskakit.cz/en/yihua-928d-i---digitalni-hrotova-pajka-s-regulaci-teploty--100w/', price: 14.63, currency: 'EUR' },
  ] } },
  { id: 'cin', img: 'cin.webp', name: 'Trubičkový cín na elektroniku, nejvýš 1 mm', qty: '1', use: 'S tavidlem uvnitř, stačí 10 g. Ne instalatérský cín ani pájecí kyselina, poškodí spoje.', links: [{ shop: 'LaskaKit', label: 'například 0,5 mm, 32 g', url: 'https://www.laskakit.cz/trubickova-pajka-sn-99-3-cu-0-7-0-5mm-50g/', price: 198 }], en: { name: 'Flux-core solder for electronics, 1 mm or thinner', use: 'With flux inside; 10 g is enough. No plumbing solder or acid flux, they damage the joints.', links: [
    { shop: 'LaskaKit', label: 'such as 0.5 mm, 32 g', url: 'https://www.laskakit.cz/en/trubickova-pajka-sn-99-3-cu-0-7-0-5mm-50g/', price: 8.09, currency: 'EUR' },
  ] } },
  { id: 'multimetr', img: 'multimetr.webp', name: 'Multimetr s prozváněčkou', qty: '1', use: 'Stačí i nejlevnější.', links: [{ shop: 'Hadex', label: 'například XL830L', url: 'https://www.hadex.cz/p/r119-multimetr-xl830l', price: 140 }], en: { name: 'Multimeter with a continuity buzzer', use: 'Even the cheapest one will do.', links: [
    { shop: 'Amazon.de', label: 'such as the XL830L', url: 'https://www.amazon.de/dp/B0BVR8FF57?tag=uloskop-21', affiliate: true },
  ] } },
  { id: 'kleste', img: 'kleste-otvory.webp', name: 'Odizolovací kleště na tenké vodiče', qty: '1', use: 'S otvory pro vodiče 30 až 24 AWG (0,05–0,2 mm²)', links: [{ shop: 'GME', label: 'například Pro’sKit CP-3001D', url: 'https://www.gme.cz/v/1505107/proskit-cp-3001d-odizolovacie-klieste-169mm', price: 199 }], en: { name: 'Wire strippers for thin wire', use: 'With holes for 30 to 24 AWG wire (0.05–0.2 mm²)', links: [
    { shop: 'Amazon.de', label: 'such as the iFixit Mandible', url: 'https://www.amazon.de/dp/B0FG64FGLV?tag=uloskop-21', affiliate: true },
  ] } },
]

export const proTools: Part[] = [
  { id: 'pajka-pro', img: 'pajka-pro.webp', name: 'Pájecí stanice Extol Industrial 8794520', qty: '1', use: '70 W, 200–450 °C, se stojánkem a tenkým hrotem', links: [{ shop: 'Datart', url: 'https://www.datart.cz/pajeci-stanice-extol-industrial-8794520.html', price: 1089 }], en: { name: 'Extol Industrial 8794520 soldering station', use: '70 W, 200–450 °C, with a stand and a fine tip. Outside Czechia, look at the Pinecil V2, which needs a stand and a USB-C power supply.', links: [
    { shop: 'Datart', label: 'Czech shop', url: 'https://www.datart.cz/pajeci-stanice-extol-industrial-8794520.html', price: 1089 },
    { shop: 'Pine64 EU', label: 'Pinecil V2', url: 'https://pine64eu.com/product/pinecil-smart-mini-portable-soldering-iron/', price: 67.5, currency: 'EUR' },
  ] } },
  { id: 'cin-pro', img: 'cin-pro.webp', name: 'Bezolovnatý trubičkový cín se stříbrem', qty: '1', use: '1 mm, 12 g, stačí na jednu váhu', links: [
    { shop: 'Alza', label: 'iFixit', url: 'https://www.alza.cz/hobby/ifixit-bezolovnaty-pajeci-drat-d13387570.htm', price: 145 },
  ], en: { name: 'Lead-free flux-core solder with silver', use: '1 mm, 12 g, enough for one scale', links: [
    { shop: 'iFixit EU', url: 'https://www.ifixit.com/en-eu/products/lead-free-solder', price: 5.95, currency: 'EUR' },
  ] } },
  { id: 'multimetr-pro', img: 'multimetr-pro.webp', name: 'Multimetr UNI-T UT161D', qty: '1', use: 'Změří i odběr váhy ve spánku a teplotu. Pozor, UT161B teplotní sondu nemá.', links: [{ shop: 'AtosElektro', url: 'https://shop.atoselektro.cz/multimetr-uni-t-ut161d_d479220.html', price: 1789 }], en: { name: 'UNI-T UT161D multimeter', use: 'Also measures the sleep current of the scale and temperature', links: [
    { shop: 'Amazon.de', url: 'https://www.amazon.de/dp/B098XXX1SN?tag=uloskop-21', affiliate: true },
  ] } },
  { id: 'kleste-pro', img: 'kleste-pro.webp', name: 'Automatické odizolovací kleště Knipex MultiStrip 10', qty: '1', use: 'Vyplatí se na víc vah nebo i na domácí elektroinstalaci. V Česku od 2 017 Kč, na Amazonu jsme je našli levněji.', links: [
    { shop: 'Amazon.de', label: 'nejlevnější', url: 'https://www.amazon.de/dp/B000CDSQE2?tag=uloskop-21', affiliate: true },
  ], en: { name: 'Knipex MultiStrip 10 automatic wire strippers', use: 'Worth it for several scales, or for home wiring too', links: [
    { shop: 'Amazon.de', label: 'cheapest', url: 'https://www.amazon.de/dp/B000CDSQE2?tag=uloskop-21', affiliate: true },
  ] } },
]

export const sharedTools: Part[] = [
  { id: 'buzirky', img: 'buzirky.webp', name: 'Sada smršťovacích bužírek', qty: '1', use: 'Izolace každého spoje', links: [{ shop: 'Drátek', url: 'https://dratek.cz/arduino-platforma/1617-127-ks-sada-cernych-odolnych-smrstujicich-trubic.html', price: 45 }], en: { name: 'Heat-shrink tubing set', use: 'Insulates every joint', links: [
    { shop: 'LaskaKit', url: 'https://www.laskakit.cz/en/laskakit-sada-smrstovacich-buzirek-v-boxu-560ks/', price: 6.46, currency: 'EUR' },
  ] } },
  { id: 'vrtacka', img: 'vrtacka.webp', name: 'Vrtačka a stupňovitý vrták se stupněm 13 mm', qty: '1', use: 'Otvory pro konektory v krabici', en: { name: 'Drill and a step drill bit with a 13 mm step', use: 'Holes for the connectors in the box' } },
]

export const tools = [...cheapTools, ...proTools, ...sharedTools]

/** The list in the language of the page. */
export const localParts = (list: Part[], en: boolean) => en ? list.map(p => ({ ...p, links: undefined, ...p.en })) : list

export const hasAffiliate = (en: boolean) => localParts([...parts, ...tools], en).some(p => p.links?.some(l => l.affiliate))

/** The shop's own address, without our tracking. */
export const plainUrl = (url: string) => new URL(url).searchParams.get('sub_id5') ?? url.replace(/\?tag=.*/, '')

/** Shop address for the shopping prompt; our affiliate link follows it, labelled. Amazon's links stay out: the prompt is pasted elsewhere. */
export const promptUrl = (l: ShopLink, en: boolean) => plainUrl(l.url)
  + (l.affiliate && !l.shop.startsWith('Amazon') ? ` (${en ? 'affiliate link' : 'affiliate odkaz'}: ${l.url})` : '')

export const priceText = (l: ShopLink, en: boolean) => !l.price
  ? ''
  : l.currency === 'EUR'
    ? en ? `€${l.price.toFixed(2)}` : `${l.price.toLocaleString('cs-CZ')} €`
    : `${l.price.toLocaleString('cs-CZ')} ${en && !l.currency ? 'CZK' : l.currency ?? 'Kč'}`
