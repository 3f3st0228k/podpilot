import { test } from 'node:test'
import assert from 'node:assert/strict'
import { compile, tokenize, secs } from '../src/lib/core/filter.ts'

const cols = ['Name', 'Ready', 'Status', 'Restarts', 'Age']
const row = (name: string, ns: string, cells: string[], labels: Record<string, string> = {}) => ({ name, namespace: ns, cells: [name, ...cells], labels })
const rows = [
  row('api-1', 'prod', ['1/1', 'Running', '0', '3d4h'], { app: 'api', tier: 'web' }),
  row('api-2', 'prod', ['0/1', 'CrashLoopBackOff', '14', '5h'], { app: 'api', tier: 'web' }),
  row('db-0', 'data', ['1/1', 'Running', '2', '10m'], { app: 'db' }),
  row('job-x', 'prod', ['0/1', 'Error', '0', '30s']),
]
const pick = (q: string) => rows.filter(compile(q, cols)).map((r) => r.name)

test('free text, case-insensitive, all words must match', () => {
  assert.deepEqual(pick('API'), ['api-1', 'api-2'])
  assert.deepEqual(pick('api prod'), ['api-1', 'api-2'])
  assert.deepEqual(pick('api -crash'), ['api-1'])
  assert.deepEqual(pick(''), ['api-1', 'api-2', 'db-0', 'job-x'])
})
test('column filters with alternatives, exact and negation', () => {
  assert.deepEqual(pick('status:crash|error'), ['api-2', 'job-x'])
  assert.deepEqual(pick('status=running'), ['api-1', 'db-0'])
  assert.deepEqual(pick('status!=running'), ['api-2', 'job-x'])
  assert.deepEqual(pick('-status:running'), ['api-2', 'job-x'])
  assert.deepEqual(pick('ns:data'), ['db-0'])
})
test('numeric and duration comparisons', () => {
  assert.deepEqual(pick('restarts>1'), ['api-2', 'db-0'])
  assert.deepEqual(pick('restarts>=14'), ['api-2'])
  assert.deepEqual(pick('age<1h'), ['db-0', 'job-x'])
  assert.deepEqual(pick('age>1d'), ['api-1'])
  assert.equal(secs('3d4h'), 3 * 86400 + 4 * 3600)
})
test('labels: key=value, key exists, shorthand, negation', () => {
  assert.deepEqual(pick('label:app=api'), ['api-1', 'api-2'])
  assert.deepEqual(pick('label:tier'), ['api-1', 'api-2'])
  assert.deepEqual(pick('app=db'), ['db-0'])
  assert.deepEqual(pick('app!=api'), ['db-0', 'job-x'])
})
test('is:problem, regex, quotes, unknown input never throws', () => {
  assert.deepEqual(pick('is:problem'), ['api-2', 'job-x'])
  assert.deepEqual(pick('/^db-\\d$/'), ['db-0'])
  assert.deepEqual(tokenize('name:"a b" x'), ['name:a b', 'x'])
  assert.doesNotThrow(() => pick('/(/ status:>'))
})
