// Simplified 3D models of the real parts, in millimetres. x right, y up, z towards the viewer.
import * as THREE from 'three'
import { LineSegments2 } from 'three/addons/lines/LineSegments2.js'
import { LineSegmentsGeometry } from 'three/addons/lines/LineSegmentsGeometry.js'
import { LineMaterial } from 'three/addons/lines/LineMaterial.js'

export const C = { ink: '#1b2430', steel: '#dfe4e8', steel2: '#b4bcc4', black: '#3b4148', dark: '#23272c', white: '#fbfbf8', red: '#dc3022', green: '#2f9a4c',
  blue: '#2d6bd6', yellow: '#f0bd18', board: '#c0262f', cream: '#efe5c8', gold: '#e3ae22', box: '#d9dde0', wood: '#e2b377', orange: '#ef7d1a', solder: '#c6ccd2' }
export const W = { w: C.white, k: C.dark, g: C.green, r: C.red, b: C.blue, y: C.yellow }
export const lineMat = new LineMaterial({ color: C.ink, linewidth: 2.6 })
const v = p => new THREE.Vector3(...p)

export function mesh(geo, color, { edges = true, map } = {}) {
  const m = new THREE.Mesh(geo, map ? new THREE.MeshBasicMaterial({ map }) : new THREE.MeshLambertMaterial({ color, side: THREE.DoubleSide }))
  if (edges) {
    const e = new THREE.EdgesGeometry(geo, 35)
    if (e.attributes.position.count) m.add(new LineSegments2(new LineSegmentsGeometry().fromEdgesGeometry(e), lineMat))
  }
  return m
}
export const group = (...c) => { const g = new THREE.Group(); g.add(...c.flat(Infinity).filter(Boolean)); return g }
export const at = (o, x = 0, y = 0, z = 0, rx = 0, ry = 0, rz = 0) => { o.position.set(x, y, z); o.rotation.set(rx, ry, rz); return o }
export const D = Math.PI / 180
export const box = (w, h, d, color, x = 0, y = 0, z = 0) => at(mesh(new THREE.BoxGeometry(w, h, d), color), x, y, z)
// cylinder along the x axis, starting at x
export const cylX = (r, l, color, x = 0, seg = 40, r2 = r) => { const g = new THREE.CylinderGeometry(r2, r, l, seg); g.rotateZ(-Math.PI / 2); return at(mesh(g, color), x + l / 2) }
export const cylY = (r, h, color, x = 0, y = 0, z = 0, seg = 40, r2 = r) => at(mesh(new THREE.CylinderGeometry(r2, r, h, seg), color), x, y + h / 2, z)
export const cylZ = (r, l, color, x = 0, y = 0, z = 0, seg = 40) => { const g = new THREE.CylinderGeometry(r, r, l, seg); g.rotateX(Math.PI / 2); return at(mesh(g, color), x, y, z) }
export function tube(pts, r, color) {
  const c = new THREE.CatmullRomCurve3(pts.map(v), false, 'centripetal')
  return mesh(new THREE.TubeGeometry(c, Math.max(16, pts.length * 14), r, 14), color)
}
// plate with holes in the xy plane, thickness t towards +z
export function plate(w, h, t, holes, color) {
  const s = new THREE.Shape([[-w / 2, -h / 2], [w / 2, -h / 2], [w / 2, h / 2], [-w / 2, h / 2]].map(p => new THREE.Vector2(...p)))
  for (const [x, y, r] of holes) { const p = new THREE.Path(); p.absarc(x, y, r, 0, Math.PI * 2, true); s.holes.push(p) }
  return mesh(new THREE.ExtrudeGeometry(s, { depth: t, bevelEnabled: false, curveSegments: 24 }), color)
}
// cable sheath that ends in stripped, fanned wires; dir: +1 wires point to +x
export function fan(x, y, z, colors, { dir = 1, len = 16, gap = 5, r = 1.1, bare = 4 } = {}) {
  return group(colors.map((c, i) => {
    const o = (i - (colors.length - 1) / 2) * gap
    return [tube([[x, y, z], [x + dir * len * 0.35, y, z + o * 0.45], [x + dir * len * 0.75, y, z + o], [x + dir * len, y, z + o]], r, W[c]),
      bare && tube([[x + dir * len, y, z + o], [x + dir * (len + bare), y, z + o]], r * 0.6, C.gold)]
  }))
}

