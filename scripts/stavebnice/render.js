// Draws every step and part from steps.js and posts the pictures to build.ts.
import * as THREE from 'three'
import { lineMat, setBoardTexture, clickPin, bp, C, W as WIRE } from './models.js'

const svg = await (await fetch('/web/public/navod/meteo-mini-deska.svg')).text()
const boardImg = new Image()
boardImg.src = URL.createObjectURL(new Blob([svg.replace('width="424" height="606"', 'width="2120" height="3030"').replace('</svg>',
  '<g fill="#e9ebee"><rect x="82.5" y="500" width="7.8" height="16"/><rect x="92.2" y="500" width="7.8" height="16"/><rect x="91" y="474" width="8" height="18"/></g><rect x="91" y="478.5" width="8" height="9" fill="#1d1f21"/></svg>')], { type: 'image/svg+xml' }))
await boardImg.decode()
const boardCanvas = Object.assign(document.createElement('canvas'), { width: 2120, height: 3030 })
boardCanvas.getContext('2d').drawImage(boardImg, 0, 0)
const tex = new THREE.CanvasTexture(boardCanvas); tex.colorSpace = THREE.SRGBColorSpace; tex.anisotropy = 8
setBoardTexture(tex)
await Promise.all(['700 40px "Atkinson Hyperlegible"', '700 40px "IBM Plex Mono"'].map(f => document.fonts.load(f, 'Příšerně žluťoučký 12')))

const { chapters, items, NAMES } = await import('./steps.js')
const { cs, en } = await import('./en.js')
const FONT = '"Atkinson Hyperlegible", sans-serif', HI = '#ff8a00', OK = '#17803d', BAD = '#c81e1e'
const gl = new THREE.WebGLRenderer({ alpha: true, antialias: true, preserveDrawingBuffer: true })
const hull = new THREE.ShaderMaterial({ side: THREE.BackSide, uniforms: { t: { value: new THREE.Vector2() } },
  vertexShader: 'uniform vec2 t; void main(){ vec4 p=projectionMatrix*modelViewMatrix*vec4(position,1.); vec2 n=(normalMatrix*normal).xy; float l=length(n); if(l>.001) p.xy+=n/l*t; gl_Position=p; }',
  fragmentShader: 'void main(){ gl_FragColor=vec4(.106,.141,.188,1.); }' })
const flat = c => new THREE.MeshBasicMaterial({ color: c, side: THREE.DoubleSide })
const WHITE = flat('#fff'), BLACK = flat('#000')

