// Layered left-to-right layout for the topology map (pure functions, unit-tested).
//   ingress -> service/cronjob/hpa/policy -> workload/job -> pod (or pod group) -> config/secret/pvc/account -> volume -> node
// Each namespace is a horizontal lane; nodes are ordered per column by the barycentre of their neighbours.
// Volumes and nodes are cluster-wide: they sit after the lanes, aligned with the pods that use them.
import { tone } from './util'

export type GNode = { id: string; kind: string; name: string; namespace: string; status: string; detail?: string; issue?: string; count?: number; gkey?: string }
export type GEdge = { from: string; to: string; type: string }
export type Placed = GNode & { x: number; y: number; w: number; h: number }
export type Lane = { ns: string; y: number; h: number }

export const COL: Record<string, number> = {
  ingress: 0, service: 1, cronjob: 1, hpa: 1, netpol: 1, deployment: 2, statefulset: 2, daemonset: 2, replicaset: 2, job: 2, owner: 2,
  pod: 3, podgroup: 3, configmap: 4, secret: 4, pvc: 4, serviceaccount: 4, pv: 5, node: 6,
}
const GLOBAL = new Set(['pv', 'node'])
export const NW = 172, NH = 28, GAPX = 84, GAPY = 10, LANE_HEAD = 30, LANE_PAD = 18
const col = (k: string) => COL[k] ?? 2

export type ViewOpts = { hidden: Set<string>; problems: boolean; expanded: Set<string>; groupMin: number }

export const isProblem = (n: GNode) => !!n.issue || tone(n.status) === 'bad' || tone(n.status) === 'warn'

export function buildView(nodes: GNode[], edges: GEdge[], o: ViewOpts) {
  let ns = nodes.filter((n) => !o.hidden.has(n.kind))
  let ids = new Set(ns.map((n) => n.id))
  let es = edges.filter((e) => ids.has(e.from) && ids.has(e.to))

  if (o.problems) {
    // problem nodes, everything upstream of them (who reaches them) and their direct neighbours
    const up = new Map<string, string[]>()
    for (const e of es) up.set(e.to, [...(up.get(e.to) ?? []), e.from])
    const keep = new Set<string>()
    const bad = new Set(ns.filter(isProblem).map((n) => n.id))
    const todo = [...bad]
    todo.forEach((id) => keep.add(id))
    for (let id = todo.pop(); id; id = todo.pop()) for (const f of up.get(id) ?? []) if (!keep.has(f)) { keep.add(f); todo.push(f) }
    for (const e of es) { if (bad.has(e.from)) keep.add(e.to); if (bad.has(e.to)) keep.add(e.from) } // direct neighbours, for context
    ns = ns.filter((n) => keep.has(n.id))
    ids = new Set(ns.map((n) => n.id))
    es = es.filter((e) => ids.has(e.from) && ids.has(e.to))
  }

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
    if (ms.length <= o.groupMin || o.expanded.has(key)) continue
    const worst = ms.reduce((a, b) => (rank(b.status) > rank(a.status) ? b : a))
    const gid = 'group/' + key
    ms.forEach((m) => remap.set(m.id, gid))
    const by = new Map<string, number>()
    ms.forEach((m) => by.set(m.status, (by.get(m.status) ?? 0) + 1))
    const detail = [...by].sort((a, b) => b[1] - a[1]).map(([s, c]) => `${c} ${s}`).join(' · ')
    const bad = ms.filter((m) => m.issue || tone(m.status) === 'bad').length
    ns.push({ id: gid, kind: 'podgroup', name: `${ms.length} pod`, namespace: ms[0].namespace, status: worst.status, detail, issue: bad ? `${bad} con problemi` : '', count: ms.length, gkey: key })
  }
  ns = ns.filter((n) => !remap.has(n.id))
  const seen = new Set<string>()
  es = es.map((e) => ({ ...e, from: remap.get(e.from) ?? e.from, to: remap.get(e.to) ?? e.to }))
    .filter((e) => { const k = e.from + '|' + e.to + '|' + e.type; if (seen.has(k) || e.from === e.to) return false; seen.add(k); return true })
  return { nodes: ns, edges: es }
}

