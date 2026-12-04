<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { onMount } from 'svelte'
  import { Overview, Metrics, NodeResources } from '../../../wailsjs/go/app/App'
  import Chart from '../ui/Chart.svelte'
  import { S } from '../core/store.svelte'
  import { ago, tone, fmtBytes, fmtCpu } from '../core/util'
  import { compile, type FRow } from '../core/filter'
  import { AlertTriangle, Search, X } from '@lucide/svelte'

  let nr = $state<Record<string, any>>({}), d = $state<any>(null), err = $state(''), mx = $state<any>(null)
  async function load() {
    try { d = await Overview(S.cluster); err = '' } catch (e) { err = String(e) }
    try { mx = await Metrics(S.cluster) } catch { mx = null }
  }
  // node resources are cheap and live: refresh every 5 s (metrics-server itself refreshes about every 15 s)
  async function loadNodes() {
    try { nr = Object.fromEntries(((await NodeResources(S.cluster)) ?? []).map((r: any) => [r.name, r])) } catch {}
  }
  onMount(() => { load(); loadNodes(); const a = setInterval(load, 15000), b = setInterval(loadNodes, 5000); return () => { clearInterval(a); clearInterval(b) } })

  // one query (same language as the tables) filters pods, nodes, warnings and top pods together
  let q = $state('')
  const fPods = $derived.by(() => {
    const p = compile(q, ['Status', 'Node'])
    return (d?.podList ?? []).filter((x: any) => p({ name: x.name, namespace: x.namespace, cells: [x.status, x.node] }))
  })
  const fNodes = $derived.by(() => {
    const p = compile(q, ['Status', 'Roles', 'Version'])
    return (d?.nodes ?? []).filter((n: any) => p({ name: n.name, namespace: '', cells: [n.ready ? 'Ready' : 'NotReady', n.roles, n.version] }))
  })
  const fWarn = $derived.by(() => {
    const p = compile(q, ['Type', 'Reason', 'Message', 'Object', 'Age'])
    return (d?.warnings ?? []).filter((w: any) => p({ name: w.object, namespace: w.namespace ?? '', cells: [w.type, w.reason, w.message, w.object, ago(w.time)] }))
  })
  const fTop = (list: any[]) => {
    const p = compile(q, ['CPU', 'Memory'])
    return (list ?? []).filter((x) => p({ name: x.name, namespace: x.namespace, cells: [fmtCpu(x.cpu), fmtBytes(x.mem)] }))
  }
  const pods = $derived(Object.entries(fPods.reduce((m: Record<string, number>, x: any) => ((m[x.status] = (m[x.status] ?? 0) + 1), m), {})).sort((a, b) => (b[1] as number) - (a[1] as number)) as [string, number][])
  const chips = ['is:problem', 'status!=Running', 'age<1h', 'ns:kube-system']
  const total = $derived(pods.reduce((a, [, n]) => a + n, 0))
  const col = (s: string) => ({ ok: 'var(--ok)', warn: 'var(--warn)', bad: 'var(--bad)', '': 'var(--faint)' }[tone(s)])
  const podBad = $derived(pods.filter(([s]) => tone(s) === 'bad').reduce((a, [, n]) => a + n, 0))
  const podWarn = $derived(pods.filter(([s]) => tone(s) === 'warn').reduce((a, [, n]) => a + n, 0))
  const ready = $derived(fNodes.filter((n: any) => n.ready).length)
  const pct = (u: number, a: number) => (a > 0 && u >= 0 ? Math.min(100, Math.round((u / a) * 100)) : -1)
</script>

