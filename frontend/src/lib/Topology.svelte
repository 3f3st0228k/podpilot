<script lang="ts">
  import { onMount } from 'svelte'
  import { Topology } from '../../wailsjs/go/main/App'
  import { S } from './store.svelte'
  import { t } from './prefs.svelte'
  import { tone } from './util'
  import { buildView, layout, NH, type GNode, type GEdge } from './topolayout'
  import { Search, Maximize, Layers, Server, ChevronsUpDown } from '@lucide/svelte'

  let graph = $state<{ nodes: GNode[]; edges: GEdge[]; truncated: boolean } | null>(null)
  let err = $state(''), loading = $state(true)
  let showConfig = $state(false), showNodes = $state(false), expanded = $state(new Set<string>()), q = $state('')
  let hover = $state<string | null>(null)
  let tx = $state(0), ty = $state(0), k = $state(1), box: HTMLDivElement | undefined = $state(), fitted = false, drag: { x: number; y: number } | null = null

  async function load() {
    try { graph = await Topology(S.cluster, S.ns); err = '' } catch (e) { err = String(e) }
    loading = false
  }
  $effect(() => { S.ns; S.cluster; loading = true; fitted = false; load() })
  onMount(() => { const i = setInterval(load, 10000); return () => clearInterval(i) })

  const view = $derived(graph ? buildView(graph.nodes, graph.edges, { config: showConfig, nodes: showNodes, expanded, groupMin: 5 }) : { nodes: [], edges: [] })
  const lay = $derived(layout(view.nodes, view.edges))

  // highlighted path = everything upstream and downstream of the hovered node
  const path = $derived.by(() => {
    if (!hover) return null
    const seen = new Set([hover])
    for (const dir of ['down', 'up'] as const) {
      const todo = [hover]
      while (todo.length) {
        const id = todo.pop()!
        for (const e of view.edges) {
          const next = dir === 'down' ? (e.from === id ? e.to : null) : (e.to === id ? e.from : null)
          if (next && !seen.has(next)) { seen.add(next); todo.push(next) }
        }
      }
    }
    return seen
  })
  const needle = $derived(q.trim().toLowerCase())
  const matches = $derived(needle ? new Set(view.nodes.filter((n) => (n.name + ' ' + n.kind + ' ' + n.namespace).toLowerCase().includes(needle)).map((n) => n.id)) : null)
  const dim = (id: string) => (path ? !path.has(id) : matches ? !matches.has(id) : false)

  const curve = (a: { x: number; y: number; w: number; h: number }, b: { x: number; y: number; h: number }) => {
    const x1 = a.x + a.w, y1 = a.y + a.h / 2, x2 = b.x, y2 = b.y + b.h / 2
    const d = Math.max(40, (x2 - x1) / 2)
    return `M${x1} ${y1}C${x1 + d} ${y1} ${x2 - d} ${y2} ${x2} ${y2}`
  }
  const col = (s: string, kind: string) => (kind === 'pod' || kind === 'podgroup' || kind === 'node' || kind === 'pvc' || kind === 'job') ? ({ ok: 'var(--ok)', warn: 'var(--warn)', bad: 'var(--bad)', '': 'var(--faint)' }[tone(s)]) : s === 'ok' ? 'var(--ok)' : s === 'warn' ? 'var(--warn)' : s === 'bad' ? 'var(--bad)' : 'var(--faint)'
  const TAG: Record<string, string> = { ingress: 'ING', service: 'SVC', cronjob: 'CRON', job: 'JOB', deployment: 'DEP', statefulset: 'STS', daemonset: 'DS', replicaset: 'RS', pod: 'POD', podgroup: 'PODS', configmap: 'CM', secret: 'SEC', pvc: 'PVC', node: 'NODE' }
  const OPEN: Record<string, [string, string]> = {
    ingress: ['Ingress', 'networking.k8s.io/v1'], service: ['Service', 'v1'], cronjob: ['CronJob', 'batch/v1'], job: ['Job', 'batch/v1'],
    deployment: ['Deployment', 'apps/v1'], statefulset: ['StatefulSet', 'apps/v1'], daemonset: ['DaemonSet', 'apps/v1'], replicaset: ['ReplicaSet', 'apps/v1'],
    pod: ['Pod', 'v1'], configmap: ['ConfigMap', 'v1'], secret: ['Secret', 'v1'], pvc: ['PersistentVolumeClaim', 'v1'], node: ['Node', 'v1'],
  }
  const short = (s: string) => (s.length > 23 ? s.slice(0, 22) + '…' : s)

  function click(n: GNode) {
    if (n.kind === 'podgroup') { expanded = new Set([...expanded, n.gkey!]); return }
    const o = OPEN[n.kind]; if (o) S.openRef(o[0], o[1], n.namespace, n.name)
  }
  function fit() {
    if (!box) return
    const r = box.getBoundingClientRect()
    k = Math.min(1.2, Math.max(0.2, Math.min(r.width / lay.width, r.height / lay.height) * 0.96))
    tx = (r.width - lay.width * k) / 2; ty = 8
  }
  $effect(() => { if (graph && box && !fitted && lay.placed.size) { fitted = true; fit() } })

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
  const down = (e: PointerEvent) => { if ((e.target as Element).closest('.nd')) return; drag = { x: e.clientX - tx, y: e.clientY - ty }; (e.currentTarget as Element).setPointerCapture(e.pointerId) }
  const mv = (e: PointerEvent) => { if (drag) { tx = e.clientX - drag.x; ty = e.clientY - drag.y } }
  const up = () => (drag = null)
  // all group keys of the full (uncollapsed) graph, to expand everything at once
  function toggleGroups() {
    if (expanded.size) { expanded = new Set(); return }
    const full = buildView(graph?.nodes ?? [], graph?.edges ?? [], { config: showConfig, nodes: showNodes, expanded: new Set(), groupMin: 5 })
    expanded = new Set(full.nodes.filter((n) => n.kind === 'podgroup').map((n) => n.gkey!))
  }
  const stats = $derived({ n: view.nodes.length, e: view.edges.length, ns: lay.lanes.length })
