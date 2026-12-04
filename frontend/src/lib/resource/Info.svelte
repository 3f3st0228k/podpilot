<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { S, type Sel } from '../core/store.svelte'
  import { ago, tone } from '../core/util'
  import { Eye, EyeOff } from '@lucide/svelte'

  let { o, sel }: { o: any; sel: Sel } = $props()
  const m = $derived(o.metadata ?? {})
  const st = $derived(o.status ?? {})
  const spec = $derived(o.spec ?? {})
  const isPod = $derived(sel.resource === 'pods')
  const podSpec = $derived(isPod ? spec : spec.template?.spec)
  // init and ephemeral (debug) containers are listed too, tagged by kind
  const containers = $derived<any[]>([
    ...(podSpec?.initContainers ?? []).map((c: any) => ({ ...c, _k: 'init' })),
    ...(podSpec?.containers ?? []),
    ...(podSpec?.ephemeralContainers ?? []).map((c: any) => ({ ...c, _k: 'debug' })),
  ])
  const cstat = $derived<Record<string, any>>(Object.fromEntries([...(st.initContainerStatuses ?? []), ...(st.containerStatuses ?? []), ...(st.ephemeralContainerStatuses ?? [])].map((c: any) => [c.name, c])))
  const res = (c: any) => ['cpu', 'memory'].map((k) => `${k === 'cpu' ? 'CPU' : 'RAM'} ${c.resources?.requests?.[k] ?? '—'} / ${c.resources?.limits?.[k] ?? '—'}`).join(' · ')
  const last = (cs: any) => { const l = cs?.lastState?.terminated; return l ? `${l.reason ?? 'Terminated'} (exit ${l.exitCode})` : '' }
  const conds = $derived<any[]>(st.conditions ?? [])
  const annots = $derived(Object.entries(m.annotations ?? {}))
  let showSecret = $state(false), showAnn = $state(false)

  function cstate(c: any) {
    const s = c?.state ?? {}
    if (s.running) return 'Running'
    if (s.waiting) return s.waiting.reason ?? 'Waiting'
    if (s.terminated) return s.terminated.reason ?? 'Terminated'
    return '—'
  }
  const dec = (v: string) => { try { return atob(v) } catch { return '⟨binario⟩' } }
  const replicas = $derived(
    ['replicas', 'readyReplicas', 'availableReplicas', 'updatedReplicas'].filter((k) => st[k] !== undefined || (k === 'replicas' && spec.replicas !== undefined))
  )
</script>

