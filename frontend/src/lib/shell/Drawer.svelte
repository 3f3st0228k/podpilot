<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { untrack } from 'svelte'
  import { S } from '../core/store.svelte'
  import Info from '../resource/Info.svelte'
  import Yaml from '../resource/Yaml.svelte'
  import Logs from '../resource/Logs.svelte'
  import Terminal from '../resource/Terminal.svelte'
  import Events from '../resource/Events.svelte'
  import PodList from '../resource/PodList.svelte'
  import Revisions from '../resource/Revisions.svelte'
  import WorkloadShell from '../resource/WorkloadShell.svelte'
  import Diagnose from '../resource/Diagnose.svelte'
  import MetricsTab from '../views/Metrics.svelte'
  import { GetObject, UpdateObject, DeleteObject, Scale, RolloutRestart, Cordon, DrainNode, StartPortForward, SaveForward, DiffPreview, CronJobSelector } from '../../../wailsjs/go/app/App'
  import { X, Trash2, RotateCw, Scaling, Cable, Ban, CircleCheck, Maximize2, Minimize2, Copy, ArrowDownToLine, Star, GitCompare } from '@lucide/svelte'

  const sel = $derived(S.selected!)
  let obj = $state<{ yaml: string; json: string } | null>(null)
  let o = $derived(obj ? JSON.parse(obj.json) : null)
  let tab = $state('info'), err = $state(''), wide = $state(false), gen = $state(0)
  let pop = $state<'' | 'scale' | 'fwd'>(''), replicas = $state(1), lport = $state(''), rport = $state(''), keep = $state(false)

  const r = $derived(sel.resource)
  const canScale = $derived(['deployments', 'statefulsets', 'replicasets'].includes(r))
  const canRestart = $derived(['deployments', 'statefulsets', 'daemonsets'].includes(r))
  const canFwd = $derived(['pods', 'services'].includes(r))
  // label selector of workloads/services -> their pods
  const selector = $derived.by(() => {
    if (!o) return ''
    const l = r === 'services' ? o.spec?.selector : ['deployments', 'statefulsets', 'daemonsets', 'replicasets', 'jobs'].includes(r) ? o.spec?.selector?.matchLabels : null
    return l ? Object.entries(l).map(([k, v]) => `${k}=${v}`).join(',') : ''
  })
  let cronSel = $state(''), cronErr = $state('')
  const logSel = $derived(r === 'pods' ? '' : r === 'cronjobs' ? cronSel : selector)
  $effect(() => {
    if (r !== 'cronjobs') return
    const { ns, name } = sel
    cronSel = ''; cronErr = ''
    CronJobSelector(S.cluster, ns, name).then((x) => (cronSel = x)).catch((e) => (cronErr = String(e)))
  })
  const tabs = $derived([
    ['info', 'Overview'],
    ...(selector ? [['pods', 'Pod']] : []),
    ...(r === 'deployments' ? [['revisions', 'Revisioni']] : []),
    ...(r === 'pods' || r === 'cronjobs' || (selector && r !== 'services') ? [['logs', 'Logs']] : []),
    ...(r === 'pods' || (selector && r !== 'services') ? [['shell', 'Shell']] : []),
    ...(r === 'pods' || r === 'nodes' ? [['metrics', 'Metriche']] : []),
    ...(r === 'pods' || (selector && r !== 'services') ? [['diagnose', 'Diagnosi']] : []),
    ['yaml', 'YAML'], ['events', 'Eventi'],
  ])

  async function load() {
    err = ''
    try {
      obj = await GetObject(S.cluster, sel.ref, sel.ns, sel.name); gen++
      replicas = JSON.parse(obj!.json).spec?.replicas ?? 1
    } catch (e) { err = String(e); obj = null }
  }
  // reload whenever another object is picked. untrack: the effect must depend on the selection only,
  // otherwise writing obj/tab re-triggers it in a loop.
  $effect(() => {
    sel.ref; sel.ns; sel.name
    untrack(() => { obj = null; pop = ''; load(); if (!tabs.some(([k]) => k === tab)) tab = 'info' })
  })
  // live refresh of the overview whenever the table updates
  $effect(() => {
    S.rows
    untrack(() => {
      if (tab !== 'info' || !obj) return
      const n = sel.name
      GetObject(S.cluster, sel.ref, sel.ns, n).then((x) => { if (sel.name === n) obj = x }).catch(() => {})
    })
  })

  async function run(label: string, f: () => Promise<unknown>) {
    try { await f(); S.toast(label); load() } catch (e) { S.toast(String(e), 'err') }
  }
  async function del() {
    if (!(await S.ask(t('Eliminare {kind}?', { kind: sel.kind }), t('{name} verrà eliminato da {cluster}.', { name: (sel.ns ? sel.ns + '/' : '') + sel.name, cluster: S.cluster }), t('Elimina'), true))) return
    try { await DeleteObject(S.cluster, sel.ref, sel.ns, sel.name); S.toast(t('{name} eliminato', { name: sel.name })); S.selected = null } catch (e) { S.toast(String(e), 'err') }
  }
  // review the server-side dry-run diff before really saving
  async function saveYaml(text: string) {
    try {
      const d = await DiffPreview(S.cluster, sel.ref, sel.ns, text)
      if (!(await S.reviewDiff(d.before, d.after))) throw new Error('annullato')
      await UpdateObject(S.cluster, sel.ref, sel.ns, text); S.toast(t('Salvato')); await load()
    } catch (e) { if (String(e) !== 'Error: annullato') S.toast(String(e), 'err'); throw e }
  }
  async function drain() {
    if (!(await S.ask(t('Drain di {name}?', { name: sel.name }), t('Il nodo va in cordon e i pod vengono evacuati rispettando i PodDisruptionBudget (DaemonSet e static pod esclusi).'), 'Drain', true))) return
    try { const n = await DrainNode(S.cluster, sel.name); S.toast(t('{n} pod evacuati', { n })) } catch (e) { S.toast(String(e), 'err') }
    load()
  }
  function openFwd() {
    pop = pop === 'fwd' ? '' : 'fwd'
    const ports = r === 'pods' ? (o?.spec?.containers ?? []).flatMap((c: any) => c.ports ?? []).map((p: any) => p.containerPort) : (o?.spec?.ports ?? []).map((p: any) => p.port)
    rport = String(ports[0] ?? ''); lport = ''
  }
  async function fwd() {
    try {
      const f = await StartPortForward(S.cluster, sel.ns, r, sel.name, +lport || 0, +rport)
      if (keep) await SaveForward(S.cluster, sel.ns, r, sel.name, f.local, +rport)
      S.toast(`localhost:${f.local} → ${f.target}:${f.remote}`); pop = ''
    } catch (e) { S.toast(String(e), 'err') }
  }
