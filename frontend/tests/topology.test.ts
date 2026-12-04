import { test } from 'node:test'
import assert from 'node:assert/strict'
import { buildView, layout, NH, COL, type GNode, type GEdge } from '../src/lib/topolayout.ts'

const n = (kind: string, ns: string, name: string, status = ''): GNode => ({ id: `${kind}/${ns}/${name}`, kind, namespace: ns, name, status })
const mk = (podsCount: number) => {
  const nodes = [n('ingress', 'a', 'web'), n('service', 'a', 'web'), n('deployment', 'a', 'web'), n('service', 'b', 'db'), n('statefulset', 'b', 'db'), n('node', '', 'n1')]
  const edges: GEdge[] = [
    { from: 'ingress/a/web', to: 'service/a/web', type: 'routes' },
    { from: 'service/b/db', to: 'service/a/web', type: 'external' },
  ]
  for (let i = 0; i < podsCount; i++) {
    const p = n('pod', 'a', 'web-' + i, i === 0 ? 'CrashLoopBackOff' : 'Running'); nodes.push(p)
    edges.push({ from: 'service/a/web', to: p.id, type: 'selects' }, { from: 'deployment/a/web', to: p.id, type: 'owns' }, { from: p.id, to: 'node//n1', type: 'runs-on' })
  }
  const q = n('pod', 'b', 'db-0', 'Running'); nodes.push(q)
  edges.push({ from: 'statefulset/b/db', to: q.id, type: 'owns' }, { from: 'service/b/db', to: q.id, type: 'selects' })
  return { nodes, edges }
}
const open = { config: false, nodes: true, expanded: new Set<string>(), groupMin: 5 }

test('small groups are not collapsed; big ones fold into one node carrying the worst status', () => {
  let { nodes, edges } = mk(3)
  let v = buildView(nodes, edges, open)
  assert.equal(v.nodes.filter((x) => x.kind === 'pod').length, 4)
  ;({ nodes, edges } = mk(12))
  v = buildView(nodes, edges, open)
  const g = v.nodes.find((x) => x.kind === 'podgroup')!
  assert.equal(g.count, 12); assert.equal(g.status, 'CrashLoopBackOff')
  assert.ok(v.edges.every((e) => v.nodes.some((x) => x.id === e.from) && v.nodes.some((x) => x.id === e.to)))
  assert.equal(v.edges.filter((e) => e.to === g.id && e.type === 'selects').length, 1) // 12 edges folded into 1
  const exp = buildView(nodes, edges, { ...open, expanded: new Set([g.gkey!]) })
  assert.equal(exp.nodes.filter((x) => x.kind === 'pod').length, 13)
})

test('layout places every node, columns are ordered and nothing overlaps', () => {
  const { nodes, edges } = mk(8)
  const v = buildView(nodes, edges, { ...open, groupMin: 99 })
  const L = layout(v.nodes, v.edges)
  assert.equal(L.placed.size, v.nodes.length)
  assert.deepEqual(L.lanes.map((l) => l.ns), ['a', 'b'])
  const seen = new Map<string, number[]>()
  for (const p of L.placed.values()) {
    const k = p.x + '|' + (p.kind === 'node' ? 'hw' : p.namespace)
    const ys = seen.get(k) ?? []
    for (const y of ys) assert.ok(Math.abs(y - p.y) >= NH, `overlap in column ${k}`)
    seen.set(k, [...ys, p.y])
  }
  const x = (id: string) => L.placed.get(id)!.x
  assert.ok(x('ingress/a/web') < x('service/a/web') && x('service/a/web') < x('deployment/a/web') && x('deployment/a/web') < x('pod/a/web-0') && x('pod/a/web-0') < x('node//n1'))
  for (const p of L.placed.values()) { assert.equal(p.x, 24 + COL[p.kind] * (p.w + 84)); assert.ok(p.y >= 0 && p.y + p.h <= L.height) }
  const lane = (ns: string) => L.lanes.find((l) => l.ns === ns)!
  assert.ok(L.placed.get('pod/a/web-0')!.y >= lane('a').y && L.placed.get('pod/b/db-0')!.y >= lane('b').y)
})

test('layout of an empty graph does not throw', () => {
  const L = layout([], [])
  assert.equal(L.placed.size, 0); assert.ok(L.height > 0)
})
