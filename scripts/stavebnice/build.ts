// Picture manual in Czech and English: draws the steps in headless Chromium.
// Usage: bun scripts/stavebnice/build.ts [step numbers or part ids, or html for the pages without pictures]
import { existsSync } from 'node:fs'
import { cs, en } from './en.js'
const root = new URL('../../', import.meta.url).pathname, pub = `${root}web/public`
const LANG = {
  cs: { t: cs, dir: '/navod/stavebnice/', text: '/navod/', other: ['/en/manual/', '/en/manual/pictures/'], pdf: 'ulova-vaha-v-obrazcich.pdf' },
  en: { t: en, dir: '/en/manual/pictures/', text: '/en/manual/', other: ['/navod/', '/navod/stavebnice/'], pdf: 'beehive-scale-in-pictures.pdf' },
}
interface Step { n: number, t: string, alt: string, note?: string, warn?: string, parts?: Record<string, number>, tools?: string[] }
interface Data { own: string[], items: Record<string, string>, chapters: { id: string, title: string, goal: string, detail: number[], steps: Step[] }[] }

// Czech one-letter prepositions stay with the next word
const nbsp = (s: string) => s.replace(/(^|[\s(])([aikosuvzAIKOSUVZ]) /g, '$1$2&nbsp;')

async function writePage(lang: 'cs' | 'en', { items, own, chapters }: Data) {
  const { t, dir, text, other, pdf } = LANG[lang], cz = lang === 'cs' ? nbsp : (s: string) => s
  // the English page shares the Czech pictures that have no words in them
  const img = (name: string, alt: string, w: number, h: number, eager = false) => `<img src="${lang === 'cs' || own.includes(name) ? '' : LANG.cs.dir}img/${name}.webp" alt="${alt.replaceAll('"', '&quot;')}" width="${w}" height="${h}"${eager ? '' : ' loading="lazy"'}>`
  const made = ['kus', 'pulka'] // cut from other parts during the build
  const list = (ids: [string, number][], cls = '') => `<ul class="dily ${cls}">${ids.map(([id, q]) => `<li>${img(`dil-${id}`, '', 320, 240)}<span>${q ? `<b>${q}×</b> ` : ''}${items[id].replace(/(\d) (?=\S)/g, '$1&nbsp;').replace(/× (?=\d)/g, '×&nbsp;')}</span></li>`).join('')}</ul>`
  const sum = (steps: Step[]) => { const m: Record<string, number> = {}; for (const s of steps) for (const [k, q] of Object.entries(s.parts ?? {})) if (!made.includes(k)) m[k] = (m[k] ?? 0) + q; return Object.entries(m) }
  const all = chapters.flatMap(c => c.steps)
  const tools = [...new Set(all.flatMap(s => s.tools ?? []))].map(t => [t, 0] as [string, number])
  const step = (s: Step) => `
<li class="krok" id="krok-${s.n}">
  <h3><span class="sr">${t('Krok')} </span>${s.n}</h3>
  ${s.parts || s.tools ? `<div class="potreba">${s.parts ? list(Object.entries(s.parts)) : ''}${s.tools ? list(s.tools.map(t => [t, 0]), 'naradi') : ''}</div>` : ''}
  <div class="obr">${img(`krok-${String(s.n).padStart(2, '0')}`, s.alt, 1200, 900)}</div>
  <p class="co">${cz(s.t)}</p>
  ${s.warn ? `<p class="pozor"><b>${t('Pozor:')}</b> ${cz(s.warn)}</p>` : ''}${s.note ? `<p class="tip">${cz(s.note)}</p>` : ''}
</li>`
  const chapter = (c: Data['chapters'][number], i: number) => `
<section class="kapitola" id="${c.id}">
  <header>
    <div>
      <p class="cast">${t('Část')} ${i + 1} ${t('z')} ${chapters.length}</p>
      <h2>${c.title}</h2>
      <p>${cz(c.goal)}</p>
      <p class="detail">${t('Podrobně v&nbsp;<a href="/navod/">textovém návodu</a>')}: ${c.detail.map(d => `<a href="${text}#krok-${d}">${t('krok')} ${d}</a>`).join(', ')}</p>
    </div>
    ${img(`cil-${c.id}`, `${t('Hotová část')}: ${c.title}`, 1200, 900)}
    ${sum(c.steps).length ? `<div class="priprav"><h3>${t('Připravte si')}</h3>${list(sum(c.steps))}</div>` : ''}
  </header>
  <ol class="kroky" style="list-style:none">${c.steps.map(step).join('')}
  </ol>
</section>`
  // header and footer are taken from the text manual, so there is one copy to edit
  const source = `${pub}${text}index.html`
  const manual = await Bun.file(source).text()
  const cut = (a: string, b: string) => {
    const from = manual.indexOf(a), to = manual.indexOf(b, from)
    if (from < 0 || to < 0) throw new Error(`${source}: ${a} … ${b} not found`)
    return manual.slice(from, to + b.length).replaceAll(`href="${other[0]}"`, `href="${other[1]}"`) // language switch
  }
  const head = cut('<a class="skip"', '</header>')
  if (!head.includes(`href="${other[1]}"`)) throw new Error(`${source}: no language switch to ${other[0]} in the header`)
  const template = await Bun.file(new URL('template.html', import.meta.url)).text()
  const fill: Record<string, string> = {
    LANG: lang, PDF: pdf, HEAD: head, FOOT: cut('<footer class="site-foot', '</footer>'), CIL: img('cil-ul', t('Hotová váha: úl na plošině, pod ní krabička s elektronikou, vedle solární panel'), 1200, 900, true),
    POCET: String(all.length), DILY: list(sum(all), 'velke'), NARADI: list(tools, 'velke naradi'), KAPITOLY: chapters.map(chapter).join('\n'),
    OBSAH: chapters.map((c, i) => `<li><a href="#${c.id}">${img(`cil-${c.id}`, '', 1200, 900)}<span><b>${i + 1}</b> ${c.title}</span></a></li>`).join(''),
  }
  const html = template.replace(/\{\{(.+?)\}\}/g, (_, k) => fill[k] ?? t(k))
  await Bun.write(`${pub}${dir}index.html`, html)
  // header and footer have the language switch in the other language
  const left = lang === 'en' && html.replace(head, '').replace(fill.FOOT!, '').replace(/Úloskop|µŠup/g, '').match(/.{0,40}[ěščřžýáíéúůťďň].{0,40}/i)
  if (left) throw new Error(`Czech text on the English page: ${left[0]}`)
}

let own: string[] = []
let done!: (e?: string) => void
const finished = new Promise<string | undefined>((r) => { done = r })
const key = crypto.randomUUID() // only our own page may save files
const server = Bun.serve({ port: 0, hostname: '127.0.0.1', error: e => new Response(e.message, { status: 500 }), async fetch(req) {
  const url = new URL(req.url), path = decodeURIComponent(url.pathname)
  if (req.headers.get('host') !== `127.0.0.1:${server.port}` || path.split('/').includes('..')) return new Response('', { status: 403 })
  if (req.method === 'POST') {
    if (url.searchParams.get('key') !== key) return new Response('', { status: 403 })
    const name = path.slice(6), body = await req.text()
    if (name === 'data') { const [czech, english]: [Data, Data] = JSON.parse(body); own = english.own; await writePage('cs', czech); await writePage('en', english) }
    else if (name === 'done') done()
    else if (name === 'error') done(body)
    else { const [lang, file] = name.split('/') as ['cs' | 'en', string]; await Bun.write(`${pub}${LANG[lang].dir}img/${file}.webp`, Buffer.from(body, 'base64')) }
    return new Response('ok')
  }
  const file = Bun.file(root + (/^\/(site-chrome\.css|fonts\/)/.test(path) ? 'web/public' : '') + path)
  return await file.exists() ? new Response(file) : new Response('', { status: 404 })
} })
const only = process.argv.slice(2).join(',')
const chrome = Bun.spawn([process.env.CHROMIUM ?? 'chromium', '--headless', '--enable-unsafe-swiftshader', '--use-angle=swiftshader', '--remote-debugging-port=0', `--user-data-dir=${process.env.TMPDIR ?? '/tmp'}/stavebnice-chrome-${process.pid}`, `http://127.0.0.1:${server.port}/scripts/stavebnice/page.html?key=${key}${only ? `&only=${only}` : ''}`], { stdout: 'ignore', stderr: 'ignore' })
const timer = setTimeout(() => done('timeout: pictures not finished in 5 minutes'), 300_000)
const error = await finished
clearTimeout(timer); chrome.kill(); server.stop(true)
if (error) { console.error(error); process.exit(1) }
const missing = own.filter(name => !existsSync(`${pub}${LANG.en.dir}img/${name}.webp`))
if (missing.length) { console.error(`English pictures missing, run a full build: ${missing.join(', ')}`); process.exit(1) }
console.log('done')
