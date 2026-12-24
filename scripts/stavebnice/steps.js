// All steps of the picture manual: texts, parts and 3D scenes. build.ts turns this into HTML + pictures.
import * as M from './models.js'
const { C, D, group, at, box, tube, cylX, cylY, fan } = M

// Parts and tools shown in the boxes: [name, model, camera angle]
export const items = {
  vaha: ['Plošinová váha', () => M.vaha({ mast: true })],
  deska: ['Meteo Mini', () => at(M.deska(), 0, 0, 0, 0, 0)],
  click: ['Load Cell 2 Click', () => M.click()],
  kabelI2C: ['Kabel µŠup → Dupont', () => group(M.jstsh(4), ['k', 'r', 'b', 'y'].map((c, i) => [tube([[2, 0, i - 1.5], [16, 0, i * 1.4 - 2], [34, 0, i * 5 - 7.5]], 0.6, M.W[c]), box(13, 2.5, 2.5, C.dark, 40, 0, i * 5 - 7.5)]))],
  kabelSH: ['Kabel JST-SH, 3 piny', () => group(M.jstsh(3), at(M.jstsh(3), 60, 0, 0), ['k', 'r', 'y'].map((c, i) => tube([[2, 0, i - 1], [20, 0, i * 1.6 + 2], [40, 0, i * 1.6 - 5], [58, 0, i - 1]], 0.6, M.W[c])))],
  kabelPH: ['Kabel JST-PH, 2 piny, 20 cm', () => group(at(M.jstph(-90 * D)), ['r', 'k'].map((c, i) => tube([[3, 0, i * 2 - 1], [18, 0, i * 3 + 4], [36, 0, i * 3 - 6], [54, 0, i * 3 - 1]], 0.9, M.W[c])))],
  baterie: ['Akumulátor 6400 mAh', () => group(M.baterie(), ['r', 'k'].map((c, i) => tube([[-38, 10, i * 3], [-52, 6, i * 3 + 8], [-46, 2, i * 3 + 24]], 1, M.W[c])), at(M.jstph(), -44, 2, 30))],
  panel: ['Solární panel 6 W', () => at(M.panel(), 0, 0, 0, 35 * D, 0, 0)],
  sonda: ['Teploměr DS18B20', () => group(M.sonda(), tube([[-9, 0, 0], [-34, 0, 4], [-52, 0, 26], [-20, 0, 34], [14, 0, 26]], 2, C.black), at(fan(14, 0, 26, ['k', 'r', 'y'], { gap: 3, r: 0.7 })))],
  krabice: ['Krabička 158 × 90 × 60', () => M.krabice({ holes: false, back: false, lid: true })],
  vidlice4: ['Vidlice SP13, 4 piny', () => at(M.vidlice(4), 0, 0, 0, 0, 180 * D)], zasuvka4: ['Zásuvka SP13, 4 piny', () => at(M.zasuvka(4), 0, 0, 0, 0, 180 * D)],
  vidlice3: ['Vidlice SP13, 3 piny', () => at(M.vidlice(3), 0, 0, 0, 0, 180 * D)], zasuvka3: ['Zásuvka SP13, 3 piny', () => at(M.zasuvka(3), 0, 0, 0, 0, 180 * D)],
  vidlice2: ['Vidlice SP13, 2 piny', () => at(M.vidlice(2), 0, 0, 0, 0, 180 * D)], zasuvka2: ['Zásuvka SP13, 2 piny', () => at(M.zasuvka(2), 0, 0, 0, 0, 180 * D)],
  kus: ['Kus kabelu z kroku 4', () => group(cylX(3, 60, '#8b9298', -30), fan(30, 0, 0, ['w', 'k', 'g', 'r'], { gap: 3.4 }), fan(-30, 0, 0, ['w', 'k', 'g', 'r'], { gap: 3.4, dir: -1 }))],
  pulka: ['Půlka kabelu z kroku 10', () => group(M.jstsh(3), fan(2, 0, 0, ['k', 'r', 'y'], { len: 26, gap: 2.6, r: 0.6 }))],
  buzirka: ['Smršťovací bužírka', () => M.buzirka(16, 3)], buzirkaR: ['Červená bužírka', () => M.buzirka(16, 3, C.red)],
  sroub: ['Šroub M5 × 10', () => M.sroub()], matice: ['Matice M5', () => M.matice5()],
  desticka: ['Nosná destička', () => M.desticka()], silikagel: ['Silikagel', () => M.silikagel()],
  dlazdice: ['Dlaždice', () => box(300, 40, 300, '#c9ccca')], ul: ['Úl', () => M.ul()], zavazi: ['Závaží', () => M.kotouc()],
  pajka: ['Páječka', M.T.pajka], cin: ['Cín', M.T.cin], multimetr: ['Multimetr', () => at(M.T.multimetr(), 0, 0, 0, 40 * D)], kleste: ['Odizolovací kleště', M.T.kleste], stipacky: ['Štípačky', M.T.stipacky],
  sroubovak: ['Šroubovák', M.T.sroubovak], imbus: ['Imbusový klíč', M.T.imbus], vrtacka: ['Vrtačka', M.T.vrtacka], telefon: ['Telefon', M.T.telefon], pocitac: ['Počítač', M.T.pocitac],
  usb: ['Kabel USB-C', M.T.usb], lak: ['Lak a štětec', M.T.lak], silikon: ['Neutrální silikon', M.T.silikon], paska: ['Lepicí páska', M.T.paska], vodovaha: ['Vodováha', M.T.vodovaha],
}