// ---- scale ----
export const PLATE_Y = 142
export function vaha({ mast = false, lid = true, lift = 0 } = {}) {
  const g = group(
    [[-205, -120], [205, -120], [-205, 120], [205, 120]].map(([x, z]) => [cylY(16, 16, C.black, x, 0, z), cylY(6, 22, C.steel2, x, 14, z)]),
    box(450, 34, 30, C.steel, 0, 52, -120), box(450, 34, 30, C.steel, 0, 52, 120), box(30, 34, 210, C.steel, -210, 52, 0), box(30, 34, 210, C.steel, 210, 52, 0),
    box(34, 26, 210, C.steel, -58, 52, 0), box(160, 32, 40, C.steel2, 0, 82, 0), box(46, 32.6, 40.6, '#8d969f', 0, 82, 0),
    box(34, 14, 220, C.steel, 58, 106, 0), box(400, 24, 26, C.steel, 0, 122, -110), box(400, 24, 26, C.steel, 0, 122, 110),
  )
  if (lid) g.add(box(500, 12, 400, '#eef1f3', 0, PLATE_Y + lift, 0))
  if (mast) g.add(sloupek())
  return g
}
export const sloupek = () => group(box(70, 40, 24, C.steel, 0, 60, -222), cylY(17, 560, C.steel2, 0, 80, -222), at(group(box(210, 120, 46, C.black), box(150, 46, 3, '#9fcf9a', 0, 16, 24), [-60, -30, 0, 30, 60].map(x => box(18, 14, 4, C.steel2, x, -36, 24))), 0, 680, -205, -22 * D))
export const tenzometr = () => group(box(160, 32, 40, C.steel2), box(46, 32.6, 40.6, '#8d969f'), [-66, -48, 48, 66].map(x => cylY(4.5, 0.6, C.dark, x, 16, 0)))

// ---- SP13 connectors, axis x. Plug: cable end at -x, mates towards +x. Socket: mates towards -x, solder cups at +x ----
const pinPos = n => ({ 2: [[4, 0], [-4, 0]], 3: [[4, -2.4], [0, 4], [-4, -2.4]], 4: [[4, 4], [-4, 4], [-4, -4], [4, -4]] })[n].map(([z, y]) => [y * 0.9, z * 0.9])
export const pins = pinPos
export const insert = (n, dir) => group(cylX(7, 7, C.dark, -3.5), pinPos(n).map(([y, z]) => [at(cylX(1.5, 8, C.gold, 0), dir > 0 ? 3 : -11, y, z), at(cylX(1, 6, C.gold, 0), dir > 0 ? -9.5 : 3.5, y, z)]))
export const matka = () => group(cylX(9, 9, C.black, 0, 6), cylX(6.5, 3, C.black, -3))
export const tesneni = () => group(cylX(5.6, 6, C.orange))
export const telo = () => group(cylX(8.2, 20, C.black), cylX(10.5, 14, '#555d66', 16, 14))
export const vidlice = (n, x = 0) => at(group(matka(), at(telo(), 9), at(insert(n, -1), 36.2)), x)
export const zasuvka = (n, { nut = true } = {}) => group(cylX(6.7, 9, C.black, -11.5), cylX(10.5, 3, C.black, -2.5), cylX(6.4, 8, '#555d66', 0.5), nut && at(cylX(9.5, 3.4, C.steel2, 0, 6), 5.2), at(insert(n, 1), 7))
export const matice13 = () => cylX(9.5, 3.4, C.steel2, 0, 6)
export const buzirka = (l = 9, r = 1.9, color = C.black) => cylX(r, l, color)

