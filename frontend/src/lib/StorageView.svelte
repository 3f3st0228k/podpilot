<script lang="ts">
  import { onMount } from 'svelte'
  import { Storage } from '../../wailsjs/go/main/App'
  import { S } from './store.svelte'
  import { t } from './prefs.svelte'
  import { fmtBytes } from './util'

  let rows = $state<any[]>([]), err = $state(''), loading = $state(true)
  async function load() {
    try { rows = (await Storage(S.cluster)) ?? []; err = '' } catch (e) { err = String(e) }
    loading = false
  }
  onMount(() => { load(); const i = setInterval(load, 15000); return () => clearInterval(i) })
  const shown = $derived(rows.filter((r) => !S.ns || r.namespace === S.ns))
  const pct = (r: any) => (r.used >= 0 && r.capacity > 0 ? Math.min(100, Math.round((r.used / r.capacity) * 100)) : -1)
</script>

<div class="v">
  {#if err}<div class="pad bad">{err}</div>{/if}
  <div class="row hd"><span>{t('Namespace')}</span><span>PVC</span><span>{t('Stato')}</span><span>{t('Pod')}</span><span>{t('Uso')}</span><span class="r">{t('Usato / capacità')}</span></div>
  {#each shown as r}
    {@const p = pct(r)}
    <button class="row" onclick={() => S.openByRef(S.cluster, 'v1/persistentvolumeclaims', r.namespace, r.name)}>
      <span class="dim">{r.namespace}</span><b class="mono">{r.name}</b>
      <span class="pill {r.status === 'Bound' ? 'ok' : 'warn'}">{r.status}</span>
      <span class="mono dim nm">{r.pod || '—'}</span>
      <span class="bar">{#if p >= 0}<i style:width="{p}%" class:hot={p > 85}></i>{/if}</span>
      <span class="mono r">{p >= 0 ? `${fmtBytes(r.used)} / ${fmtBytes(r.capacity)} · ${p}%` : `n/d / ${fmtBytes(r.capacity)}`}</span>
    </button>
  {:else}<div class="pad dim">{loading ? t('Caricamento…') : t('Nessun PVC')}</div>{/each}
  <div class="pad faint">{t('L\'uso è quello riportato dal kubelet: i volumi che non lo espongono (per esempio hostPath/local-path) mostrano n/d.')}</div>
</div>

<style>
  .v { overflow: auto; height: 100%; }
  .row { display: grid; grid-template-columns: 130px minmax(0, 1.4fr) 90px minmax(0, 1.2fr) 150px 190px; gap: 12px; align-items: center; width: 100%; padding: 9px 16px; background: none; border: 0; border-bottom: 1px solid var(--line); text-align: left; }
  button.row:hover { background: var(--s2); }
  .hd { color: var(--faint); font-size: 11px; text-transform: uppercase; letter-spacing: .06em; position: sticky; top: 0; background: var(--bg); }
  .nm { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; } .r { text-align: right; }
  .bar { height: 6px; background: var(--s3); } .bar i { display: block; height: 100%; background: var(--accent); } .bar i.hot { background: var(--bad); }
  .pad { padding: 16px; } .bad { color: var(--bad); }
</style>
