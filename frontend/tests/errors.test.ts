import test from 'node:test'
import assert from 'node:assert/strict'
import { explain } from '../src/lib/core/errors'

test('known errors get a title and a hint', () => {
  const cases: [string, string][] = [
    ['Error: Get "https://10.0.0.1:6443/api": dial tcp 10.0.0.1:6443: i/o timeout', 'Cluster non raggiungibile'],
    ['pods is forbidden: User "x" cannot list resource "pods"', 'Permesso negato'],
    ['Unauthorized', 'Credenziali non valide o scadute'],
    ['pods "x" is forbidden: exceeded quota: q', 'Quota del namespace superata'],
    ['OCI runtime exec failed: exec failed: "sh": executable file not found in $PATH', 'Nessuna shell nel container'],
    ['deployments.apps "web" not found', 'Risorsa non trovata'],
  ]
  for (const [msg, title] of cases) assert.equal(explain(msg)?.title, title, msg)
})

test('quick actions and unknown errors', () => {
  assert.equal(explain('dial tcp: connection refused')?.action, 'retry')
  assert.equal(explain('secrets is forbidden')?.action, 'rbac')
  assert.equal(explain('something nobody has seen'), null)
})