<div class="ov">
  {#if err}<div class="card err">{err}</div>
  {:else if !d}<div class="dim">{t('Caricamento…')}</div>
  {:else}
    <div class="fbar">
      <div class="fin"><Search size={14} /><input placeholder={t('Filtra tutto: is:problem  ns:prod  status!=Running  age<1h  /regex/ …')} bind:value={q} />
        {#if q}<button class="icon-btn" style="width:20px;height:20px" onclick={() => (q = '')}><X size={12} /></button>{/if}</div>
      {#each chips as c}<button class="chip-b" class:on={q.split(' ').includes(c)} onclick={() => (q = q.split(' ').includes(c) ? q.split(' ').filter((x) => x !== c).join(' ') : (q + ' ' + c).trim())}>{c}</button>{/each}
      {#if q}<span class="faint">{fPods.length} pod · {fNodes.length} {t('nodi')} · {fWarn.length} warning</span>{/if}
    </div>

    <!-- annunciator panel: a lamp lights up amber/red when that system needs attention -->
    <div class="cards" role="list">
      <div class="k" role="listitem"><i class="lamp {ready === fNodes.length ? 'ok' : 'bad'}"></i><div><b>{ready}<span class="faint">/{fNodes.length}</span></b><span>{t('Nodi pronti')}</span></div></div>
      <div class="k" role="listitem"><i class="lamp {podBad ? 'bad' : podWarn ? 'warn' : 'ok'}"></i><div><b>{total}</b><span>Pod{podBad ? ' · ' + podBad + ' ' + t('in errore') : ''}</span></div></div>
      <div class="k" role="listitem"><i class="lamp {fWarn.length ? 'warn' : 'ok'}"></i><div><b>{fWarn.length}</b><span>Warning</span></div></div>
      <div class="k" role="listitem"><div><b>{d.deployments}</b><span>{t('Deployment')}</span></div></div>
      <div class="k" role="listitem"><div><b>{d.services}</b><span>{t('Servizi')}</span></div></div>
      <div class="k" role="listitem"><div><b>{d.namespaces}</b><span>Namespace</span></div></div>
    </div>

    <div class="card pad">
      <h4>{t('Stato dei pod')}</h4>
      <div class="bar">{#each pods as [s, n]}<div style:flex={n} style:background={col(s)} title="{s}: {n}"></div>{/each}</div>
      <div class="leg">{#each pods as [s, n]}<button class="lg" onclick={() => (q = (q.replace(/\bstatus=\S+/, '') + ' status=' + s).trim())}><i style:background={col(s)}></i>{s} <b>{n}</b></button>{/each}</div>
    </div>

    {#if mx?.available && mx.topCpu?.length && (fTop(mx.topCpu).length || fTop(mx.topMem).length)}
      <div class="two">
        {#each [['Pod più pesanti · CPU', fTop(mx.topCpu), 'cpu'], ['Pod più pesanti · memoria', fTop(mx.topMem), 'mem']] as [string, any[], 'cpu' | 'mem'][] as [title, list, key]}
          <div class="card pad"><h4>{t(title)}</h4>
            {#each list as p}
              <button class="tp" onclick={() => S.openRef('Pod', 'v1', p.namespace, p.name)}>
                <span class="mono nm" title="{p.namespace}/{p.name}">{p.name}</span><span class="faint">{p.namespace}</span>
                <span class="bw"><i style:width="{Math.max(3, (p[key] / (list[0][key] || 1)) * 100)}%"></i></span>
                <span class="mono val">{key === 'cpu' ? fmtCpu(p.cpu) : fmtBytes(p.mem)}</span>
              </button>
            {/each}
          </div>
        {/each}
      </div>
    {/if}

    <div class="two">
      <div class="card pad">
        <h4>{t('Nodi')}</h4>
        {#each fNodes as n}
          {@const c = pct(n.cpuUse, n.cpuAlloc)}{@const m = pct(n.memUse, n.memAlloc)}
          <div class="node">
            <div class="nh"><b>{n.name}</b><span class="pill {n.ready ? 'ok' : 'bad'}">{n.ready ? 'Ready' : 'NotReady'}</span>
              <span class="faint">{n.roles || 'worker'} · {n.version}</span></div>
            {#if nr[n.name]}
              {@const r = nr[n.name]}
              <div class="meters">
                {#each [['CPU', r.useCpu, r.reqCpu, r.limCpu, r.allocCpu, r.capCpu, fmtCpu], ['RAM', r.useMem, r.reqMem, r.limMem, r.allocMem, r.capMem, fmtBytes]] as [lbl, use, req, lim, alloc, cap, f]}
                  <div class="res">
                    <div class="m big" title={t('barra: uso reale · tacca: richieste dei pod')}>
                      <i style:width="{use >= 0 ? Math.min(100, (use / alloc) * 100) : 0}%" class:hot={use / alloc > 0.85}></i>
                      <u style:left="{Math.min(100, (req / alloc) * 100)}%"></u>
                    </div>
                    <dl>
                      <dt>{lbl} {t('in uso')}</dt><dd>{use >= 0 ? `${f(use)} · ${Math.round((use / alloc) * 100)}%` : '—'}</dd>
                      <dt>{t('libera (reale)')}</dt><dd class="ok">{use >= 0 ? f(Math.max(0, alloc - use)) : '—'}</dd>
                      <dt>{t('richiesta dai pod')}</dt><dd>{f(req)} · {Math.round((req / alloc) * 100)}%</dd>
                      <dt>{t('allocabile libera')}</dt><dd class="ok">{f(Math.max(0, alloc - req))}</dd>
                      <dt>{t('limiti')}</dt><dd class:warn={lim > alloc}>{f(lim)}{lim > alloc ? ' · ' + t('overcommit') : ''}</dd>
                      <dt>{t('allocabile / capacità')}</dt><dd>{f(alloc)} / {f(cap)}</dd>
                    </dl>
                  </div>
                {/each}
              </div>
              <div class="faint pods">{t('Pod')} {r.pods} / {r.allocPods}</div>
            {/if}
            {#if mx?.nodes?.[n.name]?.length > 1}
              <div class="spk"><Chart compact height={34} series={[{ label: 'CPU', color: 'var(--accent)', pts: mx.nodes[n.name].map((p: any) => ({ t: p.t, v: p.cpu })) }]} limit={n.cpuAlloc} />
                <Chart compact height={34} series={[{ label: 'RAM', color: 'var(--ok)', pts: mx.nodes[n.name].map((p: any) => ({ t: p.t, v: p.mem })) }]} limit={n.memAlloc} /></div>
            {/if}
          </div>
        {/each}
        {#if d.nodes.length && d.nodes[0].cpuUse < 0}<div class="faint" style="margin-top:8px">{t('metrics-server non disponibile: mostro solo la capacità allocabile.')}</div>{/if}
      </div>

      <div class="card pad">
        <h4><AlertTriangle size={13} /> {t('Warning recenti')}</h4>
        {#each fWarn.slice(0, 60) as w}
          <div class="w"><div><b class="pill warn">{w.reason}</b> <span class="mono faint">{w.object}</span><span class="faint r">{ago(w.time)}</span></div><div class="dim msg">{w.message}</div></div>
        {:else}<div class="dim">{t('Nessun warning')}</div>{/each}
      </div>
    </div>
  {/if}
</div>

<style>
  .fbar { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
  .fin { display: flex; align-items: center; gap: 6px; flex: 1; min-width: 280px; max-width: 560px; background: var(--s2); border: 1px solid var(--line2); border-radius: var(--r); padding: 0 8px; color: var(--faint); }
  .fin:focus-within { border-color: var(--accent); color: var(--accent); } .fin input { flex: 1; border: 0; background: none; padding: 6px 2px; }
  .chip-b { background: var(--s2); border: 1px solid var(--line2); border-radius: 3px; padding: 2px 8px; font: 11px var(--mono); color: var(--dim); } .chip-b:hover { color: var(--text); } .chip-b.on { color: var(--accent); border-color: var(--accent); }
  .lg { background: none; border: 0; padding: 0; color: var(--dim); display: inline-flex; align-items: center; } .lg:hover { color: var(--text); }
  .ov { padding: 16px 18px; overflow: auto; height: 100%; display: grid; gap: 14px; align-content: start; }
  .cards { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); border: 1px solid var(--line2); border-radius: var(--r); background: var(--s1); box-shadow: inset 0 1px 0 color-mix(in srgb, var(--accent) 18%, transparent); }
  .k { display: flex; align-items: center; gap: 12px; padding: 14px 16px; color: var(--faint); border-right: 1px solid var(--line); }
  .lamp { width: 9px; height: 9px; border-radius: 2px; flex: none; color: var(--faint); background: currentColor; }
  .lamp.ok { color: var(--ok); box-shadow: var(--glow) var(--ok); } .lamp.warn { color: var(--warn); box-shadow: var(--glow) var(--warn); } .lamp.bad { color: var(--bad); box-shadow: var(--glow) var(--bad); }
  .k:last-child { border-right: 0; }
  .k div { display: grid; color: var(--dim); } .k b { font-size: 24px; font-weight: 500; font-family: var(--mono); color: var(--text); line-height: 1.1; }
  .pad { padding: 14px 16px; }
  h4 { margin: 0 0 12px; font-size: 11px; font-weight: 500; color: var(--faint); display: flex; gap: 6px; align-items: center; }
  .bar { display: flex; height: 8px; gap: 1px; background: var(--s3); }
  .leg { display: flex; flex-wrap: wrap; gap: 6px 18px; margin-top: 10px; color: var(--dim); }
  .leg i { display: inline-block; width: 7px; height: 7px; border-radius: 1px; margin-right: 6px; } .leg b { color: var(--text); margin-left: 4px; font-family: var(--mono); font-weight: 500; }
  .two { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 14px; }
  @media (max-width: 1100px) { .two { grid-template-columns: 1fr; } }
  .node { padding: 10px 0; border-top: 1px solid var(--line); } .node:first-of-type { border: 0; padding-top: 0; }
  .nh { display: flex; gap: 10px; align-items: center; margin-bottom: 7px; flex-wrap: wrap; }
  .meters { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; font-size: 11.5px; font-family: var(--mono); }
  .res dl { display: grid; grid-template-columns: 1fr auto; gap: 2px 10px; margin: 8px 0 0; } .res dt { color: var(--faint); } .res dd { margin: 0; text-align: right; } .res dd.ok { color: var(--ok); } .res dd.warn { color: var(--warn); }
  .m.big { height: 8px; position: relative; } .m.big u { position: absolute; top: -2px; bottom: -2px; width: 2px; background: var(--text); opacity: .7; } .pods { margin-top: 8px; font-size: 11.5px; font-family: var(--mono); }
  .m { height: 4px; background: var(--s3); margin-top: 5px; overflow: hidden; }
  .m i { display: block; height: 100%; background: var(--accent); } .m i.hot { background: var(--bad); }
  .w { padding: 8px 0; border-top: 1px solid var(--line); } .w:first-of-type { border: 0; padding-top: 0; }
  .w .mono { margin-left: 8px; }
  .spk { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; margin-top: 6px; }
  .tp { display: grid; grid-template-columns: minmax(0, 1.6fr) .9fr 1fr 64px; gap: 10px; align-items: center; width: 100%; padding: 5px 0; background: none; border: 0; border-top: 1px solid var(--line); text-align: left; }
  .tp:first-of-type { border: 0; } .tp:hover .nm { color: var(--accent); }
  .nm { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; } .val { text-align: right; }
  .bw { height: 4px; background: var(--s3); } .bw i { display: block; height: 100%; background: var(--accent); }
  .r { float: right; } .msg { margin-top: 3px; line-height: 1.4; word-break: break-word; }
  .err { padding: 14px; color: var(--bad); }
</style>
