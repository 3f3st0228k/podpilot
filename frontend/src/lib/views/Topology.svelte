<script lang="ts">
  import { onMount } from 'svelte'
  import { Topology } from '../../../wailsjs/go/app/App'
  import { S } from '../core/store.svelte'
  import { t } from '../core/prefs.svelte'
  import { tone } from '../core/util'
  import { buildView, layout, isProblem, NH, type GNode, type GEdge } from '../core/topolayout'
  import { Search, Maximize, ChevronsUpDown, TriangleAlert, X, ArrowRight, ExternalLink, Crosshair } from '@lucide/svelte'

  type Graph = { nodes: GNode[]; edges: GEdge[]; truncated: boolean }
  let graph = $state<Graph | null>(null)
  let err = $state(''), loading = $state(true)
  // volumes, accounts, policies and nodes start hidden: the first view is the traffic path
  let hidden = $state(new Set<string>(['configmap', 'secret', 'pvc', 'pv', 'serviceaccount', 'netpol', 'node']))
  let problems = $state(false), expanded = $state(new Set<string>()), q = $state('')
  let hover = $state<string | null>(null), sel = $state<string | null>(null)
  let tx = $state(0), ty = $state(0), k = $state(1), box: HTMLDivElement | undefined = $state()
  let fitted = false, drag: { x: number; y: number; moved: boolean } | null = null, seq = 0

  async function load(first = false) {
    const my = ++seq, c = S.cluster, ns = S.ns
    try {
      const g = await Topology(c, ns)
      if (my !== seq) return // a newer request (other namespace/cluster) already took over
      graph = g as Graph; err = ''
    } catch (e) { if (my === seq) err = String(e) }
    if (my === seq) loading = false
    void first
  }
  $effect(() => { S.ns; S.cluster; graph = null; sel = null; expanded = new Set(); loading = true; fitted = false; load(true) })
  onMount(() => { const i = setInterval(load, 10000); return () => clearInterval(i) })

  const view = $derived(graph ? buildView(graph.nodes, graph.edges, { hidden, problems, expanded, groupMin: 5 }) : { nodes: [] as GNode[], edges: [] as GEdge[] })
  const lay = $derived(layout(view.nodes, view.edges))
  const byId = $derived(new Map(view.nodes.map((n) => [n.id, n])))
  const down = $derived.by(() => { const m = new Map<string, GEdge[]>(); for (const e of view.edges) m.set(e.from, [...(m.get(e.from) ?? []), e]); return m })
  const up = $derived.by(() => { const m = new Map<string, GEdge[]>(); for (const e of view.edges) m.set(e.to, [...(m.get(e.to) ?? []), e]); return m })
  const focusId = $derived(hover ?? sel)

  // highlighted path = everything upstream and downstream of the hovered (or selected) node
  const path = $derived.by(() => {
    const f = focusId
    if (!f || !byId.has(f)) return null
    const seen = new Set([f])
    for (const dir of [down, up]) {
      const todo = [f]
      for (let id = todo.pop(); id; id = todo.pop()) for (const e of dir.get(id) ?? []) {
        const next = dir === down ? e.to : e.from
        if (!seen.has(next)) { seen.add(next); todo.push(next) }
      }
    }
    return seen
  })
  const needle = $derived(q.trim().toLowerCase())
  const matches = $derived(needle ? new Set(view.nodes.filter((n) => (n.name + ' ' + n.kind + ' ' + n.namespace + ' ' + (n.detail ?? '') + ' ' + n.status).toLowerCase().includes(needle)).map((n) => n.id)) : null)
  const dim = (id: string) => (path ? !path.has(id) : matches ? !matches.has(id) : false)

  const kinds = $derived.by(() => {
    const m = new Map<string, number>()
    for (const n of graph?.nodes ?? []) m.set(n.kind, (m.get(n.kind) ?? 0) + 1)
    return [...m].sort((a, b) => (TAG[a[0]] ?? a[0]).localeCompare(TAG[b[0]] ?? b[0]))
  })
  const nProblems = $derived((graph?.nodes ?? []).filter((n) => !hidden.has(n.kind) && isProblem(n)).length)
  const toggleKind = (kd: string) => { const h = new Set(hidden); h.has(kd) ? h.delete(kd) : h.add(kd); hidden = h; fitted = false }

  const curve = (a: { x: number; y: number; w: number; h: number }, b: { x: number; y: number; h: number }) => {
    const x1 = a.x + a.w, y1 = a.y + a.h / 2, x2 = b.x, y2 = b.y + b.h / 2
    const d = Math.max(40, Math.abs(x2 - x1) / 2)
    return `M${x1} ${y1}C${x1 + d} ${y1} ${x2 - d} ${y2} ${x2} ${y2}`
  }
  const color = (s: string) => ({ ok: 'var(--ok)', warn: 'var(--warn)', bad: 'var(--bad)', '': 'var(--faint)' }[tone(s)])
  const TAG: Record<string, string> = { ingress: 'ING', service: 'SVC', cronjob: 'CRON', job: 'JOB', deployment: 'DEP', statefulset: 'STS', daemonset: 'DS', replicaset: 'RS', pod: 'POD', podgroup: 'PODS', configmap: 'CM', secret: 'SEC', pvc: 'PVC', pv: 'PV', node: 'NODE', hpa: 'HPA', netpol: 'NP', serviceaccount: 'SA', owner: 'OWN' }
  const LABEL: Record<string, string> = { ingress: 'Ingress', service: 'Service', cronjob: 'CronJob', job: 'Job', deployment: 'Deployment', statefulset: 'StatefulSet', daemonset: 'DaemonSet', replicaset: 'ReplicaSet', pod: 'Pod', podgroup: 'Pod', configmap: 'ConfigMap', secret: 'Secret', pvc: 'PersistentVolumeClaim', pv: 'PersistentVolume', node: 'Node', hpa: 'HorizontalPodAutoscaler', netpol: 'NetworkPolicy', serviceaccount: 'ServiceAccount', owner: 'Altro controller' }
  const API: Record<string, string> = { ingress: 'networking.k8s.io/v1', cronjob: 'batch/v1', job: 'batch/v1', deployment: 'apps/v1', statefulset: 'apps/v1', daemonset: 'apps/v1', replicaset: 'apps/v1', hpa: 'autoscaling/v2', netpol: 'networking.k8s.io/v1' }
  const REL: Record<string, string> = { owns: 'possiede', selects: 'seleziona', routes: 'instrada a', mounts: 'monta', 'runs-on': 'gira su', external: 'punta a', scales: 'scala', policy: 'si applica a', binds: 'usa il volume', uses: 'usa' }
  const short = (s: string) => (s.length > 23 ? s.slice(0, 22) + '…' : s)
  const tag = (n: GNode) => (n.kind === 'owner' ? (n.detail ?? 'OWN').slice(0, 5).toUpperCase() : TAG[n.kind] ?? n.kind)
  const nameX = (n: GNode) => 14 + Math.min(5, tag(n).length) * 6.4

  const canOpen = (n: GNode) => n.kind !== 'podgroup' && !(n.kind === 'owner') && n.status !== 'Missing'
  function openNode(n: GNode) {
    if (n.kind === 'podgroup') { expanded = new Set([...expanded, n.gkey!]); return }
    if (!canOpen(n)) return
    S.openRef(LABEL[n.kind] ?? n.kind, API[n.kind] ?? 'v1', n.namespace, n.name)
  }
  function pick(n: GNode) {
    if (n.kind === 'podgroup') return openNode(n)
    sel = sel === n.id ? null : n.id
  }
  function fit() {
    if (!box) return
    const r = box.getBoundingClientRect()
    k = Math.min(1.2, Math.max(0.2, Math.min(r.width / lay.width, r.height / lay.height) * 0.96))
    tx = (r.width - lay.width * k) / 2; ty = 8
  }
  function center(id: string) {
    const n = lay.placed.get(id); if (!n || !box) return
    const r = box.getBoundingClientRect()
    tx = r.width / 2 - (n.x + n.w / 2) * k; ty = r.height / 2 - (n.y + n.h / 2) * k
  }
  // read lay first: a short-circuit would stop tracking it after the first fit and later re-fits would never run
  $effect(() => { const n = lay.placed.size; if (graph && box && !fitted && n) { fitted = true; fit() } })
  // the selected node disappears (filter, refresh): close the panel
  $effect(() => { if (sel && graph && !byId.has(sel) && !loading) sel = null })

  // wheel needs { passive: false } to preventDefault, which Svelte's onwheel does not give
  $effect(() => {
    const el = box; if (!el) return
    const h = (e: WheelEvent) => {
      e.preventDefault()
      const r = el.getBoundingClientRect(), f = e.deltaY < 0 ? 1.12 : 1 / 1.12, nk = Math.min(2.5, Math.max(0.15, k * f))
      const px = e.clientX - r.left, py = e.clientY - r.top
      tx = px - (px - tx) * (nk / k); ty = py - (py - ty) * (nk / k); k = nk
    }
    el.addEventListener('wheel', h, { passive: false })
    return () => el.removeEventListener('wheel', h)
  })
  const pdown = (e: PointerEvent) => { if ((e.target as Element).closest('.nd')) return; drag = { x: e.clientX - tx, y: e.clientY - ty, moved: false }; (e.currentTarget as Element).setPointerCapture(e.pointerId) }
  const pmove = (e: PointerEvent) => { if (drag) { tx = e.clientX - drag.x; ty = e.clientY - drag.y; drag.moved = true } }
  const pup = () => { if (drag && !drag.moved) sel = null; drag = null } // a click on the background clears the selection
  function toggleGroups() {
    fitted = false
    if (expanded.size) { expanded = new Set(); return }
    const full = buildView(graph?.nodes ?? [], graph?.edges ?? [], { hidden, problems, expanded: new Set(), groupMin: 5 })
    expanded = new Set(full.nodes.filter((n) => n.kind === 'podgroup').map((n) => n.gkey!))
  }
  function key(e: KeyboardEvent) { if (e.key === 'Escape' && sel) { sel = null; e.stopPropagation() } }

  const cur = $derived(sel ? byId.get(sel) ?? null : null)
  const links = $derived.by(() => {
    if (!cur) return { out: [] as [string, GNode][], inn: [] as [string, GNode][] }
    const pair = (e: GEdge, id: string) => [e.type, byId.get(id)!] as [string, GNode]
    return { out: (down.get(cur.id) ?? []).filter((e) => byId.has(e.to)).map((e) => pair(e, e.to)), inn: (up.get(cur.id) ?? []).filter((e) => byId.has(e.from)).map((e) => pair(e, e.from)) }
  })
  const stats = $derived({ n: view.nodes.length, e: view.edges.length, ns: lay.lanes.length })