export const NAMES = { w: 'bílý', k: 'černý', g: 'zelený', r: 'červený', y: 'žlutý', b: 'modrý' }
const card = cs => cs.map((c, i) => [i + 1, c, NAMES[c]])

// loose cable on the table with a sheath, fanned wires on the right end
const kabel = (cols, { x = 0, gap = 7, len = 24, r = 1.4, sheath = 3.4, from = -90, rovne = 22 } = {}) => group(tube([[from, 0, 18], [from + 18, 0, 9], [x - rovne - 6, 0, 0.6], [x - rovne, 0, 0], [x, 0, 0]], sheath, '#6d757c'), fan(x, 0, 0, cols, { gap, len, r }))

// plug pulled apart on its cable
function navleceni(cols) {
  const plug = group(at(M.matka(), -70), at(M.tesneni(), -48), at(M.telo(), -30))
  return { objs: [kabel(cols, { x: 14, from: -130, gap: 6, len: 18, rovne: 92 })], hi: [plug], arrows: [[[-62, 20, 0], [-34, 20, 0]]], labels: [[[-66, -11, 9], 'matice'], [[-45, -11, 7], 'těsnění'], [[-14, -13, 9], 'tělo']], az: -20 }
}
// wires soldered to the back of the plug insert (or of the socket)
function pajeni(cols, n, { socket = false } = {}) {
  const p = M.pins(n), gold = group(), tubes = group()
  // order pins so that wires do not cross: left to right as drawn, numbers are given by the badges
  cols.forEach((c, i) => {
    const [y, z] = p[i], o = (i - (n - 1) / 2) * 9
    gold.add(tube([[-62, 0, o * 0.25], [-46, y * 0.6, o], [-30, y, z * 1.8], [-18, y, z], [-9, y, z]], 1.35, M.W[c]))
    tubes.add(at(M.buzirka(9, 2.1, c === 'r' ? '#a62418' : C.black), -40, 0, 0))
    const b = tubes.children[i]; b.position.set(-44 + 0, y * 0.6, o)
  })
  const ins = socket ? at(M.zasuvka(n, { nut: false }), 0, 0, 0, 0, 180 * D) : at(M.insert(n, -1), 0)
  return { ins, gold, tubes }
}
const spoj = (cols, n, socket, extra = {}) => {
  const { ins, gold, tubes } = pajeni(cols, n, { socket })
  return { objs: [gold, tubes, tube([[-120, 0, 14], [-90, 0, 4], [-62, 0, 0]], 3.6, '#6d757c')], hi: [ins], card: card(cols), arrows: [[[-38, 19, 0], [-17, 19, 0]]], az: -48, el: 34, ...extra }
}

