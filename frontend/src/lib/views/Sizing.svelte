<script lang="ts">
  import { Rightsizing } from '../../../wailsjs/go/app/App'
  import { S } from '../core/store.svelte'
  import { t } from '../core/prefs.svelte'
  import { fmtBytes, fmtCpu } from '../core/util'

  let rows = $state<any[]>([]), err = $state(''), loading = $state(true)
  async function load() {
    loading = true
    try { rows = (await Rightsizing(S.cluster, S.ns)) ?? []; err = '' } catch (e) { err = String(e) }
    loading = false
  }
  $effect(() => { S.cluster; S.ns; load() })
  // share of the requested resources that the sampled peak never used
  const waste = (req: number, peak: number) => (req > 0 && peak >= 0 ? Math.max(0, Math.round((1 - peak / req) * 100)) : -1)
  const sorted = $derived(rows.slice().sort((a, b) => waste(b.reqMem, b.peakMem) - waste(a.reqMem, a.peakMem)))
</script>

<div class="v">
  <div class="pad faint">{t('Confronto tra richieste e picco osservato da PodPilot dall\'apertura del cluster (serve metrics-server). Il suggerimento aggiunge un margine del 20%.')}</div>
  {#if err}<div class="pad bad">{err}</div>{/if}
  <div class="row hd faint"><span>{t('Carico')}</span><span>CPU {t('richiesta')}</span><span>CPU {t('picco')}</span><span>CPU {t('suggerita')}</span><span>{t('Memoria')} {t('richiesta')}</span><span>{t('Memoria')} {t('picco')}</span><span>{t('Memoria')} {t('suggerita')}</span><span>{t('Sprecato')}</span></div>
  {#each sorted as r}
    {@const w = waste(r.reqMem, r.peakMem)}
    <div class="row">
      <div class="nm"><button class="lnk" onclick={() => S.openByRef(S.cluster, r.ref, r.namespace, r.name)}><b class="mono">{r.name}</b></button><span class="faint">{r.namespace} · {r.kind} · {r.pods} pod</span></div>
      <span class="mono">{r.noRequests ? '—' : fmtCpu(r.reqCpu)}</span>
      <span class="mono">{r.peakCpu < 0 ? '—' : fmtCpu(r.peakCpu)}</span>
      <span class="mono sug">{r.peakCpu < 0 ? '—' : fmtCpu(r.sugCpu)}</span>
      <span class="mono">{r.noRequests ? '—' : fmtBytes(r.reqMem)}</span>
      <span class="mono">{r.peakMem < 0 ? '—' : fmtBytes(r.peakMem)}</span>
      <span class="mono sug">{r.peakMem < 0 ? '—' : fmtBytes(r.sugMem)}</span>
      <span>{#if r.noRequests}<span class="pill warn">{t('senza richieste')}</span>{:else if w >= 0}<span class="pill" class:bad={w >= 60} class:warn={w >= 30 && w < 60}>{w}%</span>{:else}—{/if}</span>
    </div>
  {:else}<div class="pad dim">{loading ? t('Analisi in corso…') : t('Nessun carico da analizzare')}</div>{/each}
</div>

<style>
  .v { overflow: auto; height: 100%; } .pad { padding: 14px 16px; } .bad { color: var(--bad); }
  .row { display: grid; grid-template-columns: minmax(0, 2.2fr) repeat(6, 1fr) 110px; gap: 12px; align-items: center; padding: 8px 16px; border-bottom: 1px solid var(--line); }
  .hd { font-size: 11.5px; position: sticky; top: 0; background: var(--bg); }
  .nm { display: grid; min-width: 0; }
  .lnk { background: none; border: 0; padding: 0; text-align: left; overflow: hidden; text-overflow: ellipsis; } .lnk:hover b { color: var(--accent); }
  .sug { color: var(--accent); }
</style>
