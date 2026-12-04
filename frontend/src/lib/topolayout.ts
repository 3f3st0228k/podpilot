// Layered left-to-right layout for the topology map (pure functions, unit-tested).
//   ingress -> service/cronjob -> workload/job -> pod (or pod group) -> config/secret/pvc -> node
// Each namespace is a horizontal lane; nodes are ordered per column by the barycentre of their neighbours.
import { tone } from './util'

export type GNode = { id: string; kind: string; name: string; namespace: string; status: string; count?: number; gkey?: string }
export type GEdge = { from: string; to: string; type: string }
export type Placed = GNode & { x: number; y: number; w: number; h: number }
export type Lane = { ns: string; y: number; h: number }

export const COL: Record<string, number> = {
  ingress: 0, service: 1, cronjob: 1, deployment: 2, statefulset: 2, daemonset: 2, replicaset: 2, job: 2,
  pod: 3, podgroup: 3, configmap: 4, secret: 4, pvc: 4, node: 5,
}
export const NW = 172, NH = 28, GAPX = 84, GAPY = 10, LANE_HEAD = 30, LANE_PAD = 18

export function buildView(nodes: GNode[], edges: GEdge[], o: { config: boolean; nodes: boolean; expanded: Set<string>; groupMin: number }) {
  const keep = (n: GNode) => (o.config || !['configmap', 'secret', 'pvc'].includes(n.kind)) && (o.nodes || n.kind !== 'node')
  let ns = nodes.filter(keep)
  const ids = new Set(ns.map((n) => n.id))
  let es = edges.filter((e) => ids.has(e.from) && ids.has(e.to))

  // collapse big groups of pods that share the same parent
  const parent = new Map<string, string>()
  for (const e of es) if (e.type === 'owns' && e.to.startsWith('pod/') && !parent.has(e.to)) parent.set(e.to, e.from)
  const groups = new Map<string, GNode[]>()
  for (const n of ns) if (n.kind === 'pod') {
    const key = (parent.get(n.id) ?? 'standalone/' + n.namespace) + '|' + n.namespace
    groups.set(key, [...(groups.get(key) ?? []), n])
  }
  const remap = new Map<string, string>()
  const rank = (s: string) => (tone(s) === 'bad' ? 3 : tone(s) === 'warn' ? 2 : tone(s) === 'ok' ? 0 : 1)
  for (const [key, ms] of groups) {
    const parentId = key.split('|')[0]
    if (ms.length <= o.groupMin || o.expanded.has(key)) continue
    const worst = ms.reduce((a, b) => (rank(b.status) > rank(a.status) ? b : a))
    const gid = 'group/' + key
    ms.forEach((m) => remap.set(m.id, gid))
    ns = ns.filter((n) => !remap.has(n.id))
    ns.push({ id: gid, kind: 'podgroup', name: `${ms.length} pod`, namespace: ms[0].namespace, status: worst.status, count: ms.length, gkey: key })
    void parentId
  }
  const seen = new Set<string>()
  es = es.map((e) => ({ ...e, from: remap.get(e.from) ?? e.from, to: remap.get(e.to) ?? e.to }))
    .filter((e) => { const k = e.from + '|' + e.to + '|' + e.type; if (seen.has(k) || e.from === e.to) return false; seen.add(k); return true })
  return { nodes: ns, edges: es }
}

const mean = (a: number[]) => a.reduce((x, y) => x + y, 0) / a.length

export function layout(nodes: GNode[], edges: GEdge[]) {
  const placed = new Map<string, Placed>()
  const adj = new Map<string, Set<string>>()
  for (const e of edges) {
    if (!adj.has(e.from)) adj.set(e.from, new Set())
    if (!adj.has(e.to)) adj.set(e.to, new Set())
    adj.get(e.from)!.add(e.to); adj.get(e.to)!.add(e.from)
  }
  const parentOf = new Map<string, string>()
  for (const e of edges) if (e.type === 'owns' && !parentOf.has(e.to)) parentOf.set(e.to, e.from)

  const byNs = new Map<string, GNode[]>()
  for (const n of nodes) if (n.kind !== 'node') byNs.set(n.namespace, [...(byNs.get(n.namespace) ?? []), n])
  const lanes: Lane[] = []
  let top = 0
  const X = (col: number) => 24 + col * (NW + GAPX)

  for (const ns of [...byNs.keys()].sort()) {
    const list = byNs.get(ns)!
    const local = new Map<string, number>() // y inside the lane
    const cols = new Map<number, GNode[]>()
    for (const n of list) cols.set(COL[n.kind] ?? 2, [...(cols.get(COL[n.kind] ?? 2) ?? []), n])
    const step = NH + GAPY
    const settle = (col: number, desired: (n: GNode) => number) => {
      const arr = (cols.get(col) ?? []).map((n) => ({ n, d: desired(n) }))
      arr.sort((a, b) => (a.d === b.d ? a.n.name.localeCompare(b.n.name) : a.d - b.d))
      let y = -Infinity
      for (const { n, d } of arr) { y = Math.max(isFinite(d) ? d : y + step, y + step, 0); local.set(n.id, y) }
    }
    const nbrY = (n: GNode, filter: (id: string) => boolean) => {
      const ys = [...(adj.get(n.id) ?? [])].filter((id) => local.has(id) && filter(id)).map((id) => local.get(id)!)
      return ys.length ? mean(ys) : Infinity
    }
    // pods first, ordered by parent so siblings stay together
    const pods = (cols.get(3) ?? []).sort((a, b) => (parentOf.get(a.id) ?? '').localeCompare(parentOf.get(b.id) ?? '') || a.name.localeCompare(b.name))
    pods.forEach((p, i) => local.set(p.id, i * step))
    settle(2, (n) => nbrY(n, (id) => local.has(id)))
    settle(1, (n) => nbrY(n, (id) => local.has(id)))
    settle(0, (n) => nbrY(n, (id) => local.has(id)))
    settle(4, (n) => nbrY(n, (id) => local.has(id)))
    const bottom = Math.max(0, ...[...local.values()]) + NH
    for (const n of list) placed.set(n.id, { ...n, x: X(COL[n.kind] ?? 2), y: top + LANE_HEAD + local.get(n.id)!, w: NW, h: NH })
    const h = LANE_HEAD + bottom + LANE_PAD
    lanes.push({ ns, y: top, h })
    top += h + 14
  }

  // cluster-wide nodes live in their own column, aligned with the pods they run
  const hw = nodes.filter((n) => n.kind === 'node').map((n) => ({
    n, d: (() => { const ys = [...(adj.get(n.id) ?? [])].map((id) => placed.get(id)?.y).filter((v): v is number => v !== undefined); return ys.length ? mean(ys) : Infinity })(),
  })).sort((a, b) => (a.d === b.d ? a.n.name.localeCompare(b.n.name) : a.d - b.d))
  let y = -Infinity
  for (const { n, d } of hw) {
    y = Math.max(isFinite(d) ? d : y + NH + GAPY, y + NH + GAPY, 0)
    placed.set(n.id, { ...n, x: X(5), y, w: NW, h: NH })
  }
  const width = X(6) - GAPX + 24
  const height = Math.max(top, y + NH + 24, 100)
  return { placed, lanes, width, height }
}
