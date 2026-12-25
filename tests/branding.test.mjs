import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const root = new URL('../', import.meta.url)
const read = (path) => readFileSync(new URL(path, root), 'utf8')

test('admin wordmark displays the LinkNest name', () => {
  const logo = read('web/admin/src/components/Logo.vue')
  assert.match(logo, />LinkNest</)
  assert.doesNotMatch(logo, /530\.28|M13\.61/)
})

for (const app of ['admin', 'portal']) {
  test(`${app} favicon identifies LinkNest and uses the new symbol`, () => {
    const icon = read(`web/${app}/public/favicon.svg`)
    assert.match(icon, /<title>LinkNest<\/title>/)
    assert.match(icon, /viewBox="0 0 64 64"/)
    assert.doesNotMatch(icon, /212\.28|M13\.61/)
  })
}
