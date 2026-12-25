import { expect, test } from 'bun:test'
import { createHash, verify } from 'node:crypto'

const root = `${import.meta.dir}/../..`
const ota = `${root}/web/public/flash/ota`

test('the automatic update is signed with the key the scales trust', async () => {
  const [version, size, sha, sig] = (await Bun.file(`${ota}/release.txt`).text()).trim().split(' ')
  const firmware = Buffer.from(await Bun.file(`${ota}/firmware.bin`).arrayBuffer())
  const header = await Bun.file(`${root}/firmware/ulova_vaha/ota_key.h`).text()
  const key = [...header.matchAll(/"([^"\\]+)\\n"/g)].map(m => m[1]).join('\n')

  expect(firmware.length).toBe(Number(size))
  expect(createHash('sha256').update(firmware).digest('hex')).toBe(sha!)
  expect(firmware.includes(`firmware ${version} ==`)).toBe(true)
  expect(verify('sha256', Buffer.from(`uloskop-ota\n${version}\n${size}\n${sha}\n`), key, Buffer.from(sig!, 'hex'))).toBe(true)
})