</script>

<svelte:window onkeydown={key} />

<div class="tp">
  <div class="bar">
    <div class="search"><Search size={13} /><input placeholder={t('Cerca nella mappa')} bind:value={q} />
      {#if q}<button class="icon-btn" style="width:20px;height:20px" onclick={() => (q = '')}><X size={12} /></button>{/if}</div>
    <button class="btn sm" class:primary={problems} onclick={() => { problems = !problems; fitted = false }} disabled={!nProblems && !problems}>
      <TriangleAlert size={13} /> {t('Solo problemi')}{nProblems ? ' · ' + nProblems : ''}</button>
    <button class="btn sm" onclick={toggleGroups}><ChevronsUpDown size={13} /> {expanded.size ? t('Comprimi gruppi') : t('Espandi gruppi')}</button>
    <button class="btn sm" onclick={fit}><Maximize size={13} /> {t('Adatta')}</button>
    <span class="grow"></span>
    <span class="faint mono">{t('{ns} namespace · {n} elementi · {e} legami', { ns: stats.ns, n: stats.n, e: stats.e })}</span>
  </div>

  <div class="kinds" role="group" aria-label={t('Tipi di risorsa')}>
    {#each kinds as [kd, n]}
      <button class="kc" class:off={hidden.has(kd)} onclick={() => toggleKind(kd)} title={hidden.has(kd) ? t('Mostra') : t('Nascondi')}>
        <b>{TAG[kd] ?? kd}</b> {LABEL[kd] ?? kd} <span class="faint">{n}</span></button>
    {/each}
  </div>

  <div class="legend faint">
    <span><i class="l solid"></i>{t('possiede')}</span><span><i class="l acc"></i>{t('seleziona / instrada')}</span><span><i class="l dot"></i>{t('monta / usa / gira su')}</span>
    <span><i class="l scale"></i>{t('scala / policy')}</span><span><i class="l dash"></i>{t('tra namespace')}</span><span><i class="l miss"></i>{t('riferimento mancante')}</span>
  </div>

  {#if err}<div class="msg bad">{err}</div>{/if}
  {#if graph?.truncated}<div class="msg warn">{t('Cluster molto grande: mostrati solo i primi 1500 pod. Scegli un namespace per la mappa completa.')}</div>{/if}

  <div class="body">
    <div class="cv" bind:this={box} role="application" onpointerdown={pdown} onpointermove={pmove} onpointerup={pup}>
      {#if loading}<div class="msg dim">{t('Costruisco la mappa…')}</div>
      {:else if !view.nodes.length && !err}<div class="msg dim">{problems ? t('Nessun problema trovato: tutto a posto.') : t('Nessuna risorsa da mostrare in questo namespace.')}</div>{/if}
      <svg width="100%" height="100%">
        <defs><marker id="ah" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 0 8 4 0 8z" class="ar" /></marker></defs>
        <g transform="translate({tx} {ty}) scale({k})">
          {#each lay.lanes as l}
            <rect x="8" y={l.y} width={lay.width - 16} height={l.h} class="lane" rx="4" />
            <text x="18" y={l.y + 19} class="lt">{l.ns || 'cluster'}</text>
          {/each}
          {#each view.edges as e (e.from + '|' + e.to + '|' + e.type)}
            {@const a = lay.placed.get(e.from)}{@const b = lay.placed.get(e.to)}
            {#if a && b}<path d={curve(a, b)} class="e {e.type}" marker-end="url(#ah)" class:dim={path ? !(path.has(e.from) && path.has(e.to)) : !!matches} class:hot={!!path && path.has(e.from) && path.has(e.to)} />{/if}
          {/each}
          {#each [...lay.placed.values()] as n (n.id)}
            <g class="nd" class:dim={dim(n.id)} class:sel={sel === n.id} class:miss={n.status === 'Missing'} transform="translate({n.x} {n.y})" role="button" tabindex="0"
              onmouseenter={() => (hover = n.id)} onmouseleave={() => (hover = null)} onclick={() => pick(n)} ondblclick={() => openNode(n)}
              onkeydown={(e) => { if (e.key === 'Enter') pick(n); else if (e.key === ' ') { e.preventDefault(); openNode(n) } }}>
              <rect width={n.w} height={NH} rx="3" class="nb" class:grp={n.kind === 'podgroup'} />
              <rect width="3" height={NH} rx="1.5" fill={color(n.status)} />
              <text x="11" y="18" class="tg">{tag(n)}</text>
              <text x={nameX(n)} y="18" class="nm">{short(n.name)}</text>
              {#if n.issue || tone(n.status) === 'bad'}<circle cx={n.w - 10} cy={NH / 2} r="4.5" class="bang bad" />
              {:else if tone(n.status) === 'warn'}<circle cx={n.w - 10} cy={NH / 2} r="4.5" class="bang warn" />{/if}
              <title>{LABEL[n.kind] ?? n.kind}/{n.name}{n.namespace ? ' · ' + n.namespace : ''}{n.status ? ' · ' + n.status : ''}{n.issue ? '\n⚠ ' + n.issue : ''}{n.detail ? '\n' + n.detail : ''}</title>
            </g>
          {/each}
        </g>
      </svg>
    </div>

    {#if cur}
      <aside class="side">
        <div class="sh">
          <span class="kt">{LABEL[cur.kind] ?? cur.detail ?? cur.kind}</span>
          <button class="icon-btn" title="Esc" onclick={() => (sel = null)}><X size={15} /></button>
        </div>
        <h3 class="mono">{cur.name}</h3>
        <div class="meta faint">{cur.namespace || t('a livello di cluster')}</div>
        {#if cur.status}<div class="row"><span class="pill {tone(cur.status)}">{cur.status}</span></div>{/if}
        {#if cur.issue}<div class="issue"><TriangleAlert size={14} /> {cur.issue}</div>{/if}
        {#if cur.detail && cur.kind !== 'owner'}<div class="detail">{cur.detail}</div>{/if}
        <div class="acts">
          {#if canOpen(cur)}<button class="btn sm primary" onclick={() => openNode(cur)}><ExternalLink size={13} /> {t('Apri dettaglio')}</button>{/if}
          <button class="btn sm" onclick={() => center(cur.id)}><Crosshair size={13} /> {t('Centra')}</button>
        </div>
        {#each [[t('Da cui dipende'), links.inn], [t('Collegato a'), links.out]] as [title, list] (title as string)}
          {#if (list as [string, GNode][]).length}
            <h4>{title}</h4>
            {#each (list as [string, GNode][]).slice(0, 40) as [rel, n]}
              <button class="lk" onclick={() => { sel = n.id; center(n.id) }}>
                <i style:background={color(n.status)}></i><span class="faint rel">{t(REL[rel] ?? rel)}</span><span class="mono nn">{n.name}</span><ArrowRight size={12} />
              </button>
            {/each}
            {#if (list as [string, GNode][]).length > 40}<div class="faint more">+{(list as [string, GNode][]).length - 40}</div>{/if}
          {/if}
        {/each}
      </aside>
    {/if}
  </div>
</div>

<style>
  .tp { flex: 1; min-height: 0; display: flex; flex-direction: column; }
  .bar { display: flex; align-items: center; gap: 8px; padding: 8px 14px; border-bottom: 1px solid var(--line); flex-wrap: wrap; }
  .grow { flex: 1; }
  .search { display: flex; align-items: center; gap: 6px; background: var(--s2); border: 1px solid var(--line2); border-radius: var(--r); padding: 0 8px; color: var(--faint); }
  .search:focus-within { border-color: var(--accent); }
  .search input { border: 0; background: none; padding: 4px 2px; width: 180px; }
  .kinds { display: flex; flex-wrap: wrap; gap: 4px 6px; padding: 6px 14px; border-bottom: 1px solid var(--line); }
  .kc { background: var(--s2); border: 1px solid var(--line2); border-radius: 3px; padding: 1px 8px; font-size: 11.5px; color: var(--dim); display: inline-flex; gap: 6px; align-items: baseline; }
  .kc b { font: 600 9.5px var(--mono); color: var(--accent); } .kc:hover { color: var(--text); }
  .kc.off { opacity: .45; text-decoration: line-through; } .kc.off b { color: var(--faint); }
  .legend { display: flex; flex-wrap: wrap; gap: 6px 18px; padding: 6px 14px; font-size: 11.5px; border-bottom: 1px solid var(--line); }
  .legend span { display: flex; align-items: center; gap: 6px; }
  .l { display: inline-block; width: 22px; height: 0; border-top: 2px solid var(--faint); }
  .l.acc { border-color: var(--accent); } .l.dot { border-top-style: dotted; } .l.dash { border-top-style: dashed; border-color: var(--warn); }
  .l.scale { border-color: var(--route); } .l.miss { border-top-style: dashed; border-color: var(--bad); }
  .msg { padding: 8px 14px; } .msg.bad { color: var(--bad); } .msg.warn { color: var(--warn); }
  .body { flex: 1; min-height: 0; display: flex; }
  .cv { flex: 1; min-width: 0; position: relative; overflow: hidden; cursor: grab; touch-action: none; background-image: radial-gradient(var(--line) 1px, transparent 1px); background-size: 22px 22px; }
  .cv:active { cursor: grabbing; }
  .cv .msg { position: absolute; inset: 0; display: grid; place-items: center; pointer-events: none; }
  .lane { fill: color-mix(in srgb, var(--s1) 70%, transparent); stroke: var(--line2); stroke-width: 1; }
  .lt { fill: var(--dim); font-size: 12px; font-weight: 600; }
  .e { fill: none; stroke: var(--faint); stroke-width: 1.2; opacity: .55; }
  .ar { fill: var(--faint); }
  .e.selects, .e.routes { stroke: var(--accent); opacity: .7; } .e.routes { stroke-width: 1.8; }
  .e.mounts, .e.runs-on, .e.uses, .e.binds { stroke-dasharray: 2 4; opacity: .4; }
  .e.scales, .e.policy { stroke: var(--route); opacity: .7; stroke-dasharray: 5 3; }
  .e.external { stroke: var(--warn); stroke-dasharray: 6 4; opacity: .9; stroke-width: 1.6; }
  .e.dim, .nd.dim { opacity: .1; } .e.hot { opacity: 1; stroke-width: 2.2; }
  .nd { cursor: pointer; } .nb { fill: var(--s2); stroke: var(--line2); } .nd:hover .nb { stroke: var(--accent); } .nb.grp { fill: var(--s3); stroke-dasharray: 3 2; }
  .nd.sel .nb { stroke: var(--accent); stroke-width: 2; fill: color-mix(in srgb, var(--accent) 14%, var(--s2)); }
  .nd.miss .nb { stroke: var(--bad); stroke-dasharray: 4 3; fill: color-mix(in srgb, var(--bad) 8%, var(--s2)); }
  .nd:focus-visible .nb { stroke: var(--accent); stroke-width: 2; } .nd:focus { outline: none; }
  .tg { fill: var(--faint); font-size: 9px; font-weight: 600; font-family: var(--mono); }
  .nm { fill: var(--text); font-size: 11.5px; font-family: var(--mono); }
  .bang.bad { fill: var(--bad); } .bang.warn { fill: var(--warn); }
  .side { width: 320px; flex: none; border-left: 1px solid var(--line2); background: var(--s1); overflow: auto; padding: 12px 16px 20px; display: flex; flex-direction: column; gap: 8px; }
  .sh { display: flex; align-items: center; justify-content: space-between; }
  .kt { font-size: 11.5px; color: var(--accent); }
  h3 { margin: 0; font-size: 14px; font-weight: 600; word-break: break-all; }
  h4 { margin: 12px 0 2px; font-size: 11.5px; font-weight: 500; color: var(--faint); }
  .meta { margin-top: -4px; }
  .issue { display: flex; gap: 6px; align-items: flex-start; color: var(--bad); line-height: 1.4; }
  .detail { color: var(--dim); line-height: 1.5; word-break: break-word; }
  .acts { display: flex; gap: 6px; margin: 4px 0; }
  .lk { display: grid; grid-template-columns: 8px auto minmax(0, 1fr) 12px; gap: 8px; align-items: center; width: 100%; background: none; border: 0; border-top: 1px solid var(--line); padding: 6px 0; text-align: left; }
  .lk:hover .nn { color: var(--accent); } .lk i { width: 6px; height: 6px; border-radius: 2px; }
  .nn { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; } .rel { font-size: 11.5px; }
  .more { padding: 4px 0; }
</style>