// ---- electronics ----
let tex
export const setBoardTexture = t => { tex = t }
// drawing pixels of the board image -> mm, origin in the board centre
export const bp = (px, py, y = 1.6) => [(px - 220) / 12, y, (py - 303) / 12]
const jst = (x0, x1, y0, y1, h) => { const [a, , c] = bp(x0, y0), [b, , d] = bp(x1, y1); return box(b - a, h, d - c, C.cream, (a + b) / 2, 0.8 + h / 2, (c + d) / 2) }
export function deska() {
  const g = group()
  const top = new THREE.Shape([[22, 18], [35, 5], [405, 5], [418, 18], [418, 588], [406, 600], [357, 600], [357, 532], [83, 532], [83, 600], [35, 600], [22, 588]].map(([x, y]) => new THREE.Vector2(bp(x, y)[0], -bp(x, y)[2])))
  const geo = new THREE.ExtrudeGeometry(top, { depth: 1.6, bevelEnabled: false }); geo.rotateX(-Math.PI / 2)
  g.add(at(mesh(geo, C.board), 0, -0.8))
  const p = new THREE.PlaneGeometry(424 / 12, 606 / 12); p.rotateX(-Math.PI / 2)
  const face = mesh(p, 0, { map: tex, edges: false }); face.material.transparent = true; face.material.alphaTest = 0.5
  g.add(at(face, (212 - 220) / 12, 0.86, 0))
  g.add(jst(100, 172, 0, 91, 6), jst(207, 279, 0, 91, 6), jst(357, 407, 214, 285, 3), jst(357, 407, 301, 397, 3), jst(33, 83, 400, 459, 3), jst(33, 83, 471, 531, 3))
  const [ux, , uz] = bp(60, 158); g.add(box(7.4, 3.2, 8.9, C.steel, ux, 2.4, uz))
  const [mx, , mz] = bp(220, 466); g.add(box(13.2, 2.4, 11, C.steel, mx, 2, mz))
  return g
}
export function click() {
  const pinsL = [], y = 0
  for (let i = 0; i < 8; i++) for (const x of [-11.4, 11.4]) pinsL.push(box(1.7, 9, 1.7, C.gold, x, -4.5, -1.5 + i * 2.54), box(2.5, 2.4, 2.5, C.dark, x, -2, -1.5 + i * 2.54))
  const term = x => group(box(10.4, 8.6, 7.6, '#3c9b56', x, 5.1, -17), [-2.6, 2.6].map(o => [cylY(1.7, 0.4, C.steel, x + o, 9.4, -17), box(3, 3.4, 0.4, C.dark, x + o, 4, -20.9)]))
  return group(box(25.4, 1.6, 42.9, '#f6f3e8', 0, y, 0), pinsL, term(-5.4), term(5.4), box(6.4, 1.4, 4.4, C.dark, 0, 1.4, 1), box(4, 1.6, 2, C.cream, 0, 1.5, 14),
    Array.from({ length: 8 }, (_, i) => [-11.4, 11.4].map(x => cylY(0.9, 0.3, C.gold, x, 0.8, -1.5 + i * 2.54))))
}
export const clickPin = n => n <= 8 ? [-11.4, -9, -1.5 + (n - 1) * 2.54] : [11.4, -9, -1.5 + (16 - n) * 2.54]
export const baterie = () => group([0, 19].map(z => cylX(9.3, 69, C.blue, -34.5)).map((c, i) => at(c, 0, 9.3, -9.5 + i * 19)), box(8, 10, 22, C.yellow, -36, 9.3, 0))
export const jstph = (rot = 0) => at(group(box(6, 4.6, 7.4, C.white), [-1, 1].map(x => box(0.9, 1, 1, C.gold, x, 0, 3.9))), 0, 0, 0, 0, rot)
export const jstsh = n => group(box(3.6, 2.4, n + 2.2, C.white))
export const sonda = () => group(cylX(3, 48, C.steel), cylX(3.6, 9, C.black, -9))
export const panel = () => group(box(260, 14, 180, C.steel2), box(246, 1.5, 166, '#23437a', 0, 7.4, 0), [-82, -41, 0, 41, 82].map(x => box(1.4, 0.6, 166, '#9db7df', x, 8.3, 0)), [-42, 0, 42].map(z => box(246, 0.6, 1.4, '#9db7df', 0, 8.3, z)))