</script>

<div class="drawer" class:wide>
  <div class="head">
    <div class="ttl">
      <span class="kind">{sel.kind}</span>
      <b title={sel.name}>{sel.name}</b>
      {#if sel.ns}<span class="faint">· {sel.ns}</span>{/if}
    </div>
    <span style="flex:1"></span>
    {#if canScale}<button class="btn sm" onclick={() => (pop = pop === 'scale' ? '' : 'scale')}><Scaling size={13} /> {t('Scala')}</button>{/if}
    {#if canRestart}<button class="btn sm" onclick={() => run(t('Rollout restart avviato'), () => RolloutRestart(S.cluster, sel.ref, sel.ns, sel.name))}><RotateCw size={13} /> Restart</button>{/if}
    {#if canFwd}<button class="btn sm" onclick={openFwd}><Cable size={13} /> Forward</button>{/if}
    {#if r === 'nodes'}
      {#if o?.spec?.unschedulable}<button class="btn sm" onclick={() => run(t('Nodo riattivato'), () => Cordon(S.cluster, sel.name, false))}><CircleCheck size={13} /> Uncordon</button>
      {:else}<button class="btn sm" onclick={() => run(t('Nodo in cordon'), () => Cordon(S.cluster, sel.name, true))}><Ban size={13} /> Cordon</button>{/if}
      <button class="btn sm" onclick={drain}><ArrowDownToLine size={13} /> Drain</button>
    {/if}
    <button class="btn sm danger" onclick={del}><Trash2 size={13} /> {t('Elimina')}</button>
    <button class="icon-btn" class:on={S.isFav(sel)} title={t('Preferito')} onclick={() => S.toggleFav(sel)}><Star size={15} fill={S.isFav(sel) ? 'currentColor' : 'none'} /></button>
    {#if S.contexts.length > 1}<button class="icon-btn" title={t('Confronta con un altro cluster')} onclick={() => (S.compare = sel)}><GitCompare size={15} /></button>{/if}
    <button class="icon-btn" title={t('Copia nome')} onclick={() => navigator.clipboard.writeText(sel.name).then(() => S.toast(t('Copiato')))}><Copy size={15} /></button>
    <button class="icon-btn" onclick={() => (wide = !wide)}>{#if wide}<Minimize2 size={15} />{:else}<Maximize2 size={15} />{/if}</button>
    <button class="icon-btn" onclick={() => (S.selected = null)}><X size={16} /></button>
  </div>

  {#if pop === 'scale'}
    <div class="pop"><span class="dim">{t('Repliche')}</span><input type="number" min="0" bind:value={replicas} style="width:80px" />
      <button class="btn sm primary" onclick={() => run(t('Scalato a {n}', { n: replicas }), () => Scale(S.cluster, sel.ref, sel.ns, sel.name, +replicas))}>{t('Applica')}</button></div>
  {:else if pop === 'fwd'}
    <div class="pop"><span class="dim">localhost:</span><input placeholder="auto" bind:value={lport} style="width:80px" />
      <span class="dim">{t('→ porta remota')}</span><input bind:value={rport} style="width:80px" />
      <label class="keep"><input type="checkbox" bind:checked={keep} /> {t('Mantieni sempre attivo')}</label>
      <button class="btn sm primary" onclick={fwd} disabled={!rport}>{t('Avvia')}</button></div>
  {/if}

  <div class="tabs">
    {#each tabs as [k, label]}<button class:on={tab === k} onclick={() => (tab = k)}>{t(label)}</button>{/each}
  </div>

  <div class="body">
    {#if err}<div class="msg bad">{err}</div>
    {:else if !obj}<div class="msg dim">{t('Caricamento…')}</div>
    {:else if tab === 'info'}<Info {o} {sel} />
    {:else if tab === 'yaml'}
      {#key gen}<Yaml value={obj.yaml} onreload={load} onsave={saveYaml} />{/key}
    {:else if tab === 'pods'}{#key sel.name + sel.ns}<PodList ns={sel.ns} {selector} />{/key}
    {:else if tab === 'metrics'}{#key sel.name + sel.ns}<MetricsTab {sel} {o} />{/key}
    {:else if tab === 'revisions'}{#key sel.name + sel.ns}<Revisions {sel} />{/key}
    {:else if tab === 'logs'}{#if r === 'cronjobs' && !cronSel}<div class="msg dim">{cronErr || t('Caricamento…')}</div>{:else}{#key sel.name + sel.ns + logSel}<Logs {sel} selector={logSel} />{/key}{/if}
    {:else if tab === 'shell'}{#key sel.name + sel.ns}{#if r === 'pods'}<Terminal {sel} />{:else}<WorkloadShell {sel} {selector} />{/if}{/key}
    {:else if tab === 'diagnose'}{#key sel.name + sel.ns}<Diagnose {sel} {selector} />{/key}
    {:else if tab === 'events'}{#key sel.name + sel.ns}<Events {sel} />{/key}{/if}
  </div>
</div>

<style>
  .drawer { position: absolute; top: 0; right: 0; bottom: 0; width: min(760px, 62%); background: var(--s1); border-left: 1px solid var(--line2); display: flex; flex-direction: column; box-shadow: -12px 0 32px #0008; z-index: 20; }
  .drawer.wide { width: calc(100% - 24px); }
  .head { display: flex; align-items: center; gap: 6px; padding: 8px 12px; border-bottom: 1px solid var(--line); }
  .ttl { display: flex; align-items: center; gap: 8px; min-width: 0; }
  .ttl b { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 13.5px; font-weight: 600; }
  .kind { font-size: 10.5px; font-weight: 500; padding: 1px 6px; border-radius: 3px; border: 1px solid var(--accent); color: var(--accent); flex: none; }
  .pop { display: flex; align-items: center; gap: 8px; padding: 7px 12px; background: var(--s2); border-bottom: 1px solid var(--line); }
  .tabs { display: flex; gap: 0; padding: 0 8px; border-bottom: 1px solid var(--line); }
  .tabs button { background: none; border: 0; padding: 9px 12px; color: var(--dim); border-bottom: 2px solid transparent; margin-bottom: -1px; }
  .tabs button:hover { color: var(--text); }
  .tabs button.on { color: var(--text); border-bottom-color: var(--accent); font-weight: 500; }
  .body { flex: 1; min-height: 0; }
  .keep { display: inline-flex; align-items: center; gap: 6px; color: var(--dim); }
  .msg { padding: 24px; } .bad { color: var(--bad); }
</style>
