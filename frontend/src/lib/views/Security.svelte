<script lang="ts">
  import { Audit, ScanImage } from '../../../wailsjs/go/app/App'
  import { S } from '../core/store.svelte'
  import { t } from '../core/prefs.svelte'
  import { ScanSearch } from '@lucide/svelte'

  let rows = $state<any[]>([]), err = $state(''), loading = $state(true), sev = $state('')
  async function load() {
    loading = true
    try { rows = (await Audit(S.cluster, S.ns)) ?? []; err = '' } catch (e) { err = String(e) }
    loading = false
  }
  $effect(() => { S.cluster; S.ns; load() })
  const shown = $derived(rows.filter((r) => !sev || r.severity === sev))
  const count = (s: string) => rows.filter((r) => r.severity === s).length
  const tone = (s: string) => (s === 'high' ? 'bad' : s === 'medium' ? 'warn' : '')

  let image = $state(''), scan = $state<any>(null), scanning = $state(false)
  async function doScan() {
    scanning = true; scan = null
    try { scan = await ScanImage(image.trim()) } catch (e) { S.toast(String(e), 'err') }
    scanning = false
  }
</script>

<div class="v">
  <div class="scan">
    <ScanSearch size={15} />
    <input placeholder={t('Immagine da analizzare, es. nginx:1.27')} bind:value={image} onkeydown={(e) => e.key === 'Enter' && image.trim() && doScan()} />
    <button class="btn sm" onclick={doScan} disabled={!image.trim() || scanning}>{scanning ? t('Analisi…') : t('Scansiona con trivy')}</button>
    {#if scan}<span class="pill" class:bad={scan.critical > 0} class:warn={!scan.critical && scan.high > 0}>{scan.critical} critical · {scan.high} high</span>{/if}
  </div>
  {#if scan?.top?.length}
    <div class="vulns">{#each scan.top as v}<span class="mono">{v.ID} <span class="faint">{v.Pkg} {v.Severity}</span></span>{/each}</div>
  {/if}
  <div class="filters">
    {#each [['', t('Tutti') + ' ' + rows.length], ['high', 'high ' + count('high')], ['medium', 'medium ' + count('medium')], ['low', 'low ' + count('low')]] as [v, l]}
      <button class="btn sm" class:primary={sev === v} onclick={() => (sev = v)}>{l}</button>
    {/each}
  </div>
  {#if err}<div class="pad bad">{err}</div>{/if}
  {#each shown as r}
    <div class="row">
      <span class="pill {tone(r.severity)}">{r.severity}</span>
      <span class="mono">{r.rule}</span>
      <button class="lnk" onclick={() => S.openByKind(r.kind.toLowerCase(), r.namespace, r.name)}><b class="mono">{r.name}</b></button>
      <span class="dim">{r.namespace}</span>
      <span class="faint">{r.container}</span>
      <span class="faint det" title={r.detail}>{r.detail}</span>
    </div>
  {:else}<div class="pad dim">{loading ? t('Analisi in corso…') : t('Nessun problema trovato')}</div>{/each}
</div>

<style>
  .v { overflow: auto; height: 100%; } .pad { padding: 14px 16px; } .bad { color: var(--bad); }
  .scan, .filters { display: flex; align-items: center; gap: 8px; padding: 10px 16px; border-bottom: 1px solid var(--line); }
  .scan input { width: 320px; }
  .vulns { display: flex; flex-wrap: wrap; gap: 4px 16px; padding: 8px 16px; border-bottom: 1px solid var(--line); font-size: 12px; }
  .row { display: grid; grid-template-columns: 80px minmax(0, 2fr) minmax(0, 1.6fr) 130px 110px minmax(0, 2fr); gap: 12px; align-items: center; padding: 8px 16px; border-bottom: 1px solid var(--line); }
  .det { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .lnk { background: none; border: 0; padding: 0; text-align: left; overflow: hidden; text-overflow: ellipsis; } .lnk:hover b { color: var(--accent); }
</style>