function shot(sc, w, h, pad = 1.16) {
  const S = 2, scene = new THREE.Scene(), old = new THREE.Group(), neu = new THREE.Group()
  old.add(...(sc.objs ?? []).flat(Infinity)); if (sc.hi) neu.add(...sc.hi.flat(Infinity))
  scene.add(old, neu, new THREE.HemisphereLight('#ffffff', '#aab4c0', 2.3))
  const az = (sc.az ?? -30) * Math.PI / 180, el = (sc.el ?? 32) * Math.PI / 180
  const dir = new THREE.Vector3(Math.sin(az) * Math.cos(el), Math.sin(el), Math.cos(az) * Math.cos(el))
  const sun = new THREE.DirectionalLight('#fff', 1.7); sun.position.copy(dir).applyAxisAngle(new THREE.Vector3(0, 1, 0), 0.7).add(new THREE.Vector3(0, 0.9, 0)); scene.add(sun)
  const cam = new THREE.OrthographicCamera(-1, 1, 1, -1, 1, 8000)
  cam.position.copy(dir).multiplyScalar(4000); cam.lookAt(0, 0, 0); cam.updateMatrixWorld(); scene.updateMatrixWorld(true)
  const b = new THREE.Box3(), p = new THREE.Vector3()
  scene.traverse(o => { if (!o.isMesh || o.isLineSegments2) return; const a = o.geometry.attributes.position; for (let i = 0; i < a.count; i += a.count > 400 ? 3 : 1) b.expandByPoint(p.fromBufferAttribute(a, i).applyMatrix4(o.matrixWorld).applyMatrix4(cam.matrixWorldInverse)) })
  for (const q of [...(sc.arrows ?? []).flat(), ...(sc.labels ?? []).map(l => l[0]), ...(sc.dims ?? []).flatMap(d => d.slice(0, 2))]) b.expandByPoint(p.set(...q).applyMatrix4(cam.matrixWorldInverse))
  let cx = (b.min.x + b.max.x) / 2, cy = (b.min.y + b.max.y) / 2, hw = Math.max((b.max.x - b.min.x) / 2, (b.max.y - b.min.y) / 2 * w / h) * pad
  if (sc.focus) { p.set(...sc.focus.slice(0, 3)).applyMatrix4(cam.matrixWorldInverse); cx = p.x; cy = p.y; hw = sc.focus[3] / 2 }
  Object.assign(cam, { left: cx - hw, right: cx + hw, top: cy + hw * h / w, bottom: cy - hw * h / w }); cam.updateProjectionMatrix()
  gl.setSize(w * S, h * S, false); lineMat.resolution.set(w * S, h * S); hull.uniforms.t.value.set(5 / (w * S), 5 / (h * S)).multiplyScalar(w > 600 ? 1.1 : 0.8); lineMat.linewidth = w > 600 ? 2.6 : 2
  const meshes = []; scene.traverse(o => { if (o.isMesh && !o.isLineSegments2 && !o.material.map) meshes.push(o) })
  const hulls = meshes.map(m => { const q = new THREE.Mesh(m.geometry, hull); m.add(q); return q })
  gl.setClearColor(0, 0); gl.render(scene, cam)
  const out = Object.assign(document.createElement('canvas'), { width: w, height: h }), ctx = out.getContext('2d')
  const base = Object.assign(document.createElement('canvas'), { width: w * S, height: h * S }); base.getContext('2d').drawImage(gl.domElement, 0, 0)
  ctx.imageSmoothingQuality = 'high'; ctx.drawImage(base, 0, 0, w, h)
  hulls.forEach(q => q.removeFromParent())
  if (sc.hi) {
    // highlight: grow the visible silhouette of the new parts and keep only the ring
    const saved = []
    scene.traverse(o => { if (o.isLineSegments2) { o.visible = false } else if (o.isMesh) { saved.push([o, o.material]); let r = o; while (r.parent && r !== neu && r !== old) r = r.parent; o.material = r === neu ? WHITE : BLACK } })
    gl.setClearColor(0, 1); gl.render(scene, cam)
    const mk = Object.assign(document.createElement('canvas'), { width: w, height: h }), m = mk.getContext('2d'); m.drawImage(gl.domElement, 0, 0, w, h)
    const id = m.getImageData(0, 0, w, h); for (let i = 0; i < id.data.length; i += 4) { id.data[i + 3] = id.data[i]; id.data[i] = 255; id.data[i + 1] = 138; id.data[i + 2] = 0 } m.putImageData(id, 0, 0)
    const ring = Object.assign(document.createElement('canvas'), { width: w, height: h }), r = ring.getContext('2d')
    for (let a = 0; a < 32; a++) r.drawImage(mk, Math.cos(a * Math.PI / 16) * 6, Math.sin(a * Math.PI / 16) * 6)
    r.globalCompositeOperation = 'destination-out'; r.drawImage(mk, 0, 0); ctx.drawImage(ring, 0, 0)
    saved.forEach(([o, mat]) => { o.material = mat })
  }
  const P = q => { const v = new THREE.Vector3(...q).project(cam); return [(v.x + 1) / 2 * w, (1 - v.y) / 2 * h] }
  scene.traverse(o => { if (o.geometry) o.geometry.dispose() })
  return { out, ctx, P }
}

