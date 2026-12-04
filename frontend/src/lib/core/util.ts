import type { Kind } from './store.svelte'

export const GROUPS: [string, string[]][] = [
  ['Workloads', ['pods', 'deployments', 'statefulsets', 'daemonsets', 'replicasets', 'jobs', 'cronjobs']],
  ['Network', ['services', 'ingresses', 'ingressclasses', 'endpoints', 'endpointslices', 'networkpolicies']],
  ['Config', ['configmaps', 'secrets', 'resourcequotas', 'limitranges', 'horizontalpodautoscalers', 'poddisruptionbudgets', 'priorityclasses']],
  ['Storage', ['persistentvolumeclaims', 'persistentvolumes', 'storageclasses', 'volumeattachments', 'csidrivers', 'csinodes']],
  ['Access control', ['serviceaccounts', 'roles', 'rolebindings', 'clusterroles', 'clusterrolebindings']],
  ['Cluster', ['nodes', 'namespaces', 'events', 'leases', 'runtimeclasses']],
]

// Known kinds are ordered as in GROUPS; everything else (CRDs, aggregated APIs) is grouped by API group.
export function groupKinds(kinds: Kind[]) {
  const sorted = [...kinds].sort((a, b) => Number(!!a.group) - Number(!!b.group)) // core group wins duplicates (events)
  const taken = new Set<string>()
  const out: { name: string; kinds: Kind[]; custom?: boolean }[] = []
  for (const [name, list] of GROUPS) {
    const ks: Kind[] = []
    for (const r of list) {
      const k = sorted.find((k) => k.resource === r && !taken.has(r))
      if (k) { ks.push(k); taken.add(r) }
    }
    if (ks.length) out.push({ name, kinds: ks })
  }
  const rest = new Map<string, Kind[]>()
  for (const k of sorted) {
    if (taken.has(k.resource) && GROUPS.some(([, l]) => l.includes(k.resource))) continue
    const g = k.group || 'core'
    rest.set(g, [...(rest.get(g) ?? []), k])
  }
  for (const g of [...rest.keys()].sort()) out.push({ name: g, kinds: rest.get(g)!, custom: true })
  return out
}

const OK = /^(Running|Succeeded|Completed|Active|Ready|Bound|Available|True|Healthy|Complete|Approved|Established)$/i
const WARN = /^(Pending|ContainerCreating|Terminating|Progressing|Unknown|Released|PodInitializing|Init:\d.*|Suspended|Updating|Waiting|Warning)$/i
const BAD = /(Error|BackOff|Fail|OOM|Evict|NotReady|Lost|Invalid|Unhealthy|Denied|Terminated|Unschedulable|Missing)/i
export function tone(s: string) {
  if (OK.test(s)) return 'ok'
  if (BAD.test(s) || s === 'False') return 'bad'
  if (WARN.test(s)) return 'warn'
  return ''
}

export const STATUS_COLS = new Set(['Status', 'Phase', 'State'])

export function ago(ts: number | string) {
  const t = typeof ts === 'number' ? ts : Date.parse(ts) / 1000
  const s = Math.max(0, Date.now() / 1000 - t)
  if (s < 60) return `${Math.floor(s)}s`
  if (s < 3600) return `${Math.floor(s / 60)}m`
  if (s < 86400) return `${Math.floor(s / 3600)}h`
  return `${Math.floor(s / 86400)}d`
}

// "3d4h", "12m", "45s" -> seconds (for sorting Age-like columns)
export function durSecs(s: string) {
  if (!/^(\d+[dhms])+$/.test(s)) return NaN
  const u: Record<string, number> = { d: 86400, h: 3600, m: 60, s: 1 }
  return [...s.matchAll(/(\d+)([dhms])/g)].reduce((a, m) => a + +m[1] * u[m[2]], 0)
}

export function cmp(a: string, b: string) {
  const da = durSecs(a), db = durSecs(b)
  if (!isNaN(da) && !isNaN(db)) return da - db
  const na = parseFloat(a), nb = parseFloat(b)
  if (!isNaN(na) && !isNaN(nb) && /^[\d.]+\w*$/.test(a) && /^[\d.]+\w*$/.test(b) && na !== nb) return na - nb
  return a.localeCompare(b, undefined, { numeric: true })
}

export const fmtBytes = (n: number) => {
  const u = ['B', 'Ki', 'Mi', 'Gi', 'Ti']; let i = 0
  while (n >= 1024 && i < u.length - 1) { n /= 1024; i++ }
  return `${n.toFixed(n < 10 && i ? 1 : 0)}${u[i]}`
}
export const fmtCpu = (m: number) => (m >= 1000 ? `${(m / 1000).toFixed(1)}` : `${m}m`)

// Kubernetes quantity ("250m", "4", "16Gi", "512Mi") -> millicores for CPU, bytes for memory
export function parseQty(s: string | undefined, cpu: boolean) {
  if (!s) return 0
  const m = /^([\d.]+)([a-zA-Z]*)$/.exec(s)
  if (!m) return 0
  const n = parseFloat(m[1])
  const bin: Record<string, number> = { Ki: 1024, Mi: 1024 ** 2, Gi: 1024 ** 3, Ti: 1024 ** 4 }
  const dec: Record<string, number> = { k: 1e3, M: 1e6, G: 1e9, T: 1e12 }
  if (cpu) return m[2] === 'm' ? n : n * 1000
  return m[2] === 'm' ? n / 1000 : n * (bin[m[2]] ?? dec[m[2]] ?? 1)
}
