import { Contexts, Connect, Namespaces, WatchResource, StopWatch, ListPortForwards, StartContext, Notify, CheckUpdate } from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { P, t } from './prefs.svelte'

export type Kind = { ref: string; group: string; resource: string; kind: string; namespaced: boolean }
export type Col = { name: string; priority: number }
export type Row = { name: string; namespace: string; uid: string; cells: string[]; labels?: Record<string, string> }
export type Sel = { ref: string; ns: string; name: string; kind: string; resource: string; namespaced: boolean }
export type Forward = { id: string; cluster: string; namespace: string; target: string; pod: string; local: number; remote: number }
export type View = 'overview' | 'resource' | 'forwards' | 'helm' | 'topology' | 'fleet' | 'events' | 'storage' | 'unused' | 'rbac'
export type Fav = Sel & { cluster: string }
export type AlertItem = { cluster: string; kind: string; namespace: string; name: string; message: string; time: number }
type Toast = { id: number; msg: string; type: 'ok' | 'err' }
type Ask = { title: string; msg: string; danger: boolean; ok: string; resolve: (v: boolean) => void }

const ls = (k: string) => localStorage.getItem('pp.' + k) ?? ''

class Store {
  contexts = $state<string[]>([])
  cluster = $state('')
  version = $state('')
  kinds = $state<Kind[]>([])
  namespaces = $state<string[]>([])
  ns = $state(ls('ns'))
  view = $state<View>('overview')
  ref = $state('')
  columns = $state<Col[]>([])
  rows = $state<Row[]>([])
  filter = $state('')
  wide = $state(false)
  loading = $state(false)
  connecting = $state(false)
  error = $state('')
  selected = $state<Sel | null>(null)
  palette = $state(false)
  settings = $state(false)
  applyOpen = $state(false)
  forwards = $state<Forward[]>([])
  toasts = $state<Toast[]>([])
  asking = $state<Ask | null>(null)
  review = $state<{ before: string; after: string; resolve: (v: boolean) => void } | null>(null)
  checked = $state<Record<string, boolean>>({})
  visible = $state<Row[]>([])
  favs = $state<Fav[]>(JSON.parse(ls('favs') || '[]'))
  recent = $state<Fav[]>(JSON.parse(ls('recent') || '[]'))
  alerts = $state<AlertItem[]>([])
  unread = $state(0)
  compare = $state<Sel | null>(null)
  helmInstall = $state<{ release: string; ns: string; upgrade: boolean } | null>(null)
  update = $state<{ latest: string; url: string } | null>(null)
  private tid = 0

  get kind() { return this.kinds.find((k) => k.ref === this.ref) }
  get watchNs() { return this.kind?.namespaced ? this.ns : '' }

  async init() {
    EventsOn('table', (d: any) => {
      if (d.cluster !== this.cluster || d.ref !== this.ref || d.ns !== this.watchNs) return // stale
      this.loading = false
      this.error = d.error ?? ''
      if (d.table) { this.columns = d.table.columns ?? []; this.rows = d.table.rows ?? [] }
    })
    EventsOn('alert', (a: AlertItem) => {
      if (a.cluster !== this.cluster) return
      this.alerts = [a, ...this.alerts].slice(0, 50); this.unread++
      this.toast(`${a.kind} ${a.name}: ${a.message}`, 'err')
      if (P.notify) Notify('PodPilot · ' + a.cluster, `${a.kind} ${a.name}: ${a.message}`)
    })
    EventsOn('forwards', (f: Forward[]) => (this.forwards = f ?? []))
    this.forwards = (await ListPortForwards()) ?? []
    try {
      this.contexts = (await Contexts()) ?? []
    } catch (e) { this.toast(String(e), 'err') }
    if (P.updateCheck) CheckUpdate().then((u) => { if (u.newer) this.update = u }).catch(() => {})
    const asked = await StartContext() // set when opened with "New window"
    if (asked && this.contexts.includes(asked)) { await this.connect(asked); return }
    if (P.startView === 'fleet') { this.view = 'fleet'; return }
    const last = ls('cluster')
    const first = this.contexts.includes(last) ? last : this.contexts[0]
    if (first) await this.connect(first)
  }

  async connect(name: string) {
    StopWatch()
    this.cluster = name; this.connecting = true; this.error = ''
    this.kinds = []; this.namespaces = []; this.rows = []; this.selected = null; this.view = 'overview'; this.ref = ''; this.alerts = []; this.unread = 0
    localStorage.setItem('pp.cluster', name)
    try {
      const info = await Connect(name)
      if (this.cluster !== name) return
      this.kinds = info.kinds ?? []; this.version = info.version
      this.namespaces = (await Namespaces(name).catch(() => [])) ?? []
      if (this.ns && !this.namespaces.includes(this.ns)) this.ns = ''
    } catch (e) { this.error = String(e) }
    this.connecting = false
  }

