// Picture manual: draws the steps in headless Chromium. Usage: bun scripts/stavebnice/build.ts [step numbers or part ids]
import { mkdir } from 'node:fs/promises'
const root = new URL('../../', import.meta.url).pathname, out = `${root}web/public/navod/stavebnice/`
await mkdir(`${out}img`, { recursive: true })
interface Step { n: number, t: string, alt: string, note?: string, warn?: string, parts?: Record<string, number>, tools?: string[] }
interface Data { items: Record<string, string>, chapters: { id: string, title: string, goal: string, detail: number[], steps: Step[] }[] }

// Czech one-letter prepositions stay with the next word
const cz = (s: string) => s.replace(/(^|[\s(])([aikosuvzAIKOSUVZ]) /g, '$1$2&nbsp;')
const img = (name: string, alt: string, w: number, h: number, eager = false) => `<img src="img/${name}.webp" alt="${alt.replaceAll('"', '&quot;')}" width="${w}" height="${h}"${eager ? '' : ' loading="lazy"'}>`

async function writePage({ items, chapters }: Data) {
  const made = ['kus', 'pulka'] // cut from other parts during the build
  const list = (ids: [string, number][], cls = '') => `<ul class="dily ${cls}">${ids.map(([id, q]) => `<li>${img(`dil-${id}`, '', 320, 240)}<span>${q ? `<b>${q}×</b> ` : ''}${items[id].replace(/(\d) (?=\S)/g, '$1&nbsp;').replace(/× (?=\d)/g, '×&nbsp;')}</span></li>`).join('')}</ul>`
  const sum = (steps: Step[]) => { const m: Record<string, number> = {}; for (const s of steps) for (const [k, q] of Object.entries(s.parts ?? {})) if (!made.includes(k)) m[k] = (m[k] ?? 0) + q; return Object.entries(m) }
  const all = chapters.flatMap(c => c.steps)
  const tools = [...new Set(all.flatMap(s => s.tools ?? []))].map(t => [t, 0] as [string, number])
  const step = (s: Step) => `
<li class="krok" id="krok-${s.n}">
  <h3><span class="sr">Krok </span>${s.n}</h3>
  ${s.parts || s.tools ? `<div class="potreba">${s.parts ? list(Object.entries(s.parts)) : ''}${s.tools ? list(s.tools.map(t => [t, 0]), 'naradi') : ''}</div>` : ''}
  <div class="obr">${img(`krok-${String(s.n).padStart(2, '0')}`, s.alt, 1200, 900)}</div>
  <p class="co">${cz(s.t)}</p>
  ${s.warn ? `<p class="pozor"><b>Pozor:</b> ${cz(s.warn)}</p>` : ''}${s.note ? `<p class="tip">${cz(s.note)}</p>` : ''}
</li>`
  const chapter = (c: Data['chapters'][number], i: number) => `
<section class="kapitola" id="${c.id}">
  <header>
    <div>
      <p class="cast">Část ${i + 1} z ${chapters.length}</p>
      <h2>${c.title}</h2>
      <p>${cz(c.goal)}</p>
      <p class="detail">Podrobně v&nbsp;<a href="/navod/">textovém návodu</a>: ${c.detail.map(d => `<a href="/navod/#krok-${d}">krok ${d}</a>`).join(', ')}</p>
    </div>
    ${img(`cil-${c.id}`, `Hotová část: ${c.title}`, 1200, 900)}
    ${sum(c.steps).length ? `<div class="priprav"><h3>Připravte si</h3>${list(sum(c.steps))}</div>` : ''}
  </header>
  <ol class="kroky" style="list-style:none">${c.steps.map(step).join('')}
  </ol>
</section>`
  // header and footer are taken from the text manual, so there is one copy to edit
  const manual = await Bun.file(`${root}web/public/navod/index.html`).text()
  const cut = (a: string, b: string) => manual.slice(manual.indexOf(a), manual.indexOf(b) + b.length)
  const template = await Bun.file(new URL('template.html', import.meta.url)).text()
  const fill: Record<string, string> = {
    HEAD: cut('<a class="skip"', '</header>'), FOOT: cut('<footer class="site-foot', '</footer>'), CIL: img('cil-ul', 'Hotová váha: úl na plošině, pod ní krabička s elektronikou, vedle solární panel', 1200, 900, true),
    POCET: String(all.length), DILY: list(sum(all), 'velke'), NARADI: list(tools, 'velke naradi'), KAPITOLY: chapters.map(chapter).join('\n'),
    OBSAH: chapters.map((c, i) => `<li><a href="#${c.id}">${img(`cil-${c.id}`, '', 1200, 900)}<span><b>${i + 1}</b> ${c.title}</span></a></li>`).join(''),
  }
  await Bun.write(`${out}index.html`, template.replace(/\{\{(\w+)\}\}/g, (_, k) => fill[k] ?? ''))
}

let done!: (e?: string) => void
const finished = new Promise<string | undefined>((r) => { done = r })
const server = Bun.serve({ port: 0, hostname: '127.0.0.1', async fetch(req) {
  const path = decodeURIComponent(new URL(req.url).pathname)
  if (req.method === 'POST') {
    const name = path.slice(6), body = await req.text()
    if (name === 'data') await writePage(JSON.parse(body))
    else if (name === 'done') done()
    else if (name === 'error') done(body)
    else await Bun.write(`${out}img/${name}.webp`, Buffer.from(body, 'base64'))
    return new Response('ok')
  }
  const file = Bun.file(root + (/^\/(site-chrome\.css|fonts\/)/.test(path) ? 'web/public' : '') + path)
  return await file.exists() ? new Response(file) : new Response('', { status: 404 })
} })
const only = process.argv.slice(2).join(',')
const chrome = Bun.spawn([process.env.CHROMIUM ?? 'chromium', '--headless', '--enable-unsafe-swiftshader', '--use-angle=swiftshader', '--remote-debugging-port=0', `--user-data-dir=${process.env.TMPDIR ?? '/tmp'}/stavebnice-chrome-${process.pid}`, `http://127.0.0.1:${server.port}/scripts/stavebnice/page.html${only ? `?only=${only}` : ''}`], { stdout: 'ignore', stderr: 'ignore' })
const timer = setTimeout(() => done('timeout: pictures not finished in 5 minutes'), 300_000)
const error = await finished
clearTimeout(timer); chrome.kill(); server.stop(true)
if (error) { console.error(error); process.exit(1) }
console.log('pictures done')