const ZAS = [4, 3, 2]
const vKrabici = g => { M.HOLES.forEach((x, i) => g.add(at(M.zasuvka(ZAS[i]), x, 27, 45, 0, 90 * D))); return g }
const krabZas = () => vKrabici(group(M.krabice()))
// board + click next to the box, as they lie during the bench test
const dp = (px, py, y) => M.bp(px, py, y)
const stul = () => ({ d: M.deska(), c: at(M.click(), -62, 9, 6) })
const dupont = () => ['k', 'r', 'b', 'y'].map((c, i) => {
  const n = [8, 7, 11, 12][i], [cx, , cz] = M.clickPin(n), P = [cx - 62, 0, cz + 6], S = dp(410, 231 + i * 12, 2.4)
  return { c, n, P, S }
})
const kabelDupont = () => group(dupont().map(({ c, P, S }, i) => [tube([[P[0], -10, P[2]], [P[0], -16, P[2] + 6], [P[0] + 8, -14, 44 + i * 3], [6, -12, 54 + i * 3], [30, -4, 40 + i * 3], [28 + i * 2, 2, S[2] + 6], [S[0] + 6, 2.4, S[2]], [S[0], 2.4, S[2]]], 0.8, M.W[c]), box(2.6, 11, 2.6, C.dark, P[0], -7, P[2])]), at(M.jstsh(4), S0()[0], 2.4, S0()[2]))
const S0 = () => dp(400, 249, 2.4)
const svorky = () => group(['w', 'k', 'g', 'r'].map((c, i) => tube([[-70.6 + i * 5.4 + (i > 1 ? 0.6 : 0), 13, -14], [-70.6 + i * 5.4, 13, -22], [-76 + i * 9, 10, -40], [-61 + i * 0.7, 5.4, -62]], 1.1, M.W[c])), tube([[-60, 5, -61], [-62, 4, -78], [-80, 3, -96]], 3, '#6d757c'))
const pulkaVDesce = (x = 0) => group(at(M.jstsh(3), ...dp(40, 501, 2.4)), ['y', 'r', 'k'].map((c, i) => tube([[dp(36, 0)[0], 2.4, dp(0, 489 + i * 12)[2]], [-20, 2.4, 16 + i * 1.6], [-32, 2, 30 + i * 2], [-24, 2, 48 + i * 2]], 0.6, M.W[c])))
const usbPlug = () => group(box(9, 2.8, 8, C.steel, -20.5, 2.4, -12), box(18, 6, 11, C.dark, -33, 2.4, -12), tube([[-40, 2.4, -12], [-44, 2.4, -14], [-45, 2, -34], [-36, 2, -62]], 2, C.dark))
const phDo = (px, cols, len = 40) => { const [x, , z] = dp(px, 10); return group(at(M.jstph(180 * D), x, 4.2, z - 3, 0, 0, 0), cols.map((c, i) => tube([[x + i * 2 - 1, 4.2, z - 6], [x + i * 2 - 1, 5, z - 18], [x + i * 3 + 4, 4, z - len]], 0.9, M.W[c]))) }

const krabNaVaze = (dy = 0, dz = 0) => { const g = vKrabici(group(M.krabice({ lid: true, screws: true }))); const i = group(g); g.rotation.x = 90 * D; i.position.set(0, 90 + dy, 136 + dz); return i }
const zdola = (n, x, y = 45) => { const g = group(M.vidlice(n)); g.rotation.z = 90 * D; const o = group(g); o.position.set(x, y - 52, 163); return o }