const mean = (a: number[]) => a.reduce((x, y) => x + y, 0) / a.length
const maxOf = (a: Iterable<number>) => { let m = 0; for (const v of a) if (v > m) m = v; return m }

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
  for (const n of nodes) if (!GLOBAL.has(n.kind)) byNs.set(n.namespace, [...(byNs.get(n.namespace) ?? []), n])
  const lanes: Lane[] = []
  let top = 0
  const X = (c: number) => 24 + c * (NW + GAPX)
  const step = NH + GAPY

  for (const ns of [...byNs.keys()].sort()) {
    const list = byNs.get(ns)!
    const local = new Map<string, number>() // y inside the lane
    const cols = new Map<number, GNode[]>()
    for (const n of list) cols.set(col(n.kind), [...(cols.get(col(n.kind)) ?? []), n])
    const settle = (c: number, desired: (n: GNode) => number) => {
      const arr = (cols.get(c) ?? []).map((n) => ({ n, d: desired(n) }))
      arr.sort((a, b) => (a.d === b.d ? a.n.name.localeCompare(b.n.name) : a.d - b.d))
      let y = -Infinity
      for (const { n, d } of arr) { y = Math.max(isFinite(d) ? d : y + step, y + step, 0); local.set(n.id, y) }
    }
    const nbrY = (n: GNode) => {
      const ys = [...(adj.get(n.id) ?? [])].filter((id) => local.has(id)).map((id) => local.get(id)!)
      return ys.length ? mean(ys) : Infinity
    }
    // pods first, ordered by parent so siblings stay together
    const pods = (cols.get(3) ?? []).sort((a, b) => (parentOf.get(a.id) ?? '').localeCompare(parentOf.get(b.id) ?? '') || a.name.localeCompare(b.name))
    pods.forEach((p, i) => local.set(p.id, i * step))
    settle(2, nbrY)
    settle(1, nbrY)
    settle(0, nbrY)
    settle(4, nbrY)
    // a second sweep with everything placed straightens columns that depended on a later one
    settle(2, nbrY); settle(1, nbrY); settle(0, nbrY)
    const bottom = maxOf(local.values()) + NH
    for (const n of list) placed.set(n.id, { ...n, x: X(col(n.kind)), y: top + LANE_HEAD + local.get(n.id)!, w: NW, h: NH })
    const h = LANE_HEAD + bottom + LANE_PAD
    lanes.push({ ns, y: top, h })
    top += h + 14
  }

  // cluster-wide volumes and nodes: their own columns, aligned with the objects they connect to
  let bottomY = 0
  for (const kind of ['pv', 'node']) {
    const hw = nodes.filter((n) => n.kind === kind).map((n) => ({
      n, d: (() => { const ys = [...(adj.get(n.id) ?? [])].map((id) => placed.get(id)?.y).filter((v): v is number => v !== undefined); return ys.length ? mean(ys) : Infinity })(),
    })).sort((a, b) => (a.d === b.d ? a.n.name.localeCompare(b.n.name) : a.d - b.d))
    let y = -Infinity
    for (const { n, d } of hw) {
      y = Math.max(isFinite(d) ? d : y + step, y + step, 0)
      placed.set(n.id, { ...n, x: X(col(kind)), y, w: NW, h: NH })
      bottomY = Math.max(bottomY, y + NH)
    }
  }
  const last = Math.max(3, ...nodes.map((n) => col(n.kind))) // only the columns in use take room
  const width = X(last + 1) - GAPX + 24
  const height = Math.max(top, bottomY + 24, 100)
  return { placed, lanes, width, height }
}
