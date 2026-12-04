import { test } from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { EN } from '../src/lib/core/i18n.ts'

// every t('…') key used in the UI must have an English translation, and every translation must use the same {placeholders}
const files: string[] = []
;(function walk(d: string) { for (const f of fs.readdirSync(d)) { const p = path.join(d, f); fs.statSync(p).isDirectory() ? walk(p) : /\.(svelte|ts)$/.test(p) && !/(i18n|prefs\.svelte)\.ts$/.test(p) && files.push(p) } })('src')
const keys = new Set<string>()
for (const f of files) for (const m of fs.readFileSync(f, 'utf8').matchAll(/\bt\('((?:[^'\\]|\\.)*)'/g)) keys.add(m[1].replace(/\\'/g, "'"))
const labels = ['Revisioni', 'Metriche', 'Eventi', 'Values', 'Manifest', 'Note', 'Storico', 'Scuro', 'Chiaro', 'Sistema', 'Compatta', 'Normale', 'Ampia', 'Ultimo cluster', 'Flotta', 'Mappa', 'Impostazioni', 'vista', 'azione', 'cluster', 'namespace', 'Conferma']
labels.forEach((l) => keys.add(l))

test('all UI keys are translated', () => {
  const missing = [...keys].filter((k) => !(k in EN))
  assert.deepEqual(missing, [])
})
test('placeholders match between languages', () => {
  const ph = (s: string) => (s.match(/\{\w+\}/g) ?? []).sort().join()
  for (const [k, v] of Object.entries(EN)) assert.equal(ph(v), ph(k), `placeholders differ for "${k}"`)
})
