import { expect, test } from 'bun:test'
import { Glob } from 'bun'
import { toCzech, toEnglish } from '../app/utils/lang'
import { serverMessages } from '../app/utils/serverMessages'

test('addresses translate both ways', () => {
  for (const [cs, en] of [['/', '/en/'], ['/dily/', '/en/parts/'], ['/app/vaha/ab12?x=1#dily', '/en/app/scale/ab12?x=1#dily'], ['/navod/stavebnice/', '/en/manual/pictures/']]) {
    expect(toEnglish(cs!)).toBe(en!)
    expect(toCzech(en!)).toBe(cs!)
  }
  expect(toCzech('/en')).toBe('/')
})

test('every Czech server message has an English version', async () => {
  const backend = `${import.meta.dir}/../../backend`
  const missing: string[] = []
  for await (const file of new Glob('*.go').scan(backend)) {
    if (file.endsWith('_test.go')) continue
    const code = await Bun.file(`${backend}/${file}`).text()
    for (const line of code.split('\n').filter(l => !l.includes('slog.'))) {
      for (const [, msg] of line.matchAll(/"([A-ZČŘŠŽÚ][^"\\%]*[ěščřžýáíéúůňťď][^"\\%]*\.)"/g)) {
        if (!(msg! in serverMessages)) missing.push(`${file}: ${msg}`)
      }
    }
  }
  expect(missing).toEqual([])
})