<div class="info">
  <section>
    <h4>Metadata</h4>
    <dl>
      <dt>{t('Nome')}</dt><dd class="mono">{m.name}</dd>
      {#if m.namespace}<dt>Namespace</dt><dd>{m.namespace}</dd>{/if}
      <dt>{t('Creato')}</dt><dd>{m.creationTimestamp} <span class="faint">({ago(m.creationTimestamp)} {t('fa)')}</span></dd>
      <dt>UID</dt><dd class="mono faint">{m.uid}</dd>
      {#if m.ownerReferences?.length}<dt>Owner</dt><dd>{#each m.ownerReferences as r}<button class="chip link" title="Apri {r.kind}" onclick={() => S.openRef(r.kind, r.apiVersion, m.namespace ?? '', r.name)}>{r.kind}/{r.name} ↗</button>{/each}</dd>{/if}
      {#if isPod}
        <dt>{t('Nodo')}</dt><dd>{#if spec.nodeName}<button class="chip link" title={t('Apri il nodo')} onclick={() => S.openRef('Node', 'v1', '', spec.nodeName)}>{spec.nodeName} ↗</button>{:else}—{/if}</dd><dt>IP</dt><dd class="mono">{st.podIP ?? '—'}</dd><dt>QoS</dt><dd>{st.qosClass ?? '—'}</dd>
      {/if}
      {#if sel.resource === 'nodes'}
        <dt>Kubelet</dt><dd>{st.nodeInfo?.kubeletVersion}</dd><dt>OS</dt><dd>{st.nodeInfo?.osImage}</dd><dt>Runtime</dt><dd>{st.nodeInfo?.containerRuntimeVersion}</dd>
        <dt>Cordon</dt><dd>{spec.unschedulable ? 'sì' : 'no'}</dd>
      {/if}
    </dl>
    {#if m.labels}<div class="lbl">{#each Object.entries(m.labels) as [k, v]}<span class="chip">{k}={v}</span>{/each}</div>{/if}
    {#if annots.length}
      <button class="btn sm ghost" onclick={() => (showAnn = !showAnn)}>{annots.length} {t('annotazioni')} {showAnn ? '▾' : '▸'}</button>
      {#if showAnn}<div class="lbl">{#each annots as [k, v]}<span class="chip" title={String(v)}>{k}={String(v).slice(0, 80)}</span>{/each}</div>{/if}
    {/if}
  </section>

  {#if replicas.length && !isPod}
    <section><h4>{t('Repliche')}</h4>
      <div class="stats">
        {#each replicas as k}<div class="stat"><b>{k === 'replicas' ? (st.replicas ?? spec.replicas ?? 0) : st[k] ?? 0}</b><span class="faint">{k === 'replicas' ? 'totali' : k.replace('Replicas', '')}</span></div>{/each}
        {#if spec.replicas !== undefined}<div class="stat"><b>{spec.replicas}</b><span class="faint">{t('desiderate')}</span></div>{/if}
      </div>
    </section>
  {/if}

  {#if containers.length}
    <section><h4>Container <span class="faint">({containers.length})</span></h4>
      <table>
        <thead><tr><th>{t('Nome')}</th><th>{t('Immagine')}</th>{#if isPod}<th>{t('Stato')}</th><th>Ready</th><th>Restart</th>{/if}<th>{t('Risorse (richieste / limiti)')}</th><th>{t('Porte')}</th></tr></thead>
        <tbody>
          {#each containers as c}
            {@const cs = cstat[c.name]}
            <tr>
              <td class="mono">{c.name}{#if c._k}<span class="tag">{c._k}</span>{/if}</td><td class="mono dim wrapc">{c.image}</td>
              {#if isPod}<td><b class="pill {tone(cstate(cs))}">{cstate(cs)}</b>{#if last(cs)}<div class="faint sm">{t('prima')}: {last(cs)}</div>{/if}</td>
                <td>{cs ? (cs.ready ? t('sì') : t('no')) : '—'}</td><td>{cs?.restartCount ?? 0}</td>{/if}
              <td class="mono dim wrapc">{res(c)}</td>
              <td class="mono dim">{(c.ports ?? []).map((p: any) => p.containerPort + '/' + (p.protocol ?? 'TCP')).join(', ') || '—'}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </section>
  {/if}

  {#if sel.resource === 'services'}
    <section><h4>{t('Servizio')}</h4>
      <dl><dt>{t('Tipo')}</dt><dd>{spec.type}</dd><dt>ClusterIP</dt><dd class="mono">{spec.clusterIP}</dd>
        <dt>{t('Porte')}</dt><dd>{#each spec.ports ?? [] as p}<span class="chip">{p.name ? p.name + ':' : ''}{p.port}→{p.targetPort}/{p.protocol}</span>{/each}</dd>
        {#if spec.selector}<dt>Selector</dt><dd>{#each Object.entries(spec.selector) as [k, v]}<span class="chip">{k}={v}</span>{/each}</dd>{/if}</dl>
    </section>
  {/if}

  {#if conds.length}
    <section><h4>{t('Condizioni')}</h4>
      <table><thead><tr><th>{t('Tipo')}</th><th>{t('Stato')}</th><th>{t('Motivo')}</th><th>{t('Messaggio')}</th></tr></thead>
        <tbody>{#each conds as c}
          <tr><td>{c.type}</td><td><b class="pill {tone(c.status)}">{c.status}</b></td><td class="dim">{c.reason ?? ''}</td><td class="dim wrapc">{c.message ?? ''}</td></tr>
        {/each}</tbody></table>
    </section>
  {/if}

  {#if sel.resource === 'configmaps' || sel.resource === 'secrets'}
    {@const data = Object.entries(o.data ?? {})}
    <section><h4>{t('Dati (')}{data.length})
      {#if sel.resource === 'secrets'}<button class="btn sm ghost" onclick={() => (showSecret = !showSecret)}>{#if showSecret}<EyeOff size={13} /> {t('Nascondi')}{:else}<Eye size={13} /> {t('Mostra')}{/if}</button>{/if}</h4>
      {#each data as [k, v]}
        <div class="kv"><div class="mono k">{k}</div>
          <pre class="mono">{sel.resource === 'secrets' ? (showSecret ? dec(String(v)) : '••••••••') : v}</pre></div>
      {/each}
    </section>
  {/if}
</div>

<style>
  .tag { margin-left: 6px; font: 10px var(--mono); color: var(--faint); border: 1px solid var(--line2); padding: 0 4px; border-radius: 3px; } .sm { font-size: 11px; margin-top: 2px; }
  .info { padding: 14px 18px 28px; overflow: auto; height: 100%; display: grid; gap: 22px; align-content: start; }
  h4 { margin: 0 0 8px; font-size: 11px; font-weight: 500; color: var(--faint); display: flex; align-items: center; gap: 10px; padding-bottom: 6px; border-bottom: 1px solid var(--line); }
  dl { display: grid; grid-template-columns: 100px 1fr; gap: 6px 12px; margin: 0 0 10px; }
  dt { color: var(--dim); } dd { margin: 0; word-break: break-all; }
  .stats { display: flex; gap: 0; flex-wrap: wrap; border: 1px solid var(--line); border-radius: 6px; width: fit-content; }
  .stat { display: grid; padding: 8px 16px; border-right: 1px solid var(--line); min-width: 84px; } .stat:last-child { border: 0; }
  .stat b { font-size: 18px; font-weight: 500; font-family: var(--mono); }
  table { width: 100%; border-collapse: collapse; }
  th { text-align: left; font-size: 11px; color: var(--faint); font-weight: 500; padding: 4px 10px 6px 0; }
  td { padding: 7px 10px 7px 0; border-top: 1px solid var(--line); vertical-align: top; }
  .chip.link { cursor: pointer; color: var(--accent); border-color: color-mix(in srgb, var(--accent) 40%, var(--line)); }
  .chip.link:hover { background: var(--s3); }
  .wrapc { word-break: break-all; }
  .kv { margin-bottom: 10px; } .k { color: var(--accent); margin-bottom: 4px; }
  pre { margin: 0; padding: 8px 10px; background: var(--code); border: 1px solid var(--line); border-radius: var(--r); white-space: pre-wrap; word-break: break-all; max-height: 240px; overflow: auto; }
</style>