// ---- enclosure, back wall lying on the table, socket wall in front (+z). Socket holes x: -47 / 0 / 47 ----
export const HOLES = [-47, 0, 47]
export const BACK = [[-62, -30], [62, -30], [-62, 30], [62, 30]]
export function krabice({ holes = true, back = true, lid = false, screws = false } = {}) {
  const h = 46
  const g = group(
    at(plate(158, 90, 3, back ? BACK.map(([x, y]) => [x, y, 2.9]) : [], C.box), 0, 0, 0, -Math.PI / 2),
    at(plate(158, h, 3, holes ? HOLES.map(x => [x, 27 - h / 2, 6.6]) : [], C.box), 0, h / 2, 42),
    at(plate(158, h, 3, [], C.box), 0, h / 2, -45), box(3, h, 84, C.box, -77.5, h / 2, 0), box(3, h, 84, C.box, 77.5, h / 2, 0),
    [[-70, -37], [70, -37], [-70, 37], [70, 37]].map(([x, z]) => cylY(4.5, h, C.box, x, 0, z, 20)),
  )
  if (lid) g.add(at(viko({ screws }), 0, h, 0))
  return g
}
export const viko = ({ screws = false } = {}) => group(box(160, 14, 92, '#e8ebed', 0, 7, 0), [[-70, -37], [70, -37], [-70, 37], [70, 37]].map(([x, z]) => [cylY(4.5, 0.6, C.steel2, x, 14, z, 24), screws && box(6, 0.4, 1.2, C.dark, x, 14.8, z)]))
export const desticka = () => group(box(100, 3, 62, '#f28c28'), [[-14, -22], [14, -22], [-14, 22], [14, 22]].map(([x, z]) => cylY(2, 4, '#f28c28', x - 26, 1, z)), [[-9, -17], [9, -17], [-9, 17], [9, 17]].map(([x, z]) => cylY(2, 9, '#f28c28', x + 24, 1, z)))
export const silikagel = () => group(box(34, 7, 24, C.white), box(22, 0.4, 11, C.blue, 0, 3.6, 0), box(3, 5, 24, '#dcdcd4', -18, 0, 0), box(3, 5, 24, '#dcdcd4', 18, 0, 0))
export const sroub = () => group(cylY(4.8, 2.8, C.steel2, 0, 0, 0, 30, 3.2), cylY(2.5, 10, C.steel, 0, -10, 0, 20))
export const matice5 = () => cylY(4.6, 4, C.steel2, 0, 0, 0, 6)

// ---- outside ----
export const ul = () => group(box(420, 20, 420, C.wood, 0, 10, 0), box(400, 210, 400, C.wood, 0, 125, 0), box(400, 170, 400, '#ecc48f', 0, 315, 0), box(430, 34, 430, C.steel2, 0, 417, 0), box(180, 14, 4, C.dark, 0, 34, 201), box(110, 16, 6, '#c9954f', 0, 170, 202), box(110, 16, 6, '#c9954f', 0, 330, 202))
export const dlazdice = () => group([[-152, -152], [152, -152], [-152, 152], [152, 152]].map(([x, z]) => box(300, 40, 300, '#c9ccca', x, -20, z)))
export const kotouc = () => { const g = group(cylY(105, 26, C.black, 0, 0, 0, 60), cylY(62, 28, '#555d66', 0, 0, 0, 60), cylY(14, 29, C.steel, 0, 0, 0, 30)); return g }
export const vodovaha = () => group(box(230, 44, 20, C.yellow), box(46, 16, 21, '#c9ec6a', 0, 6, 0), [-9, 9].map(x => box(1.4, 16.4, 21.6, C.dark, x, 6, 0)))