</script>

<div class="tp">
  <div class="bar">
    <div class="search"><Search size={13} /><input placeholder={t('Cerca nella mappa')} bind:value={q} /></div>
    <button class="btn sm" class:primary={showConfig} onclick={() => (showConfig = !showConfig)}><Layers size={13} /> {t('Config e volumi')}</button>
    <button class="btn sm" class:primary={showNodes} onclick={() => (showNodes = !showNodes)}><Server size={13} /> {t('Nodi')}</button>
    <button class="btn sm" onclick={toggleGroups}><ChevronsUpDown size={13} /> {expanded.size ? t('Comprimi gruppi') : t('Espandi gruppi')}</button>
    <button class="btn sm" onclick={fit}><Maximize size={13} /> {t('Adatta')}</button>
    <span class="grow"></span>
    <span class="faint mono">{t('{ns} namespace · {n} elementi · {e} legami', { ns: stats.ns, n: stats.n, e: stats.e })}</span>
  </div>

  <div class="legend faint">
    <span><i class="l solid"></i>{t('possiede')}</span><span><i class="l acc"></i>{t('seleziona / instrada')}</span><span><i class="l dot"></i>{t('monta / gira su')}</span><span><i class="l dash"></i>{t('tra namespace')}</span>
  </div>

  {#if err}<div class="msg bad">{err}</div>{/if}
  {#if graph?.truncated}<div class="msg warn">{t('Cluster molto grande: mostrati solo i primi 1500 pod. Scegli un namespace per la mappa completa.')}</div>{/if}

  <div class="cv" bind:this={box} role="application" onpointerdown={down} onpointermove={mv} onpointerup={up}>
    {#if loading}<div class="msg dim">{t('Costruisco la mappa…')}</div>
    {:else if !view.nodes.length && !err}<div class="msg dim">{t('Nessuna risorsa da mostrare in questo namespace.')}</div>{/if}
    <svg width="100%" height="100%">
      <g transform="translate({tx} {ty}) scale({k})">
        {#each lay.lanes as l}
          <rect x="8" y={l.y} width={lay.width - 16} height={l.h} class="lane" rx="4" />
          <text x="18" y={l.y + 19} class="lt">{l.ns || 'cluster'}</text>
        {/each}
        {#each view.edges as e}
          {@const a = lay.placed.get(e.from)}{@const b = lay.placed.get(e.to)}
          {#if a && b}<path d={curve(a, b)} class="e {e.type}" class:dim={path ? !(path.has(e.from) && path.has(e.to)) : !!matches} class:hot={!!path && path.has(e.from) && path.has(e.to)} />{/if}
        {/each}
        {#each [...lay.placed.values()] as n (n.id)}
          <g class="nd" class:dim={dim(n.id)} transform="translate({n.x} {n.y})" role="button" tabindex="0"
            onmouseenter={() => (hover = n.id)} onmouseleave={() => (hover = null)} onclick={() => click(n)} onkeydown={(e) => e.key === 'Enter' && click(n)}>
            <rect width={n.w} height={NH} rx="3" class="nb" class:grp={n.kind === 'podgroup'} />
            <rect width="3" height={NH} rx="1.5" fill={col(n.status, n.kind)} />
            <text x="11" y="18" class="tg">{TAG[n.kind] ?? n.kind}</text>
            <text x={n.kind === 'podgroup' || n.kind === 'cronjob' ? 48 : 40} y="18" class="nm">{short(n.name)}</text>
            <title>{n.kind}/{n.name}{n.namespace ? ' · ' + n.namespace : ''}{n.status ? ' · ' + n.status : ''}</title>
          </g>
        {/each}
      </g>
    </svg>
  </div>
</div>

<style>
  .tp { flex: 1; min-height: 0; display: flex; flex-direction: column; }
  .bar { display: flex; align-items: center; gap: 8px; padding: 8px 14px; border-bottom: 1px solid var(--line); flex-wrap: wrap; }
  .grow { flex: 1; }
  .search { display: flex; align-items: center; gap: 6px; background: var(--s2); border: 1px solid var(--line2); border-radius: var(--r); padding: 0 8px; color: var(--faint); }
  .search input { border: 0; background: none; padding: 4px 2px; width: 180px; }
  .legend { display: flex; gap: 18px; padding: 6px 14px; font-size: 11.5px; border-bottom: 1px solid var(--line); }
  .legend span { display: flex; align-items: center; gap: 6px; }
  .l { display: inline-block; width: 22px; height: 0; border-top: 2px solid var(--faint); }
  .l.acc { border-color: var(--accent); } .l.dot { border-top-style: dotted; } .l.dash { border-top-style: dashed; border-color: var(--warn); }
  .msg { padding: 8px 14px; } .msg.bad { color: var(--bad); } .msg.warn { color: var(--warn); }
  .cv { flex: 1; min-height: 0; position: relative; overflow: hidden; cursor: grab; touch-action: none; background-image: radial-gradient(var(--line) 1px, transparent 1px); background-size: 22px 22px; }
  .cv:active { cursor: grabbing; }
  .cv .msg { position: absolute; inset: 0; display: grid; place-items: center; }
  .lane { fill: color-mix(in srgb, var(--s1) 70%, transparent); stroke: var(--line2); stroke-width: 1; }
  .lt { fill: var(--dim); font-size: 12px; font-weight: 600; }
  .e { fill: none; stroke: var(--faint); stroke-width: 1.2; opacity: .55; }
  .e.selects, .e.routes { stroke: var(--accent); opacity: .7; } .e.routes { stroke-width: 1.8; }
  .e.mounts, .e.runs-on { stroke-dasharray: 2 4; opacity: .4; } .e.external { stroke: var(--warn); stroke-dasharray: 6 4; opacity: .9; stroke-width: 1.6; }
  .e.dim, .nd.dim { opacity: .1; } .e.hot { opacity: 1; stroke-width: 2.2; }
  .nd { cursor: pointer; } .nb { fill: var(--s2); stroke: var(--line2); } .nd:hover .nb { stroke: var(--accent); } .nb.grp { fill: var(--s3); stroke-dasharray: 3 2; }
  .tg { fill: var(--faint); font-size: 9px; font-weight: 600; font-family: var(--mono); letter-spacing: .03em; }
  .nm { fill: var(--text); font-size: 11.5px; font-family: var(--mono); }
</style>
