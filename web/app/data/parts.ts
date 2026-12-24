// The only place with shop links. When a shop gives us an affiliate link, replace `url`
// and add `affiliate: true`: the label, the notice and rel="sponsored" then appear by themselves.
export interface ShopLink { shop: string, url: string, label?: string, affiliate?: boolean }
export interface Part { id: string, name: string, qty: string, use: string, links?: ShopLink[], hint?: string }

export const parts: Part[] = [
  { id: 'vaha', name: 'Plošinová váha Steinberg SBS-PF-150/10A, 150 kg, 50 × 40 cm', qty: '1', use: 'Rám, plošina a tenzometr', links: [{ shop: 'expondo', url: 'https://www.expondo.cz/steinberg-systems-plosinova-vaha-150-kg-10-g-50-x-40-cm-10030324' }] },
  { id: 'deska', name: 'LaskaKit Meteo Mini v4.1 (ESP32-C3)', qty: '1', use: 'Řídicí deska s Wi-Fi a solární nabíječkou', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/laskakit-meteo-mini/' }] },
  { id: 'prevodnik', name: 'MIKROE Load Cell 2 Click (NAU7802)', qty: '1', use: 'Převodník pro tenzometr', links: [{ shop: 'MIKROE', url: 'https://www.mikroe.com/load-cell-2-click' }] },
  { id: 'kabel-i2c', name: 'Kabel µŠup / STEMMA QT → Dupont samice, 4 piny', qty: '1', use: 'Propojení převodníku s deskou', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/--sup--stemma-qt--qwiic-jst-sh-4-pin-kabel-dupont-samice/' }] },
  { id: 'kabel-teplomery', name: 'Kabel JST-SH 3pin, 10 cm, oboustranný', qty: '1', use: 'Přívod teploměrů do desky', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/jst-sh-3-1-0mm-3pin-konektor-s-kabelem-10cm--oboustranny/' }] },
  { id: 'kabel-solar', name: 'Kabel JST-PH 2pin, 20 cm, konektor na jednom konci', qty: '1', use: 'Přívod od zásuvky SP13 do desky', hint: 'GME, zboží č. 899-643' },
  { id: 'baterie', name: 'Akumulátor LaskaKit Li-Ion 2×18650 1S2P, 6400 mAh, s ochranou', qty: '1', use: 'Napájení', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/geb-li-ion-baterie-2x18650-1s2p-3-7v-6400mah/' }] },
  { id: 'panel', name: 'Solární panel SP66 6 V / 6 W s kabelem 4,9 m a držákem', qty: '1', use: 'Dobíjení' },
  { id: 'teplomery', name: 'Teplotní sonda DS18B20, vodotěsná, 100 cm', qty: '2', use: 'Teplota tenzometru a krabice', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/dallas-digitalni-vodotesne-cidlo-teploty-ds18b20-1m/' }] },
  { id: 'krabice', name: 'Instalační krabička 158 × 90 × 60 mm, IP65', qty: '1', use: 'Kryt elektroniky', hint: 'Hadex, typ SP-F2-2' },
  { id: 'pruchodky', name: 'Kabelová průchodka PG7 (kabel 3–6,5 mm)', qty: '2', use: 'Utěsnění kabelů', links: [{ shop: 'LaskaKit', url: 'https://www.laskakit.cz/kabelova-vodotesna-pruchodka--seda/' }] },
  { id: 'konektor', name: 'Konektor SP13 IP68, 2 piny: zásuvka a vidlice', qty: '1+1', use: 'Odpojitelný přívod od panelu', links: [
    { shop: 'LaskaKit', label: 'Zásuvka', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-2p--panel/' },
    { shop: 'LaskaKit', label: 'Vidlice', url: 'https://www.laskakit.cz/konektor-sp13-ip68-13mm-2p--kabel/' },
  ] },
  { id: 'svorky', name: 'Svorka WAGO 221-413 (3 vodiče)', qty: '3', use: 'Spojení teploměrů' },
]

export const hasAffiliate = parts.some(p => p.links?.some(l => l.affiliate))