export const chapters = [
  { id: 'vaha', title: 'Váha', goal: 'Z váhy zůstane plošina s kabelem.', result: () => ({ objs: [M.vaha(), tube([[0, 60, -120], [10, 30, -190], [80, 3, -250], [190, 3, -240]], 4, '#6d757c'), at(fan(190, 3, -240, ['w', 'k', 'g', 'r'], { gap: 9, len: 34, r: 2.4, bare: 9 }))], az: 150 }), detail: [1, 2], steps: [
    { t: 'Odšroubujte sloupek s displejem.', parts: { vaha: 1 }, tools: ['sroubovak'], sc: () => ({ objs: [M.vaha()], hi: [at(M.sloupek(), 0, 120, 0)], arrows: [[[90, 250, -222], [90, 420, -222]]], az: -35, el: 24 }) },
    { t: 'Vyfoťte popisky u vodičů. Pak konektor odstřihněte těsně u něj.', tools: ['telefon', 'stipacky'], sc: () => {
      const cut = group(['w', 'k', 'g', 'r'].map((c, i) => tube([[-14, 0, i * 5 - 7.5], [0, 0, i * 5 - 7.5], [24, 0, i * 5 - 7.5]], 1.4, M.W[c])), box(14, 9, 26, C.white, 30, 0, 0))
      const pcb = group(box(90, 2, 70, '#2c7a4b', 82, -4, 0), box(12, 9, 28, C.cream, 45, 1, 0), box(22, 3, 22, C.dark, 92, -1, 4))
      return { objs: [tube([[-120, 0, 14], [-70, 0, 4], [-32, 0, 0]], 4, '#6d757c'), fan(-32, 0, 0, ['w', 'k', 'g', 'r'], { gap: 5, len: 18, r: 1.4, bare: 0 }), cut, pcb], scissors: [8, 4, 0], labels: [[[60, -2, -22], 'E+  E−  A+  A−']], az: -28 } } },
    { t: 'Odizolujte 5 mm na každém vodiči a změřte odpory.', tools: ['kleste', 'multimetr'], note: 'Když barvy nesedí s fotkou, řiďte se fotkou. Pár s nejvyšším odporem je napájení E+/E−.', sc: () => ({ objs: [kabel(['w', 'k', 'g', 'r'], { gap: 13, len: 34, r: 1.9, sheath: 4.5 })], table: [['w', 'k', '≈ 400 Ω'], ['g', 'r', '≈ 350 Ω']], az: -48 }) },
    { t: 'Z volného konce odstřihněte 20 cm. Kousek si schovejte pro krok 7.', tools: ['stipacky'], sc: () => ({ objs: [tube([[-110, 0, 22], [-70, 0, 8], [-30, 0, 0], [-12, 0, 0]], 4, '#6d757c')], hi: [group(cylX(4, 84, '#6d757c', 4), fan(88, 0, 0, ['w', 'k', 'g', 'r'], { gap: 6, len: 18, r: 1.5 }))], scissors: [-4, 4, 0], dims: [[[4, 0, 26], [108, 0, 26], '20 cm']], az: -25 }) },
  ] },
  { id: 'konektory', title: 'Tři konektory', goal: 'Každý kabel půjde odpojit. Číslo najdete u každého pinu.', result: () => ({ objs: [4, 3, 2].flatMap((n, i) => [at(M.vidlice(n), -52, 0, i * 34 - 34), at(M.zasuvka(n), 24, 0, i * 34 - 34), tube([[-120, 0, i * 34 - 28], [-80, 0, i * 34 - 34], [-52, 0, i * 34 - 34]], 3.4, '#6d757c')]), labels: [4, 3, 2].map((n, i) => [[60, 0, i * 34 - 34], `${n} piny`]), az: -30 }), detail: [4, 5, 6, 8], steps: [
    { t: 'Na kabel váhy navlékněte matici, těsnění a tělo vidlice.', parts: { vidlice4: 1 }, note: 'Kabel tenčí než 4 mm zesilte pod těsněním bužírkou.', sc: () => navleceni(['w', 'k', 'g', 'r']) },
    { t: 'Připájejte čtyři vodiče, na spoje stáhněte bužírky a vidlici sešroubujte.', parts: { buzirka: 4 }, tools: ['pajka', 'cin'], note: 'Bužírky navlékněte dřív, než začnete pájet. Stínění, pokud ho kabel má, patří na pin 2.', sc: () => spoj(['w', 'k', 'g', 'r'], 4, false) },
    { t: 'Kousek kabelu připájejte stejně k zásuvce.', parts: { zasuvka4: 1, kus: 1, buzirka: 4 }, tools: ['pajka', 'cin', 'kleste'], sc: () => spoj(['w', 'k', 'g', 'r'], 4, true) },
    { t: 'Spojte vidlici se zásuvkou a změřte odpory na volných koncích.', tools: ['multimetr'], note: 'Stejné hodnoty jako v kroku 3. Pak konektor zase rozpojte.', sc: () => ({ objs: [at(M.vidlice(4), -58), tube([[-120, 0, 10], [-86, 0, 2], [-58, 0, 0]], 3.4, '#6d757c'), at(M.zasuvka(4), 16), tube([[28, 0, 0], [50, 0, 0], [66, 0, 0]], 3.4, '#6d757c'), fan(66, 0, 0, ['w', 'k', 'g', 'r'], { gap: 8, len: 22, r: 1.4 })], table: [['w', 'k', '≈ 400 Ω'], ['g', 'r', '≈ 350 Ω']], arrows: [[[-34, 22, 0], [-6, 22, 0]]], az: -35 }) },
    { t: 'Na první teploměr navlékněte vidlici se 3 piny a připájejte ji.', parts: { sonda: 1, vidlice3: 1, buzirka: 3 }, tools: ['pajka', 'cin'], sc: () => spoj(['k', 'r', 'y'], 3, false) },
    { t: 'Kabel se dvěma bílými konektory přestřihněte v půlce.', parts: { kabelSH: 1 }, tools: ['stipacky'], note: 'Druhá půlka je rezerva.', sc: () => ({ objs: [at(M.jstsh(3), 32), ['k', 'r', 'y'].map((c, i) => tube([[30, 0, i * 1.2 - 1.2], [18, 0, i * 2 - 2], [3, 0, i * 2 - 2]], 0.6, M.W[c]))].flat(), hi: [group(at(M.jstsh(3), -32), ['k', 'r', 'y'].map((c, i) => tube([[-30, 0, i * 1.2 - 1.2], [-18, 0, i * 2 - 2], [-3, 0, i * 2 - 2]], 0.6, M.W[c])))], scissors: [0, 1, 0], az: -25 }) },
    { t: 'Půlku zasuňte do IO10. Multimetrem určete vodiče a označte si je. Pak ji vytáhněte.', parts: { deska: 1 }, tools: ['multimetr'], warn: 'Barvy kabelu mohou být jiné než na obrázku. Rozhoduje měření: vodič spojený s mínusem desky je GND.', sc: () => ({ objs: [M.deska()], hi: [pulkaVDesce()], pcard: [['GND', 'k'], ['3V3', 'r'], ['IO10', 'y']], labels: [[dp(60, 440, 6), 'IO1 ne', 'bad'], [dp(75, 501, 6), 'IO10', 'ok']], az: -38, el: 46, focus: [-10, 0, 14, 62] }) },
    { t: 'Na každý pin zásuvky připájejte dva vodiče: z druhého teploměru a z půlky kabelu.', parts: { zasuvka3: 1, sonda: 1, pulka: 1, buzirka: 3 }, tools: ['pajka', 'cin'], sc: () => {
      const s = pajeni(['k', 'r', 'y'], 3, { socket: true }), g = group(['k', 'r', 'y'].map((c, i) => { const [y, z] = M.pins(3)[i], o = (i - 1) * 9; return tube([[-104, 0, 34 + i * 1.4], [-72, 0, 26 + o * 0.4], [-54, y * 0.6, o * 1 + 3], [-46, y * 0.6, o]], 0.9, M.W[c]) }), at(M.jstsh(3), -106, 0, 35.4))
      return { objs: [s.gold, s.tubes, g, tube([[-150, 0, -30], [-100, 0, -20], [-62, 0, 0]], 3, '#6d757c'), at(M.sonda(), -158, 0, -31, 0, 180 * D)], hi: [s.ins], pcard: [['1 · GND', 'k'], ['2 · 3V3', 'r'], ['3 · IO10', 'y']], labels: [[[-182, 12, -32], 'teploměr č. 2'], [[-108, 0, 46], 'do desky']], az: -40, el: 38 } } },
    { t: 'Z kabelu panelu odstřihněte koncovku. Na slunci najděte plus a označte ho červenou bužírkou.', parts: { panel: 1, buzirkaR: 1 }, tools: ['stipacky', 'multimetr'], note: 'Naprázdno naměříte asi 6–7,5 V.', sc: () => ({ objs: [at(M.panel(), -60, 60, -60, 40 * D, 0, 0), tube([[-60, 20, -70], [-20, 2, 60], [60, 2, 90], [104, 2, 84]], 4, C.black), tube([[104, 2, 84], [122, 2, 76], [146, 2, 72]], 2.4, C.black), tube([[104, 2, 84], [122, 2, 94], [146, 2, 98]], 2.4, C.black), tube([[146, 2, 72], [154, 2, 72]], 1.6, C.gold), tube([[146, 2, 98], [154, 2, 98]], 1.6, C.gold)], hi: [at(M.buzirka(16, 4.4, C.red), 126, 2, 74.5, 0, 0.1)], labels: [[[166, 4, 70], '+', 'ok'], [[166, 4, 100], '−']], sun: true, az: -25 }) },
    { t: 'Navlékněte vidlici se 2 piny a připájejte ji. Plus na pin 1.', parts: { vidlice2: 1, buzirka: 3 }, tools: ['pajka', 'cin'], note: 'Kabel je tenký, pod těsněním ho zesilte bužírkou.', sc: () => spoj(['r', 'k'], 2, false, { card: [[1, 'r', 'plus'], [2, 'k', 'minus']] }) },
    { t: 'Kabel JST-PH připájejte k zásuvce se 2 piny.', parts: { zasuvka2: 1, kabelPH: 1, buzirka: 2 }, tools: ['pajka', 'cin'], sc: () => { const s = pajeni(['r', 'k'], 2, { socket: true }); return { objs: [s.gold, s.tubes, ['r', 'k'].map((c, i) => tube([[-62, 0, (i - 0.5) * 2.2], [-84, 0, i * 3 + 4], [-108, 0, i * 3 - 2]], 1.35, M.W[c])), at(M.jstph(-90 * D), -112, 0, -0.5)].flat(), hi: [s.ins], card: card(['r', 'k']), az: -48, el: 34 } } },
  ] },
  { id: 'krabice', title: 'Krabička', goal: 'Tři zásuvky ven, elektronika dovnitř.', result: () => ({ objs: [krabZas()], az: -25, el: 38 }), detail: [3], steps: [
    { t: 'Do dlouhé úzké stěny vyvrtejte tři otvory Ø 13 mm.', parts: { krabice: 1 }, tools: ['vrtacka'], note: 'Rozměry jsou orientační. Nejdřív se podívejte dovnitř a otvory posuňte mimo sloupky a žebra.', sc: () => ({ objs: [M.krabice({ back: false })], dims: [[[-79, -6, 47], [-47, -6, 47], '32'], [[-47, -6, 47], [0, -6, 47], '47'], [[0, -6, 47], [47, -6, 47], '47'], [[47, -6, 47], [79, -6, 47], '32']], arrows: M.HOLES.map(x => [[x, 27, 92], [x, 27, 58]]), az: -18, el: 30 }) },
    { t: 'Do zadní stěny vyvrtejte čtyři otvory Ø 5,5 mm.', tools: ['vrtacka'], note: 'Otvory začistěte nožem.', sc: () => ({ objs: [M.krabice()], rings: M.BACK.map(([x, z]) => [[x, 3, -z], 6]), az: -8, el: 80 }) },
    { t: 'Zásuvky prostrčte zvenku a zevnitř dotáhněte maticí.', note: 'Zleva 4, 3 a 2 piny. Těsnění patří ven, pod límec. Kabely tu pro přehlednost nejsou.', sc: () => ({ objs: [M.krabice()], hi: M.HOLES.flatMap((x, i) => [at(M.zasuvka(ZAS[i], { nut: false }), x, 27, 88, 0, 90 * D), at(M.matice13(), x, 27, 26, 0, 90 * D)]), arrows: M.HOLES.map(x => [[x, 27, 74], [x, 27, 50]]), labels: M.HOLES.map((x, i) => [[x, 8, 104], `${ZAS[i]} piny`]), az: -18, el: 56 }) },
  ] },
  { id: 'elektronika', title: 'Elektronika', goal: 'Všechno se nejdřív zapojí a vyzkouší na stole.', result: () => { const s = stul(); return { objs: [s.d, s.c, kabelDupont(), svorky(), pulkaVDesce()], az: -20, el: 46 } }, detail: [6, 7, 8, 9, 10], steps: [
    { t: 'Spojte dvě plošky JP1 jednou kapkou cínu.', tools: ['pajka', 'cin'], warn: 'Bez USB i baterie. Cín se nesmí dotknout sousedních součástek.', sc: () => ({ objs: [M.deska()], jp1: true, az: 0, el: 89.9, focus: [0, 0, 0, 60] }) },
    { t: 'Čtyři vodiče od zásuvky přišroubujte do svorek převodníku.', parts: { click: 1 }, tools: ['sroubovak', 'kleste'], warn: 'Pořadí svorek určuje nápis na desce, ne obrázek.', sc: () => ({ objs: [at(M.click(), -62, 9, 6)], hi: [svorky()], pcard: [['E+', 'w'], ['E−', 'k'], ['A+', 'g'], ['A−', 'r']], az: 155, el: 42 }) },
    { t: 'Bílý konektor kabelu zasuňte do I²C na desce.', parts: { kabelI2C: 1 }, sc: () => { const S = S0(); return { objs: [M.deska()], hi: [group(at(M.jstsh(4), S[0] + 12, 2.4, S[2]), ['k', 'r', 'b', 'y'].map((c, i) => tube([[S[0] + 14, 2.4, S[2] - 1.5 + i], [S[0] + 24, 2.4, S[2] - 2 + i * 1.6], [S[0] + 42, 2.4, S[2] + i * 2.4]], 0.6, M.W[c])))], arrows: [[[S[0] + 11, 10, S[2]], [S[0] + 1, 10, S[2]]]], labels: [[[S[0] + 14, 3, S[2] - 15], 'I²C · 4 piny', 'ok']], az: 28, el: 44 } } },
    { t: 'Druhý konec nasaďte zespodu na čtyři piny převodníku.', warn: 'Pin 5V musí zůstat prázdný. Barvy kabelu nejdřív prozvoňte od konektoru: GND, 3V3, SDA, SCL.', sc: () => ({ clickmap: 'pohled shora · řiďte se potiskem', objs: [M.click()], az: 0, el: 89.9 }) },
    { t: 'Půlku kabelu od zásuvky se 3 piny zasuňte do IO10. Před zapnutím ji proměřte.', tools: ['multimetr'], warn: 'Pin 1 zásuvky musí vést na mínus desky. Mezi piny 2 a 3 naměříte asi 4,7 kΩ. Když ne, vraťte se ke kroku 19.', sc: () => ({ objs: [M.deska()], hi: [pulkaVDesce()], pcard: [['1 → mínus desky', 'k'], ['2 – 3 ≈ 4,7 kΩ', 'y']], labels: [[dp(75, 501, 6), 'IO10', 'ok']], az: -38, el: 46, focus: [-10, 0, 14, 62] }) },
    { t: 'Zapojte váhu a teploměr do krabičky, desku do počítače. Na uloskop.cz/flash nahrajte firmware.', tools: ['pocitac', 'usb'], note: 'Stránku otevřete v Chrome nebo Edge a dejte Živé měření. Oba teploměry nechte 10 minut vedle sebe. Rozdíl nad 0,5 °C znamená vadný kus. Když hmotnost při zatlačení klesá, prohoďte zelený a červený vodič ve svorkách.', sc: () => { const s = stul(); return { objs: [s.d, s.c, kabelDupont(), svorky(), pulkaVDesce()], hi: [usbPlug()], labels: [[[-24, 6, -44], 'USB-C', 'ok']], az: 12, el: 46 } } },
    { t: 'Změřte polaritu konektoru baterie. Teprve pak ho zasuňte do BATTERY a odpojte USB.', parts: { baterie: 1 }, tools: ['multimetr'], warn: 'Plus musí přijít na „+“ na desce. Červený vodič nemusí být plus.', sc: () => ({ objs: [M.deska()], hi: [phDo(243, ['r', 'k'], 30), at(M.baterie(), 40, 0, -64)], labels: [[[...dp(243, 60, 9)], 'BATTERY', 'ok']], az: -20, el: 42 }) },
    { t: 'Spojte panel se zásuvkou a změřte konektor JST-PH. Plus sedí? Zasuňte ho do SOLAR.', tools: ['multimetr'], warn: 'Měřte dřív, než konektor zasunete. Když plus nesedí, prohoďte vodiče na zásuvce.', sc: () => ({ objs: [M.deska()], hi: [phDo(136, ['r', 'k'], 44)], labels: [[[...dp(136, 60, 9)], 'SOLAR', 'ok']], az: -20, el: 42 }) },
    { t: 'Na stránce nastavení dejte Tára, pak závaží doprostřed a Kalibrovat.', tools: ['zavazi', 'pocitac'], note: 'Kotouče z posilovny předem převažte. Po sejmutí a vrácení závaží smí být rozdíl nejvýš 50 g.', sc: () => ({ objs: [M.vaha()], hi: [at(M.kotouc(), 0, 210, 0)], arrows: [[[150, 290, 0], [150, 170, 0]]], az: -35, el: 30 }) },
  ] },
  { id: 'zavreni', title: 'Zavření krabičky', goal: 'Desky chráněné lakem, baterie a teploměr uvnitř.', result: () => ({ objs: [vKrabici(group(M.krabice({ lid: true, screws: true })))], az: -25, el: 34 }), detail: [11], steps: [
    { t: 'Všechno odpojte. Obě desky natřete dvakrát tence lakem.', tools: ['lak', 'paska'], warn: 'Konektory, tlačítka a USB-C předem zakryjte páskou.', sc: () => { const m = (a, b, c, d) => { const [x0, , z0] = dp(a, c), [x1, , z1] = dp(b, d); return box(x1 - x0, 0.5, z1 - z0, C.yellow, (x0 + x1) / 2, 7.4, (z0 + z1) / 2) }, l = (a, b, c, d, y) => { const o = m(a, b, c, d); o.position.y = y; return o }
      return { objs: [M.deska(), l(95, 178, -4, 95, 7.2), l(202, 284, -4, 95, 7.2), l(12, 108, 100, 216, 4.6), l(352, 412, 208, 402, 4.4), l(28, 88, 395, 535, 4.4), l(346, 388, 98, 186, 1.3), l(374, 412, 452, 504, 1.3), l(300, 352, 2, 32, 1.3), at(M.click(), 44, 9, 0), box(23, 0.6, 9.4, C.yellow, 44, 18.9, -11)], az: -20, el: 48 } } },
    { t: 'Desky připevněte na destičku a destičku vložte do krabičky.', parts: { desticka: 1 }, sc: () => ({ objs: [vKrabici(group(M.krabice()))], hi: [at(group(M.desticka(), at(M.deska(), -26, 6, 0, 0, 0, 0), at(M.click(), 24, 11, 0)), 14, 74, -8)], arrows: [[[90, 100, 0], [90, 52, 0]]], az: -20, el: 42 }) },
    { t: 'Přilepte baterii, vedle ní položte druhý teploměr a silikagel. Vše zapojte zpátky.', parts: { silikagel: 1 }, tools: ['paska'], note: 'Rozložení přizpůsobte místu v krabičce. Kabely se nesmí skřípnout.', sc: () => ({ objs: [vKrabici(group(M.krabice())), at(group(M.desticka(), at(M.deska(), -26, 6, 0), at(M.click(), 24, 11, 0)), 22, 6, -8)], hi: [at(M.baterie(), -58, 4, -4, 0, 90 * D), at(M.sonda(), -34, 26, -30, 0, 90 * D), at(M.silikagel(), 58, 26, 14)].map((o, i) => { o.position.y += [40, 40, 40][i]; return o }), arrows: [[[-58, 96, 30], [-58, 60, 30]], [[58, 58, 14], [58, 34, 14]]], labels: [[[-58, 74, -4], 'baterie'], [[-18, 70, -40], 'teploměr č. 2'], [[66, 78, 14], 'silikagel']], az: -20, el: 48 }) },
    { t: 'Zkontrolujte těsnění a přišroubujte víko.', tools: ['sroubovak'], sc: () => ({ objs: [vKrabici(group(M.krabice()))], hi: [at(M.viko(), 0, 84, 0)], arrows: [[[-60, 128, 37], [-60, 102, 37]], [[60, 128, 37], [60, 102, 37]]], az: -25, el: 34 }) },
  ] },
  { id: 'ul', title: 'Pod úl', goal: 'Krabička ve stínu pod plošinou, panel vedle úlu.', result: () => finale(), detail: [12, 13], steps: [
    { t: 'Krabičku i s vidlicemi přiložte k rámu váhy. Vejde se? Přišroubujte ji konektory dolů.', parts: { sroub: 4, matice: 4 }, tools: ['vrtacka', 'imbus'], warn: 'Do rámu vrtejte až po vyzkoušení. Pod konektory musí zbýt místo na vidlice a ohyb kabelu a nic se nesmí dotýkat plošiny. Když se nevejde, uchyťte ji jinam do stínu.', sc: () => ({ objs: [M.vaha({ lid: false })], hi: [krabNaVaze(0, 60)], arrows: [[[-110, 90, 250], [-110, 90, 175]], [[110, 90, 250], [110, 90, 175]]], labels: [[[0, 14, 236], 'konektory dolů']], az: -28, el: 26, focus: [0, 80, 60, 420] }) },
    { t: 'První teploměr přilepte silikonem na kovové tělo tenzometru.', tools: ['silikon'], warn: 'Ne na zalitou část uprostřed. Silikonem přetřete i místo, kde do tenzometru vstupuje kabel.', sc: () => ({ objs: [M.tenzometr(), tube([[-80, 0, 0], [-100, -4, 8], [-130, -12, 30]], 3.4, '#6d757c')], hi: [group(at(M.sonda(), 28, 19, 8), tube([[19, 19, 8], [4, 24, 14], [-20, 22, 40], [-50, -8, 60]], 2, C.black)), at(cylY(9, 3, '#eceff1', 0, 0, 0, 30, 6), 52, 16, 8)], labels: [[[0, 18, -14], 'sem ne', 'bad'], [[66, 44, -10], 'sem', 'ok']], az: -30, el: 40 }) },
    { t: 'Zapojte konektory váhy a teploměru. Matice dotáhněte rukou.', note: 'Kabel veďte obloukem dolů a teprve pak nahoru, ať po něm voda odkape.', sc: () => { const b = krabNaVaze(); return { objs: [b], hi: [zdola(4, -47), zdola(3, 0)], arrows: [[[-26, -34, 163], [-26, 0, 163]], [[21, -34, 163], [21, 0, 163]]], wires: true, labels: [[[-47, 58, 200], 'váha'], [[0, 58, 200], 'teploměr'], [[47, 58, 200], 'panel']], az: -22, el: 8 } } },
    { t: 'Váhu postavte na dlaždice a srovnejte ji vodováhou.', parts: { dlazdice: 4 }, tools: ['vodovaha'], sc: () => ({ objs: [M.dlazdice(), krabNaVaze(), M.vaha()], hi: [at(M.vodovaha(), 0, 172, 40)], az: -32, el: 28 }) },
    { t: 'Prázdnou váhu vytárujte. Teprve pak na ni postavte úl.', parts: { ul: 1 }, warn: 'Úl stojí celou plochou na plošině a ničeho jiného se nedotýká. Zvedejte ho ve dvou a za teplejšího dne.', sc: () => ({ objs: [M.dlazdice(), krabNaVaze(), M.vaha()], hi: [at(M.ul(), 0, 240, 0)], arrows: [[[270, 420, 0], [270, 270, 0]]], az: -32, el: 22 }) },
    { t: 'Panel natočte na jih se sklonem 60° a zapojte poslední konektor.', note: 'Panel dejte na kolík nebo stojan, ne na víko úlu.', sc: () => ({ ...finale(), hi: [finPanel()], objs: finale().objs.slice(0, -1), labels: [[[470, 420, 0], 'jih, 60°', 'ok']] }) },
    { t: 'Otevřete si váhu na uloskop.cz. První data přijdou do 15 minut.', tools: ['telefon'], note: 'Zkontrolujte napětí baterie a zapište datum instalace. Hotovo!', sc: () => ({ objs: [at(M.T.telefon(), 0, 0, 0)], app: ['Můj úl', '32,4 kg'], az: 0, el: 89.9 }) },
  ] },
]
const finPanel = () => group(cylY(9, 340, '#b98a4d', 430, -70, 60), at(M.panel(), 430, 300, 60, 60 * D, 0, 0), tube([[430, 220, 40], [440, 60, 76], [410, -20, 130], [310, 8, 205], [190, 6, 240], [80, 6, 222], [48, 4, 186], [47, 40, 163]], 4, C.black))
const finale = () => ({ objs: [M.dlazdice(), krabNaVaze(), M.vaha(), at(M.ul(), 0, 148, 0), finPanel()], az: -30, el: 20 })
let n = 0
for (const c of chapters) for (const s of c.steps) s.n = ++n