// ---- tools ----
export const T = {
  pajka: () => at(group(cylX(1.2, 26, C.steel2, 60, 20, 0.3), cylX(4, 34, C.steel, 28), cylX(9, 14, C.dark, 14), cylX(7, 70, C.blue, -56), tube([[-56, 0, 0], [-80, 0, 0], [-95, 0, 12], [-88, 0, 34]], 2.5, C.dark)), 0, 0, 0, 0, 25 * D),
  cin: () => group(cylY(24, 4, C.dark), cylY(16, 24, C.solder, 0, 4), cylY(24, 4, C.dark, 0, 28), tube([[16, 16, 0], [34, 22, 10], [44, 34, 4]], 1, C.solder)),
  multimetr: () => at(group(box(74, 14, 130, C.yellow), box(56, 2, 32, '#b9cfae', 0, 8, -38), at(cylY(17, 6, C.dark), 0, 7, 12), box(3, 2, 14, C.white, 0, 14, 8), tube([[-14, 8, 56], [-20, 14, 80], [-60, 6, 78], [-66, 3, 20]], 2, C.dark), tube([[14, 8, 56], [20, 14, 84], [64, 6, 80], [68, 3, 20]], 2, C.red), at(cylX(3.2, 34, C.dark), -66, 3, 20, 0, 90 * D), at(cylX(3.2, 34, C.red), 68, 3, 20, 0, 90 * D))),
  kleste: () => group(tube([[0, 0, 0], [20, 0, 12], [60, 0, 26], [110, 0, 22]], 6, C.red), tube([[0, 0, 0], [20, 0, -12], [60, 0, -26], [110, 0, -22]], 6, C.red), box(40, 6, 14, C.steel2, -18, 0, 5), box(40, 6, 14, C.steel2, -18, 0, -9), cylY(5, 8, C.steel, 0, -1), [-30, -22, -14].map(x => cylY(1.6, 7, C.dark, x, -3.4, -2))),
  stipacky: () => group(tube([[0, 0, 0], [20, 0, 10], [55, 0, 20], [90, 0, 16]], 5.5, C.blue), tube([[0, 0, 0], [20, 0, -10], [55, 0, -20], [90, 0, -16]], 5.5, C.blue), at(box(26, 6, 9, C.steel2), -14, 0, 4.6, 0, 8 * D), at(box(26, 6, 9, C.steel2), -14, 0, -4.6, 0, -8 * D), cylY(5, 8, C.steel, 0, -1)),
  sroubovak: () => at(group(cylX(2.2, 60, C.steel2, 0), cylX(8, 48, C.red, -48, 8), box(8, 1, 6, C.steel2, 62, 0, 0)), 0, 0, 0, 0, 25 * D),
  imbus: () => tube([[0, 0, 0], [58, 0, 0], [66, 0, 4], [66, 0, 26]], 2.6, C.dark),
  vrtacka: () => group(cylX(17, 90, C.blue, -60), cylX(9, 18, C.dark, 30, 20), cylX(9, 8, C.gold, 48), cylX(6, 8, C.gold, 56), cylX(3, 10, C.gold, 64, 40, 0.6), at(box(24, 80, 26, C.blue), -36, -48, 0, 0, 0, -10 * D), box(46, 20, 34, C.dark, -44, -92, 0)),
  telefon: () => at(group(box(70, 7, 140, C.dark), box(62, 0.8, 126, '#bfe0f2', 0, 3.8, 0), box(34, 1, 34, C.white, 0, 4.3, -10), cylY(9, 1, C.dark, 0, 4.4, -10)), 0, 0, 0),
  pocitac: () => group(box(150, 7, 100, C.steel2), box(126, 0.8, 44, C.dark, 0, 3.8, -18), at(group(box(150, 96, 5, C.steel2), box(138, 82, 1, '#fffaf0', 0, 2, 3), box(60, 12, 1, C.yellow, 0, -10, 3.6), box(90, 8, 1, C.ink, 0, 18, 3.6)), 0, 50, -56, -14 * D)),
  usb: () => group(tube([[-40, 0, 0], [-10, 0, 16], [12, 0, -14], [40, 0, 0]], 2.4, C.dark), box(16, 7, 11, C.dark, -46, 0, 0), box(9, 3, 8, C.steel, -58, 0, 0), box(16, 7, 11, C.dark, 46, 0, 0), box(9, 3, 8, C.steel, 58, 0, 0)),
  buzirky: () => group([C.black, C.red, C.yellow, C.blue].map((c, i) => at(cylX(3.4 - i * 0.4, 46, c, -23), i * 4, 0, -15 + i * 10))),
  lak: () => group(cylY(20, 46, '#8fc7e8'), cylY(12, 14, C.dark, 0, 46), cylY(20.5, 22, C.white, 0, 12), at(group(cylX(3.4, 60, C.wood), cylX(4.2, 14, C.steel2, 60), cylX(4.4, 16, C.dark, 74, 16, 1.5)), 34, 6, 34, 0, 60 * D)),
  silikon: () => at(group(cylX(17, 120, C.white, -70), cylX(8, 8, C.white, 50), cylX(5, 44, C.red, 58, 24, 1.6), cylX(17.2, 44, C.blue, -40)), 0, 0, 0, 0, 25 * D),
  paska: () => { return mesh(new THREE.LatheGeometry([[16, 0], [26, 0], [26, 14], [16, 14], [16, 0]].map(p => new THREE.Vector2(...p)), 50), C.yellow) },
  vodovaha,
}