function pill(ctx, x, y, text, { bg = '#fff', fg = C.ink, size = 34, border = C.ink, align = 'center' } = {}) {
  ctx.font = `700 ${size}px ${FONT}`; const tw = ctx.measureText(text).width, w = Math.max(tw + size * 0.8, size * 1.5), h = size * 1.45
  const x0 = align === 'left' ? x : x - w / 2
  ctx.beginPath(); ctx.roundRect(x0, y - h / 2, w, h, h / 2); ctx.fillStyle = bg; ctx.fill(); ctx.lineWidth = 3; ctx.strokeStyle = border; ctx.stroke()
  ctx.fillStyle = fg; ctx.textAlign = 'center'; ctx.textBaseline = 'middle'; ctx.fillText(text, x0 + w / 2, y + 2); return w
}
function arrow(ctx, [x1, y1], [x2, y2]) {
  const a = Math.atan2(y2 - y1, x2 - x1), L = Math.hypot(x2 - x1, y2 - y1), hd = Math.min(44, L * 0.6), t = 10
  ctx.save(); ctx.translate(x1, y1); ctx.rotate(a); ctx.beginPath()
  for (const [x, y] of [[0, -t], [L - hd, -t], [L - hd, -t * 2.6], [L, 0], [L - hd, t * 2.6], [L - hd, t], [0, t]]) ctx.lineTo(x, y)
  ctx.closePath(); ctx.lineJoin = 'round'; ctx.lineWidth = 12; ctx.strokeStyle = '#fff'; ctx.stroke(); ctx.fillStyle = '#d8241b'; ctx.fill(); ctx.restore()
}
const wireDot = (ctx, x, y, c, r = 17) => { ctx.beginPath(); ctx.arc(x, y, r, 0, 7); ctx.fillStyle = WIRE[c]; ctx.fill(); ctx.lineWidth = 4; ctx.strokeStyle = C.ink; ctx.stroke() }
// box with rows of [text, wire colour, text]
function card(ctx, rows, W, H) {
  const s = 38, rh = 58; ctx.font = `700 ${s}px ${FONT}`
  const wide = Math.max(...rows.map(r => ctx.measureText(r.text).width)) + (rows[0].no ? 158 : 108) + (rows[0].two ? 44 : 0), h = rows.length * rh + 28, x = W - wide - 18, y = H - h - 18
  ctx.beginPath(); ctx.roundRect(x, y, wide, h, 18); ctx.fillStyle = '#fff'; ctx.fill(); ctx.lineWidth = 4; ctx.strokeStyle = C.ink; ctx.stroke()
  rows.forEach((r, i) => {
    const cy = y + 14 + rh * (i + 0.5); let cx = x + 38
    if (r.no) { ctx.beginPath(); ctx.arc(cx, cy, 22, 0, 7); ctx.fillStyle = C.ink; ctx.fill(); ctx.fillStyle = '#fff'; ctx.textAlign = 'center'; ctx.textBaseline = 'middle'; ctx.font = `700 32px ${FONT}`; ctx.fillText(r.no, cx, cy + 2); cx += 54 }
    wireDot(ctx, cx, cy, r.c); if (r.two) { cx += 44; wireDot(ctx, cx, cy, r.two) }
    ctx.font = `700 ${s}px ${FONT}`; ctx.fillStyle = C.ink; ctx.textAlign = 'left'; ctx.textBaseline = 'middle'; ctx.fillText(r.text, cx + 34, cy + 2)
  })
}
function overlay({ out, ctx, P }, sc) {
  const W = out.width, H = out.height
  for (const [a, b] of sc.arrows ?? []) arrow(ctx, P(a), P(b))
  for (const [a, b, t] of sc.dims ?? []) {
    const p = P(a), q = P(b); ctx.lineWidth = 4; ctx.strokeStyle = C.ink; ctx.beginPath(); ctx.moveTo(...p); ctx.lineTo(...q)
    for (const e of [p, q]) { ctx.moveTo(e[0], e[1] - 14); ctx.lineTo(e[0], e[1] + 14) } ctx.stroke(); pill(ctx, (p[0] + q[0]) / 2, (p[1] + q[1]) / 2 + 40, t, { size: 32 })
  }
  for (const [c, r] of sc.rings ?? []) { const p = P(c); ctx.beginPath(); ctx.arc(...p, r * 6, 0, 7); ctx.lineWidth = 8; ctx.strokeStyle = HI; ctx.stroke() }
  for (const [p, t, k] of sc.labels ?? []) pill(ctx, ...P(p), t, { bg: k === 'ok' ? OK : k === 'bad' ? BAD : '#fff', fg: k ? '#fff' : C.ink })
  if (sc.card) card(ctx, sc.card.map(([no, c, text]) => ({ no, c, text })), W, H)
  if (sc.pcard) card(ctx, sc.pcard.map(([text, c]) => ({ c, text })), W, H)
  if (sc.table) card(ctx, sc.table.map(([c, two, text]) => ({ c, two, text })), W, H)
  if (sc.scissors) {
    const [x, y] = P(sc.scissors); ctx.lineWidth = 7; ctx.strokeStyle = '#d8241b'; ctx.setLineDash([16, 12]); ctx.beginPath(); ctx.moveTo(x, y - 130); ctx.lineTo(x, y + 130); ctx.stroke(); ctx.setLineDash([])
    ctx.save(); ctx.translate(x, y - 165); ctx.lineWidth = 9; ctx.strokeStyle = C.ink; ctx.lineCap = 'round'
    for (const s of [-1, 1]) { ctx.beginPath(); ctx.moveTo(s * 13, 48); ctx.lineTo(-s * 15, -14); ctx.stroke(); ctx.beginPath(); ctx.arc(-s * 20, -30, 15, 0, 7); ctx.fillStyle = '#d8241b'; ctx.fill(); ctx.stroke(); ctx.beginPath(); ctx.arc(-s * 20, -30, 5, 0, 7); ctx.fillStyle = '#fff'; ctx.fill() } ctx.restore()
  }
  if (sc.sun) { ctx.save(); ctx.translate(W - 130, 120); ctx.fillStyle = '#ffc928'; ctx.strokeStyle = C.ink; ctx.lineWidth = 5; for (let i = 0; i < 12; i++) { ctx.rotate(Math.PI / 6); ctx.beginPath(); ctx.moveTo(-11, -66); ctx.lineTo(0, -98); ctx.lineTo(11, -66); ctx.fill(); ctx.stroke() } ctx.beginPath(); ctx.arc(0, 0, 54, 0, 7); ctx.fill(); ctx.stroke(); ctx.restore() }
  if (sc.wires) for (const x of [-47, 0]) { const p = P([x, -10, 163]); ctx.lineCap = 'round'; for (const [lw, c] of [[24, C.ink], [15, '#6d757c']]) { ctx.lineWidth = lw; ctx.strokeStyle = c; ctx.beginPath(); ctx.moveTo(p[0], p[1] + 14); ctx.bezierCurveTo(p[0], p[1] + 130, p[0] - 62, p[1] + 130, p[0] - 76, p[1] + 40); ctx.stroke() } }
  if (sc.clickmap) {
    for (const [n, t, c] of [[7, '7 · 3.3V', 'r'], [8, '8 · GND', 'k'], [12, '12 · SCL', 'y'], [11, '11 · SDA', 'b'], [10, '10 · 5V', null]]) {
      const [x, , z] = clickPin(n), p = P([x, 1, z]), s = n <= 8 ? -1 : 1, dy = ({ 7: -46, 8: 46, 12: -74, 11: 6, 10: 86 })[n], tx = p[0] + s * 170, ty = p[1] + dy
      for (const [lw, col] of [[16, C.ink], [9, c ? WIRE[c] : BAD]]) { ctx.lineWidth = lw; ctx.strokeStyle = col; ctx.beginPath(); ctx.moveTo(...p); ctx.lineTo(tx, ty); ctx.stroke() }
      c ? wireDot(ctx, ...p, c, 14) : pill(ctx, ...p, '×', { bg: BAD, fg: '#fff', size: 24 })
      pill(ctx, tx + s * 80, ty, t, c ? {} : { bg: BAD, fg: '#fff' })
    }
    pill(ctx, W / 2, 34, sc.clickmap, { size: 28 })
  }
  if (sc.jp1) {
    ctx.clearRect(0, 0, W, H); const k = H * 0.94 / 606, ox = 60, oy = H * 0.03; ctx.drawImage(boardImg, ox, oy, 424 * k, 606 * k)
    const q = [ox + 62 * k, oy + 462 * k, 100 * k, 100 * k]; ctx.lineWidth = 9; ctx.strokeStyle = HI; ctx.strokeRect(...q)
    const Z = [690, 190, 480, 480], f = 5; ctx.setLineDash([14, 12]); ctx.lineWidth = 4; ctx.strokeStyle = C.ink; ctx.beginPath(); ctx.moveTo(q[0] + q[2], q[1]); ctx.lineTo(Z[0], Z[1]); ctx.moveTo(q[0] + q[2], q[1] + q[3]); ctx.lineTo(Z[0], Z[1] + Z[3]); ctx.stroke(); ctx.setLineDash([])
    ctx.drawImage(boardImg, 86 * f, 482 * f, 56 * f, 56 * f, ...Z); ctx.lineWidth = 7; ctx.strokeRect(...Z)
    const z = (x, y) => [Z[0] + (x + 21.96 - 86) * 480 / 56, Z[1] + (y + 6 - 482) * 480 / 56], [a, b] = z(91.2, 508)
    ctx.beginPath(); ctx.ellipse(a, b, 62, 44, 0, 0, 7); ctx.fillStyle = '#aeb6be'; ctx.fill(); ctx.lineWidth = 6; ctx.strokeStyle = C.ink; ctx.stroke(); ctx.beginPath(); ctx.ellipse(a - 16, b - 18, 26, 8, -0.2, 0, 7); ctx.fillStyle = '#fff'; ctx.fill()
    ctx.beginPath(); ctx.arc(a, b, 112, 0, 7); ctx.lineWidth = 9; ctx.strokeStyle = HI; ctx.stroke()
    pill(ctx, a, b + 150, 'JP1', { bg: OK, fg: '#fff', size: 40 }); const r = z(95, 483); pill(ctx, r[0] + 110, r[1], 'R15', { size: 30 })
  }
  if (sc.app) {
    const [a, b] = [P([-31, 4, -63]), P([31, 4, 63])], x = a[0], w = b[0] - a[0], y = a[1], h = b[1] - a[1]; ctx.fillStyle = '#fffaf0'; ctx.fillRect(x, y, w, h)
    ctx.fillStyle = C.ink; ctx.textAlign = 'center'; ctx.font = `700 ${w * 0.1}px ${FONT}`; ctx.fillText(sc.app[0], x + w / 2, y + h * 0.13); ctx.font = `700 ${w * 0.21}px ${FONT}`; ctx.fillText(sc.app[1], x + w / 2, y + h * 0.29)
    ctx.beginPath(); [0.7, 0.68, 0.69, 0.62, 0.6, 0.55, 0.56, 0.48].forEach((v, i) => ctx.lineTo(x + w * (0.1 + i * 0.115), y + h * v)); ctx.lineWidth = 9; ctx.lineJoin = 'round'; ctx.strokeStyle = HI; ctx.stroke()
    ctx.beginPath(); ctx.arc(x + w / 2, y + h * 0.86, w * 0.09, 0, 7); ctx.fillStyle = OK; ctx.fill(); ctx.beginPath(); ctx.moveTo(x + w * 0.455, y + h * 0.862); ctx.lineTo(x + w * 0.49, y + h * 0.88); ctx.lineTo(x + w * 0.55, y + h * 0.84); ctx.strokeStyle = '#fff'; ctx.lineWidth = 7; ctx.stroke()
  }
  return out
}
const post = async (name, body) => { const r = await fetch(`/save/${name}${location.search}`, { method: 'POST', body }); if (!r.ok) throw new Error(await r.text()) }
const save = (name, c) => post(name, c.toDataURL('image/webp', 0.86).split(',')[1])
// the words drawn over a picture, translated
const deep = (v, t) => typeof v === 'string' ? t(v) : Array.isArray(v) ? v.map(x => deep(x, t)) : v
const words = (sc, t) => Object.fromEntries(['labels', 'dims', 'card', 'pcard', 'table', 'clickmap', 'app'].filter(k => sc[k]).map(k => [k, deep(sc[k], t)]))
const hasWords = sc => JSON.stringify(words(sc, en)) !== JSON.stringify(words(sc, cs))
// Czech picture, and an English one when it contains words
async function draw(name, sc) {
  const s = shot(sc, 1200, 900), copy = Object.assign(document.createElement('canvas'), { width: 1200, height: 900 }), ctx = copy.getContext('2d')
  ctx.drawImage(s.out, 0, 0)
  await save(`cs/${name}`, overlay(s, sc))
  if (hasWords(sc)) await save(`en/${name}`, overlay({ out: copy, ctx, P: s.P }, { ...sc, ...words(sc, en) }))
}
const krok = s => `krok-${String(s.n).padStart(2, '0')}`
const only = new URLSearchParams(location.search).get('only')?.split(',')
const want = n => !only || only.includes(n)
// texts for the page; what the picture says in its cards goes to the alt text
const alt = (s, sc, t) => [`${t('Krok')} ${s.n}: ${t(s.t)}`, sc.card && `${t('Piny')}: ${sc.card.map(([n, , w]) => `${n} ${w}`).join(', ')}.`, sc.table && `${t('Odpory')}: ${sc.table.map(([a, b, w]) => `${t(NAMES[a])}–${t(NAMES[b])} ${w}`).join(', ')}.`,
  sc.pcard && `${sc.pcard.map(([w, c]) => `${t(NAMES[c])}: ${w}`).join(', ')}.`, sc.clickmap && t('Pin 7 3.3V červený, 8 GND černý, 11 SDA modrý, 12 SCL žlutý, 10 5V nezapojovat.'), sc.dims && `${t('Rozměry zleva')}: ${sc.dims.map(d => d[2]).join(', ')}.`].filter(Boolean).join(' ')