  go(ref: string) {
    this.view = 'resource'; this.ref = ref; this.selected = null
    this.rows = []; this.columns = []; this.filter = ''; this.error = ''; this.loading = true; this.checked = {}
    WatchResource(this.cluster, ref, this.watchNs).catch((e) => { this.error = String(e); this.loading = false })
  }

  setNs(ns: string) {
    this.ns = ns; localStorage.setItem('pp.ns', ns)
    if (this.view === 'resource' && this.kind?.namespaced) this.go(this.ref)
  }

  show(v: Exclude<View, 'resource'>) { StopWatch(); this.view = v; this.selected = null; this.ref = '' }

  open(r: Row) {
    const k = this.kind!
    this.selected = { ref: k.ref, ns: r.namespace, name: r.name, kind: k.kind, resource: k.resource, namespaced: k.namespaced }
  }

  isFav(s: Sel) { return this.favs.some((f) => f.cluster === this.cluster && f.ref === s.ref && f.ns === s.ns && f.name === s.name) }
  toggleFav(s: Sel) {
    const same = (f: Fav) => f.cluster === this.cluster && f.ref === s.ref && f.ns === s.ns && f.name === s.name
    this.favs = this.favs.some(same) ? this.favs.filter((f) => !same(f)) : [...this.favs, { ...s, cluster: this.cluster }]
    localStorage.setItem('pp.favs', JSON.stringify(this.favs))
  }
  pushRecent(s: Sel) {
    const same = (f: Fav) => f.cluster === this.cluster && f.ref === s.ref && f.ns === s.ns && f.name === s.name
    this.recent = [{ ...s, cluster: this.cluster }, ...this.recent.filter((f) => !same(f))].slice(0, 15)
    localStorage.setItem('pp.recent', JSON.stringify(this.recent))
  }
  // jump to a saved object, switching cluster when needed
  async openFav(f: Fav) {
    if (f.cluster !== this.cluster) await this.connect(f.cluster)
    this.go(f.ref); this.selected = { ref: f.ref, ns: f.ns, name: f.name, kind: f.kind, resource: f.resource, namespaced: f.namespaced }
  }
  // open an object given by its Kubernetes ref (e.g. from a search hit)
  async openByRef(cluster: string, ref: string, ns: string, name: string) {
    if (cluster !== this.cluster) await this.connect(cluster)
    const k = this.kinds.find((x) => x.ref === ref)
    if (!k) return this.toast(t('Tipo {kind} non trovato nel cluster', { kind: ref }), 'err')
    this.go(ref); this.selected = { ref, ns: k.namespaced ? ns : '', name, kind: k.kind, resource: k.resource, namespaced: k.namespaced }
  }
  // open by lower-case kind as written in events ("pod/web-1")
  openByKind(kind: string, ns: string, name: string) {
    const k = this.kinds.find((x) => x.kind.toLowerCase() === kind)
    if (!k) return this.toast(t('Tipo {kind} non trovato nel cluster', { kind }), 'err')
    this.selected = { ref: k.ref, ns: k.namespaced ? ns : '', name, kind: k.kind, resource: k.resource, namespaced: k.namespaced }
  }

  async reloadContexts() { this.contexts = (await Contexts()) ?? [] }

  // open an object referenced by kind/apiVersion (e.g. an ownerReference)
  openRef(kind: string, apiVersion: string, ns: string, name: string) {
    const group = apiVersion.includes('/') ? apiVersion.split('/')[0] : ''
    const k = this.kinds.find((k) => k.kind === kind && k.group === group)
    if (!k) return this.toast(t('Tipo {kind} non trovato nel cluster', { kind }), 'err')
    this.selected = { ref: k.ref, ns: k.namespaced ? ns : '', name, kind: k.kind, resource: k.resource, namespaced: k.namespaced }
  }

  csv() {
    const cols = this.columns.map((c, i) => ({ ...c, i })).filter((c) => this.wide || c.priority === 0)
    const showNs = !!this.kind?.namespaced && this.ns === ''
    const q = (v: string) => `"${v.replace(/"/g, '""')}"`
    const head = [...(showNs ? ['Namespace'] : []), ...cols.map((c) => c.name)].map(q).join(',')
    return [head, ...this.visible.map((r) => [...(showNs ? [r.namespace] : []), ...cols.map((c) => r.cells[c.i] ?? '')].map(q).join(','))].join('\n')
  }

  toast(msg: string, type: 'ok' | 'err' = 'ok') {
    const id = ++this.tid
    this.toasts.push({ id, msg, type })
    setTimeout(() => (this.toasts = this.toasts.filter((t) => t.id !== id)), type === 'err' ? 7000 : 3000)
  }

  reviewDiff(before: string, after: string) {
    return new Promise<boolean>((resolve) => (this.review = { before, after, resolve }))
  }

  ask(title: string, msg: string, ok = 'Conferma', danger = false) {
    return new Promise<boolean>((resolve) => (this.asking = { title, msg, ok, danger, resolve }))
  }
}

export const S = new Store()
