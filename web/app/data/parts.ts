// The only place with shop links. When a shop gives us an affiliate link, replace `url`
// and add `affiliate: true`: the label, the notice and rel="sponsored" then appear by themselves.
export interface ShopLink { shop: string, url: string, label?: string, affiliate?: boolean }
export interface Part { id: string, name: string, qty: string, use: string, links?: ShopLink[] }

export const parts: Part[] = [
  { id: 'vaha', name: 'Plošinová váha Steinberg SBS-PF-150/10A, 150 kg, 50 × 40 cm', qty: '1', use: 'Rám, plošina a tenzometr', links: [{ shop: 'expondo', url: 'https://www.expondo.cz/steinberg-systems-plosinova-vaha-150-kg-10-g-50-x-40-cm-10030324' }] },
  { id: 'deska', name: 'LaskaKit Meteo Mini v4.1 (ESP32-C3)', qty: '1', use: 'Řídicí deska s Wi-Fi a solární nabíječkou', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/laskakit-meteo-mini/' }] },
  { id: 'prevodnik', name: 'MIKROE Load Cell 2 Click (NAU7802)', qty: '1', use: 'Převodník pro tenzometr', links: [{ shop: 'MIKROE', url: 'https://www.mikroe.com/load-cell-2-click' }] },
  { id: 'kabel-i2c', name: 'Kabel µŠup / STEMMA QT → Dupont samice, 4 piny', qty: '1', use: 'Propojení převodníku s deskou', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/--sup--stemma-qt--qwiic-jst-sh-4-pin-kabel-dupont-samice/' }] },
  { id: 'kabel-teplomery', name: 'Kabel JST-SH 3pin, 10 cm, oboustranný', qty: '1', use: 'Přívod teploměrů do desky', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/jst-sh-3-1-0mm-3pin-konektor-s-kabelem-10cm--oboustranny/' }] },
  { id: 'kabel-solar', name: 'Kabel JST-PH 2pin, varianta 20 cm', qty: '1', use: 'Přívod od zásuvky SP13 do desky', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/jst-ph-2-2mm-2pin-konektor-s-kabelem-female-male--10cm/' }] },
  { id: 'baterie', name: 'Akumulátor LaskaKit Li-Ion 2×18650 1S2P, 6400 mAh, s ochranou', qty: '1', use: 'Napájení', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/geb-li-ion-baterie-2x18650-1s2p-3-7v-6400mah/' }] },
  { id: 'panel', name: 'Solární panel SP66-50W, 6 V / 6 W, s kabelem 4,9 m a držákem', qty: '1', use: 'Dobíjení', links: [{ shop: 'SMD LED žárovky', url: 'https://www.smdledzarovky.cz/sp66-50w-solarni-panel-6v-6w' }] },
  { id: 'teplomery', name: 'Teplotní sonda DS18B20, vodotěsná, 100 cm', qty: '2', use: 'Teplota tenzometru a krabice', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/dallas-digitalni-vodotesne-cidlo-teploty-ds18b20-1m/' }] },
  { id: 'krabice', name: 'Instalační krabička SP-F2-2, 158 × 90 × 60 mm, IP65', qty: '1', use: 'Kryt elektroniky', links: [{ shop: 'Hadex', url: 'https://www.hadex.cz/p/o165b-instalacni-krabicka-sp-f2-2-158x90x60mm-vodotesna' }] },
  { id: 'konektor-vaha', name: 'Konektor SP13 IP68, 4 piny: zásuvka a vidlice', qty: '1+1', use: 'Odpojitelný kabel tenzometru', links: [
    { shop: 'LaskaKit', label: 'Zásuvka', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-4p--panel/' },
    { shop: 'LaskaKit', label: 'Vidlice', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-4p--kabel/' },
  ] },
  { id: 'konektor-teplomer', name: 'Konektor SP13 IP68, 3 piny: zásuvka a vidlice', qty: '1+1', use: 'Odpojitelný teploměr na tenzometru', links: [
    { shop: 'LaskaKit', label: 'Zásuvka', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-3p--panel/' },
    { shop: 'LaskaKit', label: 'Vidlice', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-3p--kabel/' },
  ] },
  { id: 'konektor-panel', name: 'Konektor SP13 IP68, 2 piny: zásuvka a vidlice', qty: '1+1', use: 'Odpojitelný solární panel', links: [
    { shop: 'LaskaKit', label: 'Zásuvka', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-2p--panel/' },
    { shop: 'LaskaKit', label: 'Vidlice', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-2p--kabel/' },
  ] },
]

export const tools: Part[] = [
  { id: 'pajka', name: 'Páječka s regulací teploty, například Yihua 928D-V', qty: '1', use: 'Bez pájení váhu nesestavíte.', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/yihua-928d-v---digitalni-hrotova-pajka-s-regulaci-teploty/' }] },
  { id: 'cin', name: 'Trubičkový cín 0,5 mm', qty: '1', use: 'Na konektory a propojku JP1', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/trubickova-pajka-sn-99-3-cu-0-7-0-5mm-50g/' }] },
  { id: 'multimetr', name: 'Multimetr s prozváněčkou, například XL830L', qty: '1', use: 'Kontrola polarity a spojů', links: [{ shop: 'Hadex', url: 'https://www.hadex.cz/p/r119-multimetr-xl830l' }] },
  { id: 'kleste', name: 'Odizolovací kleště na tenké vodiče, například iFixit (30–10 AWG)', qty: '1', use: 'Stažení izolace z kabelů. Běžné kleště od 0,2 mm² tenké vodiče konektorů JST nechytí.', links: [{ shop: 'Alza', url: 'https://www.alza.cz/hobby/ifixit-mandible-wire-strippers-d13073391.htm' }] },
  { id: 'buzirky', name: 'Sada smršťovacích bužírek', qty: '1', use: 'Izolace každého spoje', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/laskakit-sada-smrstovacich-buzirek-v-boxu-560ks/' }] },
  { id: 'vrtacka', name: 'Vrtačka a stupňovitý vrták se stupněm 13 mm', qty: '1', use: 'Otvory pro konektory v krabici' },
]

export const hasAffiliate = [...parts, ...tools].some(p => p.links?.some(l => l.affiliate))
