// The only place with shop links. When a shop gives us an affiliate link, replace `url`
// and add `affiliate: true`: the label, the notice and rel="sponsored" then appear by themselves.
// At most three shops per part, cheapest first; commission never changes the order.
// Amazon forbids typed-in prices next to its affiliate links, so those links have no `price` and stand last.
// `en` is for the English page: shops that sell abroad in Europe, no US shops yet.
// Prices are with VAT, without postage. `bun scripts/check-prices.ts` compares them with the shops.
export const pricesChecked = '2026-12-25'
export interface ShopLink { shop: string, url: string, label?: string, price?: number, currency?: 'Kč' | 'USD' | 'EUR', affiliate?: boolean }
interface Text { name: string, use: string, links?: ShopLink[] }
export interface Part extends Text { id: string, /** File name, otherwise the drawing `id`.svg */ img?: string, qty: string, en: Text }

export const parts: Part[] = [
  { id: 'vaha', img: 'vaha.webp', name: 'Plošinová váha Steinberg SBS-PF-150/10A, 150 kg, 50 × 40 cm', qty: '1', use: 'Rám, plošina a tenzometr', links: [{ shop: 'expondo', url: 'https://www.expondo.cz/steinberg-systems-plosinova-vaha-150-kg-10-g-50-x-40-cm-10030324', price: 1549 }], en: { name: 'Steinberg SBS-PF-150/10A platform scale, 150 kg, 50 × 40 cm', use: 'Frame, platform and load cell', links: [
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
  { id: 'panel', img: 'panel.webp', name: 'Solární panel SP66-50W, 6 V / 6 W, s kabelem 4,9 m a držákem', qty: '1', use: 'Dobíjení', links: [{ shop: 'SMD LED žárovky', url: 'https://www.smdledzarovky.cz/sp66-50w-solarni-panel-6v-6w', price: 182 }], en: { name: 'SP66-50W solar panel, 6 V / 6 W, with a 4.9 m cable and a bracket', use: 'Charging. The shop is in Czech. If you buy another panel, it must be a 6 V one.', links: [
    { shop: 'SMD LED žárovky', url: 'https://www.smdledzarovky.cz/sp66-50w-solarni-panel-6v-6w', price: 182 },
    { shop: 'AliExpress', label: 'search', url: 'https://www.aliexpress.com/w/wholesale-6V-6W-solar-panel.html' },
  ] } },
  { id: 'teplomery', img: 'teplomery.webp', name: 'Teplotní sonda DS18B20, vodotěsná, 100 cm', qty: '2', use: 'Teplota tenzometru a krabice', links: [
    { shop: 'Drátek', url: 'https://dratek.cz/arduino-platforma/848-vodeodolny-teplomer-pro-jednodeskove-pocitace-ds18b20-1m.html', price: 47 },
    { shop: 'LaskaKit', url: 'https://www.laskakit.cz/dallas-digitalni-vodotesne-cidlo-teploty-ds18b20-1m/', price: 54 },
    { shop: 'AliExpress', label: 'hledat', url: 'https://www.aliexpress.com/w/wholesale-DS18B20-waterproof-1m.html' },
  ], en: { name: 'DS18B20 temperature probe, waterproof, 100 cm', use: 'Temperature of the load cell and of the box', links: [
    { shop: 'LaskaKit', url: 'https://www.laskakit.cz/en/dallas-digitalni-vodotesne-cidlo-teploty-ds18b20-1m/', price: 2.21, currency: 'EUR' },
    { shop: 'AliExpress', label: 'search', url: 'https://www.aliexpress.com/w/wholesale-DS18B20-waterproof-1m.html' },
  ] } },
  { id: 'krabice', img: 'krabice.webp', name: 'Vodotěsná krabička 158 × 90 × 60 mm, alespoň IP65', qty: '1', use: 'Kryt elektroniky', links: [{ shop: 'Drátek', url: 'https://dratek.cz/arduino-platforma/75062-vodotesna-krabicka-158-x-90-x-60-mm.html', price: 99 }, { shop: 'Hadex', url: 'https://www.hadex.cz/p/o165b-instalacni-krabicka-sp-f2-2-158x90x60mm-vodotesna', price: 120 }], en: { name: 'Waterproof box 158 × 90 × 60 mm, at least IP65', use: 'Houses the electronics', links: [
    { shop: 'Amazon.de', label: 'pack of 2', url: 'https://www.amazon.de/dp/B0DYP5CYL6?tag=uloskop-21', affiliate: true },
    { shop: 'AliExpress', label: 'search', url: 'https://www.aliexpress.com/w/wholesale-waterproof-box-158x90x60.html' },
  ] } },
  { id: 'konektor-vaha', name: 'Konektor SP13 IP68, 4 piny: zásuvka a vidlice', qty: '1+1', use: 'Odpojitelný kabel tenzometru', links: [
    { shop: 'LaskaKit', label: 'zásuvka', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-4p--panel/', price: 50 },
    { shop: 'LaskaKit', label: 'vidlice', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-4p--kabel/', price: 58 },
    { shop: 'GME', label: 'zásuvka', url: 'https://www.gme.cz/v/1519959/kls-l-kls15-w13a2-04-prumyslovy-konektor-4pin-ip68', price: 64 },
    { shop: 'GME', label: 'vidlice', url: 'https://www.gme.cz/v/1519952/kls-l-kls15-w13a1-04-prumyslovy-konektor-4pin-ip68', price: 64 },
    { shop: 'AliExpress', label: 'hledat', url: 'https://www.aliexpress.com/w/wholesale-SP13-IP68-connector-4-pin.html' },
  ], en: { name: 'SP13 IP68 connector, 4 pins: socket and plug', use: 'Detachable load cell cable', links: [
    { shop: 'LaskaKit', label: 'socket', url: 'https://www.laskakit.cz/en/konektor-sp13-ip68-13mm-4p--panel/', price: 2.04, currency: 'EUR' },
    { shop: 'LaskaKit', label: 'plug', url: 'https://www.laskakit.cz/en/konektor-sp13-ip68-13mm-4p--kabel/', price: 2.37, currency: 'EUR' },
    { shop: 'AliExpress', label: 'search', url: 'https://www.aliexpress.com/w/wholesale-SP13-IP68-connector-4-pin.html' },
  ] } },
  { id: 'konektor-teplomer', name: 'Konektor SP13 IP68, 3 piny: zásuvka a vidlice', qty: '1+1', use: 'Odpojitelný teploměr na tenzometru', links: [
    { shop: 'LaskaKit', label: 'zásuvka', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-3p--panel/', price: 48 },
    { shop: 'LaskaKit', label: 'vidlice', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-3p--kabel/', price: 56 },
    { shop: 'GME', label: 'zásuvka', url: 'https://www.gme.cz/v/1519958/kls-l-kls15-w13a2-03-prumyslovy-konektor-3pin-ip68', price: 64 },
    { shop: 'GME', label: 'vidlice', url: 'https://www.gme.cz/v/1519951/kls-l-kls15-w13a1-03-prumyslovy-konektor-3pin-ip68', price: 64 },
    { shop: 'AliExpress', label: 'hledat', url: 'https://www.aliexpress.com/w/wholesale-SP13-IP68-connector-3-pin.html' },
  ], en: { name: 'SP13 IP68 connector, 3 pins: socket and plug', use: 'Detachable thermometer on the load cell', links: [
    { shop: 'LaskaKit', label: 'socket', url: 'https://www.laskakit.cz/en/konektor-sp13-ip68-13mm-3p--panel/', price: 1.96, currency: 'EUR' },
    { shop: 'LaskaKit', label: 'plug', url: 'https://www.laskakit.cz/en/konektor-sp13-ip68-13mm-3p--kabel/', price: 2.29, currency: 'EUR' },
    { shop: 'AliExpress', label: 'search', url: 'https://www.aliexpress.com/w/wholesale-SP13-IP68-connector-3-pin.html' },
  ] } },
  { id: 'konektor-panel', name: 'Konektor SP13 IP68, 2 piny: zásuvka a vidlice', qty: '1+1', use: 'Odpojitelný solární panel', links: [
    { shop: 'LaskaKit', label: 'zásuvka', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-2p--panel/', price: 44 },
    { shop: 'LaskaKit', label: 'vidlice', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-2p--kabel/', price: 52 },
    { shop: 'GME', label: 'zásuvka', url: 'https://www.gme.cz/v/1519957/kls-l-kls15-w13a2-02-prumyslovy-konektor-2pin-ip68', price: 59 },
    { shop: 'GME', label: 'vidlice', url: 'https://www.gme.cz/v/1519950/kls-l-kls15-w13a1-02-prumyslovy-konektor-2pin-ip68', price: 59 },
    { shop: 'AliExpress', label: 'hledat', url: 'https://www.aliexpress.com/w/wholesale-SP13-IP68-connector-2-pin.html' },
  ], en: { name: 'SP13 IP68 connector, 2 pins: socket and plug', use: 'Detachable solar panel', links: [
    { shop: 'LaskaKit', label: 'socket', url: 'https://www.laskakit.cz/en/konektor-sp13-ip68-13mm-2p--panel/', price: 1.8, currency: 'EUR' },
    { shop: 'LaskaKit', label: 'plug', url: 'https://www.laskakit.cz/en/konektor-sp13-ip68-13mm-2p--kabel/', price: 2.13, currency: 'EUR' },
    { shop: 'AliExpress', label: 'search', url: 'https://www.aliexpress.com/w/wholesale-SP13-IP68-connector-2-pin.html' },
  ] } },
]

// `cheapTools`: what each tool must be able to do, with one example. `proTools`: the author's own pick,
// not tested yet. `sharedTools` are needed with both.
export const cheapTools: Part[] = [
  { id: 'pajka', img: 'pajka.webp', name: 'Páječka s nastavitelnou teplotou', qty: '1', use: 'Musí udržet aspoň 350 °C a mít tenký hrot. Bez pájení váhu nesestavíte.', links: [{ shop: 'LaskaKit', label: 'například Yihua 928D-V', url: 'https://www.laskakit.cz/yihua-928d-v---digitalni-hrotova-pajka-s-regulaci-teploty/', price: 358 }], en: { name: 'Soldering iron with adjustable temperature', use: 'It must hold at least 350 °C and have a fine tip. You cannot build the scale without soldering.', links: [
    { shop: 'LaskaKit', label: 'such as the Yihua 928D-I', url: 'https://www.laskakit.cz/en/yihua-928d-i---digitalni-hrotova-pajka-s-regulaci-teploty--100w/', price: 14.63, currency: 'EUR' },
  ] } },
  { id: 'cin', img: 'cin.webp', name: 'Trubičkový cín na elektroniku, nejvýš 1 mm', qty: '1', use: 'Musí mít tavidlo uvnitř drátu. Na jednu váhu stačí asi 10 g. Instalatérský cín ani pájecí kyselinu nepoužívejte, poškodí spoje.', links: [{ shop: 'LaskaKit', label: 'například 0,5 mm, 32 g', url: 'https://www.laskakit.cz/trubickova-pajka-sn-99-3-cu-0-7-0-5mm-50g/', price: 198 }], en: { name: 'Flux-core solder for electronics, 1 mm or thinner', use: 'The flux must be inside the wire. About 10 g is enough for one scale. Do not use plumbing solder or acid flux, which damage the joints.', links: [
    { shop: 'LaskaKit', label: 'such as 0.5 mm, 32 g', url: 'https://www.laskakit.cz/en/trubickova-pajka-sn-99-3-cu-0-7-0-5mm-50g/', price: 8.09, currency: 'EUR' },
  ] } },
  { id: 'multimetr', img: 'multimetr.webp', name: 'Multimetr s prozváněčkou', qty: '1', use: 'Musí změřit stejnosměrné napětí do 20 V a odpor od stovek ohmů po jednotky kiloohmů. To umí i nejlevnější.', links: [{ shop: 'Hadex', label: 'například XL830L', url: 'https://www.hadex.cz/p/r119-multimetr-xl830l', price: 140 }], en: { name: 'Multimeter with a continuity buzzer', use: 'It must measure DC voltage up to 20 V and resistance from hundreds of ohms to several kiloohms. Even the cheapest ones do.', links: [
    { shop: 'Amazon.de', label: 'such as the XL830L', url: 'https://www.amazon.de/dp/B0BVR8FF57?tag=uloskop-21', affiliate: true },
  ] } },
  { id: 'kleste', img: 'kleste.webp', name: 'Odizolovací kleště na tenké vodiče', qty: '1', use: 'Musí zvládnout vodiče 24 až 30 AWG, tedy asi 0,2 až 0,05 mm². Vyzkoušejte je nejdřív na odřezku.', links: [{ shop: 'LN-Autodíly', label: 'například YATO YT-22753', url: 'https://ln-autodily.cz/yato-automaticke-izolacni-kleste-0-03-10mm-yt-22753', price: 205 }, { shop: 'Allegro', label: 'YATO YT-22753', url: 'https://allegro.cz/produkt/yato-automaticky-odizolovaci-nastroj-kleste-0-03-10-mm2-122a71fd-c30e-4c7f-8807-0cec6aa59c4b?offerId=18740142990&utm_medium=afiliacja&utm_source=ctr_2&utm_campaign=7cb8ccb5-6b47-44d2-b429-bba4b0cf805c&utm_content=a822ba657b58#', price: 229, affiliate: true }, { shop: 'Alza', label: 'YATO YT-22753', url: 'https://www.alza.cz/yato-kleste-odizolovaci-automaticke-195-mm-0-03-10-mm2-yt-22753-d13055530.htm', price: 349 }], en: { name: 'Wire strippers for thin wire', use: 'They must handle 24 to 30 AWG, about 0.2 to 0.05 mm². Try them on a scrap first.', links: [
    { shop: 'Amazon.de', label: 'such as the YATO YT-22753', url: 'https://www.amazon.de/dp/B0B8JSS84F?tag=uloskop-21', affiliate: true },
  ] } },
]

export const proTools: Part[] = [
  { id: 'pajka-pro', img: 'pajka-pro.webp', name: 'Pájecí stanice Extol Industrial 8794520', qty: '1', use: 'Příkon 70 W, teplota 200–450 °C po jednom stupni. Stojánek a dva hroty, plochý 3,2 mm a tenký, jsou v balení.', links: [{ shop: 'Datart', url: 'https://www.datart.cz/pajeci-stanice-extol-industrial-8794520.html', price: 919 }], en: { name: 'Extol Industrial 8794520 soldering station', use: '70 W, 200–450 °C in one-degree steps. A stand and two tips, a 3.2 mm chisel and a fine one, are included. It is mostly sold in Czechia and Slovakia; elsewhere, look at the Pinecil V2, which needs a stand and a USB-C power supply.', links: [
    { shop: 'Datart', label: 'Czech shop', url: 'https://www.datart.cz/pajeci-stanice-extol-industrial-8794520.html', price: 919 },
    { shop: 'Pine64 EU', label: 'Pinecil V2', url: 'https://pine64eu.com/product/pinecil-smart-mini-portable-soldering-iron/', price: 67.5, currency: 'EUR' },
  ] } },
  { id: 'cin-pro', img: 'cin.webp', name: 'Bezolovnatý trubičkový cín se stříbrem', qty: '1', use: 'iFixit (1 mm, 12 g) vystačí na jednu váhu. Má 0,3 % stříbra a taví se při 227 °C, stejně jako cín bez stříbra. Kovohutě Příbram (0,5 mm, 100 g) má 3 % stříbra, taví se při 217–220 °C a vyplatí se na víc vah.', links: [
    { shop: 'Alza', label: 'iFixit', url: 'https://www.alza.cz/hobby/ifixit-bezolovnaty-pajeci-drat-d13387570.htm', price: 145 },
    { shop: 'Pájeníčko', label: 'Kovohutě Příbram', url: 'https://pajenicko.cz/bezolovnata-pajka-kovohute-pribram-0-5mm-100g-sn96-5ag3cu0-5', price: 739 },
  ], en: { name: 'Lead-free flux-core solder with silver', use: 'The iFixit wire (1 mm, 12 g) is enough for one scale. It has 0.3% silver and melts at 227 °C, the same as solder without silver. The Stannol wire (0.5 mm, 100 g) has 3% silver, melts at 217–220 °C and pays off for several scales.', links: [
    { shop: 'iFixit EU', url: 'https://www.ifixit.com/en-eu/products/lead-free-solder', price: 5.95, currency: 'EUR' },
    { shop: 'Amazon.de', label: 'Stannol', url: 'https://www.amazon.de/dp/B07T5X61XB?tag=uloskop-21', affiliate: true },
  ] } },
  { id: 'multimetr-pro', img: 'multimetr.webp', name: 'Multimetr UNI-T UT161D', qty: '1', use: 'Změří i mikroampéry, takže ověříte odběr váhy ve spánku, a má teplotní sondu. Pozor na podobný UT161B, ten sondu nemá.', links: [{ shop: 'AtosElektro', url: 'https://shop.atoselektro.cz/multimetr-uni-t-ut161d_d479220.html', price: 1789 }], en: { name: 'UNI-T UT161D multimeter', use: 'Also measures microamps, so you can check the sleep current of the scale, and has a temperature probe.', links: [
    { shop: 'Amazon.de', url: 'https://www.amazon.de/dp/B098XXX1SN?tag=uloskop-21', affiliate: true },
    { shop: 'AliExpress', label: 'search', url: 'https://www.aliexpress.com/w/wholesale-UNI-T-UT161D.html' },
  ] } },
  { id: 'kleste-pro', img: 'kleste.webp', name: 'Automatické odizolovací kleště Knipex MultiStrip 10', qty: '1', use: 'Samy se přizpůsobí vodičům 0,03–10 mm², takže zvládnou i ty nejtenčí ve váze.', links: [
    { shop: '365tools', url: 'https://www.365tools.cz/auto-odizolovaci-kleste-klestovy-tvar-multistrip-10-knipex/kleste-odizolovaci-samonastavitelne-12-42-195-knipex', price: 2017 },
    { shop: 'Scanled', url: 'https://www.scanled.cz/knipex-12-42-195-multistrip-10-automaticke-odizolovaci-kleste-195-mm', price: 2109 },
    { shop: 'Amazon.de', url: 'https://www.amazon.de/dp/B000CDSQE2?tag=uloskop-21', affiliate: true },
  ], en: { name: 'Knipex MultiStrip 10 automatic wire strippers', use: 'They adjust themselves to wires of 0.03–10 mm², including the thinnest ones in the scale.', links: [
    { shop: 'Amazon.de', url: 'https://www.amazon.de/dp/B000CDSQE2?tag=uloskop-21', affiliate: true },
  ] } },
]

export const sharedTools: Part[] = [
  { id: 'buzirky', img: 'buzirky.webp', name: 'Sada smršťovacích bužírek', qty: '1', use: 'Izolace každého spoje', links: [{ shop: 'Drátek', url: 'https://dratek.cz/arduino-platforma/1617-127-ks-sada-cernych-odolnych-smrstujicich-trubic.html', price: 45 }, { shop: 'LaskaKit', url: 'https://www.laskakit.cz/laskakit-sada-smrstovacich-buzirek-v-boxu-560ks/', price: 158 }], en: { name: 'Heat-shrink tubing set', use: 'Insulates every joint', links: [
    { shop: 'LaskaKit', url: 'https://www.laskakit.cz/en/laskakit-sada-smrstovacich-buzirek-v-boxu-560ks/', price: 6.46, currency: 'EUR' },
    { shop: 'AliExpress', label: 'search', url: 'https://www.aliexpress.com/w/wholesale-heat-shrink-tubing-set.html' },
  ] } },
  { id: 'vrtacka', img: 'vrtacka.webp', name: 'Vrtačka a stupňovitý vrták se stupněm 13 mm', qty: '1', use: 'Otvory pro konektory v krabici', en: { name: 'Drill and a step drill bit with a 13 mm step', use: 'Holes for the connectors in the box' } },
]

export const tools = [...cheapTools, ...proTools, ...sharedTools]

// shortcut: fixed rate of 24.5 Kč per euro, update it with the prices
export const inKc = (l?: ShopLink) => (l?.price ?? 0) * (l?.currency === 'EUR' ? 24.5 : 1)

/** Price of a set at the first listed shop, rounded to hundreds of Kč. */
export const setPrice = (list: Part[]) => Math.round(list.reduce((sum, p) => sum + inKc(p.links?.[0]), 0) / 100) * 100

/** The list in the language of the page. */
export const localParts = (list: Part[], en: boolean) => en ? list.map(p => ({ ...p, links: undefined, ...p.en })) : list

export const hasAffiliate = (en: boolean) => localParts([...parts, ...tools], en).some(p => p.links?.some(l => l.affiliate))

export const priceText = (l: ShopLink, en: boolean) => !l.price
  ? ''
  : l.currency === 'EUR'
    ? en ? `€${l.price.toFixed(2)}` : `${l.price.toLocaleString('cs-CZ')} €`
    : `${l.price.toLocaleString('cs-CZ')} ${en && !l.currency ? 'CZK' : l.currency ?? 'Kč'}`