const data = t => ({
  items: Object.fromEntries(Object.entries(items).map(([k, [name]]) => [k, t(name)])),
  own: chapters.flatMap(c => [[`cil-${c.id}`, c.result()], ...c.steps.map(s => [krok(s), s.sc()])]).filter(([, sc]) => hasWords(sc)).map(([name]) => name),
  chapters: chapters.map(({ result, steps, ...c }) => ({ ...c, title: t(c.title), goal: t(c.goal), steps: steps.map(({ sc, ...s }) => ({ ...s, t: t(s.t), note: s.note && t(s.note), warn: s.warn && t(s.warn), alt: alt(s, { ...sc(), ...words(sc(), t) }, t) })) })),
})
try {
  await post('data', JSON.stringify([data(cs), data(en)]))
  for (const [id, [, model]] of Object.entries(items)) if (want(id)) await save(`cs/dil-${id}`, shot({ objs: [model()], az: ['pocitac', 'sroub'].includes(id) ? -20 : -35, el: 34 }, 320, 240, 1.1).out)
  for (const c of chapters) {
    if (want(c.id)) { const sc = c.result(); await draw(`cil-${c.id}`, sc) }
    for (const s of c.steps) if (want(String(s.n))) { const sc = s.sc(); await draw(krok(s), sc) }
  }
  await post('done', '')
} catch (e) { await fetch('/save/error' + location.search, { method: 'POST', body: e.stack }) }
