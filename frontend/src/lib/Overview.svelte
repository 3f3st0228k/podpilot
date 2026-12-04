<script lang="ts">
  import { t } from './prefs.svelte'
  import { onMount } from 'svelte'
  import { Overview, Metrics, NodeResources } from '../../wailsjs/go/main/App'
  import Chart from './Chart.svelte'
  import { S } from './store.svelte'
  import { ago, tone, fmtBytes, fmtCpu } from './util'
  import { Server, Box, Layers, Network, FolderTree, AlertTriangle } from '@lucide/svelte'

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

  const pods = $derived(Object.entries<number>(d?.pods ?? {}).sort((a, b) => b[1] - a[1]))
  const total = $derived(pods.reduce((a, [, n]) => a + n, 0))
  const col = (s: string) => ({ ok: 'var(--ok)', warn: 'var(--warn)', bad: 'var(--bad)', '': 'var(--faint)' }[tone(s)])
  const ready = $derived((d?.nodes ?? []).filter((n: any) => n.ready).length)
  const pct = (u: number, a: number) => (a > 0 && u >= 0 ? Math.min(100, Math.round((u / a) * 100)) : -1)
</script>

<div class="ov">
  {#if err}<div class="card err">{err}</div>
  {:else if !d}<div class="dim">{t('Caricamento…')}</div>
  {:else}
    <div class="cards">
      <div class="card k"><Server size={18} /><div><b>{ready}<span class="faint">/{d.nodes.length}</span></b><span>{t('Nodi pronti')}</span></div></div>
      <div class="card k"><Box size={18} /><div><b>{total}</b><span>Pod</span></div></div>
      <div class="card k"><Layers size={18} /><div><b>{d.deployments}</b><span>{t('Deployment')}</span></div></div>
      <div class="card k"><Network size={18} /><div><b>{d.services}</b><span>{t('Servizi')}</span></div></div>
      <div class="card k"><FolderTree size={18} /><div><b>{d.namespaces}</b><span>Namespace</span></div></div>
    </div>

    <div class="card pad">
      <h4>{t('Stato dei pod')}</h4>
      <div class="bar">{#each pods as [s, n]}<div style:flex={n} style:background={col(s)} title="{s}: {n}"></div>{/each}</div>
      <div class="leg">{#each pods as [s, n]}<span><i style:background={col(s)}></i>{s} <b>{n}</b></span>{/each}</div>
    </div>

    {#if mx?.available && mx.topCpu?.length}
      <div class="two">
        {#each [['Pod più pesanti · CPU', mx.topCpu, 'cpu'], ['Pod più pesanti · memoria', mx.topMem, 'mem']] as [title, list, key]}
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
        {#each d.nodes as n}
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
        {#each d.warnings as w}
          <div class="w"><div><b class="pill warn">{w.reason}</b> <span class="mono faint">{w.object}</span><span class="faint r">{ago(w.time)}</span></div><div class="dim msg">{w.message}</div></div>
        {:else}<div class="dim">{t('Nessun warning')}</div>{/each}
      </div>
    </div>
  {/if}
</div>

<style>
  .ov { padding: 16px 18px; overflow: auto; height: 100%; display: grid; gap: 14px; align-content: start; }
  .cards { display: grid; grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); gap: 0; border: 1px solid var(--line); border-radius: 6px; background: var(--s1); }
  .k { display: flex; align-items: center; gap: 12px; padding: 14px 16px; color: var(--faint); border: 0; border-right: 1px solid var(--line); border-radius: 0; background: none; }
  .k:last-child { border-right: 0; }
  .k div { display: grid; color: var(--dim); } .k b { font-size: 24px; font-weight: 500; font-family: var(--mono); color: var(--text); line-height: 1.1; }
  .pad { padding: 14px 16px; }
  h4 { margin: 0 0 12px; font-size: 11px; text-transform: uppercase; letter-spacing: .06em; font-weight: 500; color: var(--faint); display: flex; gap: 6px; align-items: center; }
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
