<script lang="ts">
  import { onMount } from 'svelte'
  import { Metrics, PodMetrics } from '../../wailsjs/go/main/App'
  import { S, type Sel } from './store.svelte'
  import { t } from './prefs.svelte'
  import { fmtBytes, fmtCpu, parseQty } from './util'
  import Chart from './Chart.svelte'

  let { sel, o }: { sel: Sel; o: any } = $props()
  let pts = $state<{ t: number; cpu: number; mem: number }[]>([]), available = $state(true), loaded = $state(false)

  async function load() {
    if (sel.resource === 'nodes') {
      const m = await Metrics(S.cluster)
      available = m.available; pts = m.nodes?.[sel.name] ?? []
    } else {
      pts = (await PodMetrics(S.cluster, sel.ns, sel.name)) ?? []
      available = true
    }
    loaded = true
  }
  onMount(() => { load(); const i = setInterval(load, 5000); return () => clearInterval(i) })

  // capacity line: node allocatable, or the sum of the pod's container limits
  const lim = $derived.by(() => {
    if (sel.resource === 'nodes') return { cpu: parseQty(o?.status?.allocatable?.cpu, true), mem: parseQty(o?.status?.allocatable?.memory, false), what: t('allocabile') }
    const cs: any[] = o?.spec?.containers ?? []
    const sum = (k: string, cpu: boolean) => cs.reduce((a, c) => a + parseQty(c.resources?.limits?.[k], cpu), 0)
    return { cpu: sum('cpu', true), mem: sum('memory', false), what: t('limite') }
  })
  const last = $derived(pts[pts.length - 1])
</script>


  <div class="m">
    {#if loaded && !pts.length}
      <div class="empty dim">{available ? t('Ancora nessun campione per questa risorsa: la raccolta avviene ogni 15 s.') : t('metrics-server non disponibile: installalo per vedere CPU e memoria.')}</div>
    {:else if pts.length}
      <section>
        <h4>CPU <b class="mono">{last ? fmtCpu(last.cpu) : ''}</b>{#if lim.cpu}<span class="faint"> / {lim.what} {fmtCpu(lim.cpu)}</span>{/if}</h4>
        <Chart series={[{ label: 'CPU', color: 'var(--accent)', pts: pts.map((p) => ({ t: p.t, v: p.cpu })) }]} fmt={fmtCpu} limit={lim.cpu} limitLabel={lim.what} />
      </section>
      <section>
        <h4>{t('Memoria')} <b class="mono">{last ? fmtBytes(last.mem) : ''}</b>{#if lim.mem}<span class="faint"> / {lim.what} {fmtBytes(lim.mem)}</span>{/if}</h4>
        <Chart series={[{ label: 'RAM', color: 'var(--ok)', pts: pts.map((p) => ({ t: p.t, v: p.mem })) }]} fmt={fmtBytes} limit={lim.mem} limitLabel={lim.what} />
      </section>
      <div class="faint note">{t('Storico dell\'ultima ora, raccolto da PodPilot mentre il cluster è connesso.')}</div>
    {/if}
  </div>


<style>
  .m { padding: 16px 18px; overflow: auto; height: 100%; display: grid; gap: 22px; align-content: start; }
  h4 { margin: 0 0 8px; font-size: 11px; text-transform: uppercase; letter-spacing: .06em; font-weight: 500; color: var(--faint); display: flex; align-items: baseline; gap: 8px; }
  h4 b { color: var(--text); font-size: 14px; font-weight: 500; text-transform: none; letter-spacing: 0; }
  .empty { padding: 40px 0; text-align: center; } .note { font-size: 11.5px; }
</style>
