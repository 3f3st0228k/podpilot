<script lang="ts">
  import { t } from './prefs.svelte'
  import { onMount } from 'svelte'
  import { HelmReleases, HelmDetail, HelmAvailable, HelmRollback, HelmUninstall } from '../../wailsjs/go/main/App'
  import { S } from './store.svelte'
  import { ago, tone } from './util'
  import { X, Undo2, Trash2 } from '@lucide/svelte'

  let rels = $state<any[]>([]), err = $state(''), loaded = $state(false)
  let open = $state<any>(null), det = $state<any>(null), tab = $state('values'), hasHelm = $state(false)

  async function load() {
    try { rels = (await HelmReleases(S.cluster, S.ns)) ?? []; err = '' } catch (e) { err = String(e) }
    loaded = true
  }
  async function pick(r: any) {
    open = r; det = null; tab = 'values'
    try { det = await HelmDetail(S.cluster, r.namespace, r.name) } catch (e) { S.toast(String(e), 'err') }
  }
  async function rollback(h: any) {
    if (!(await S.ask(t('Rollback di {name} alla revisione {rev}?', { name: open.name, rev: h.revision }), t('Verrà eseguito `helm rollback`: Helm crea una nuova revisione con lo stato della scelta.'), 'Rollback'))) return
    try { await HelmRollback(S.cluster, open.namespace, open.name, h.revision); S.toast(t('{name}: rollback alla revisione {rev}', { name: open.name, rev: h.revision })); await load(); await pick(open) } catch (e) { S.toast(String(e), 'err') }
  }
  async function uninstall() {
    if (!(await S.ask(t('Disinstallare {name}?', { name: open.name }), t('Verrà eseguito `helm uninstall`: le risorse della release saranno eliminate dal cluster.'), t('Disinstalla'), true))) return
    try { await HelmUninstall(S.cluster, open.namespace, open.name); S.toast(t('{name} disinstallata', { name: open.name })); open = null; await load() } catch (e) { S.toast(String(e), 'err') }
  }
  const shown = $derived(rels.filter((r) => (r.name + r.chart + r.namespace + r.status).toLowerCase().includes(S.filter.toLowerCase())))
  $effect(() => { S.ns; load() })
  onMount(() => { HelmAvailable().then((v) => (hasHelm = v)); const t = setInterval(load, 15000); return () => clearInterval(t) })
</script>

<div class="hv">
  {#if err}<div class="err">{err}</div>{/if}
  <div class="row head"><span>Release</span><span>Namespace</span><span>Chart</span><span>App</span><span>Rev</span><span>{t('Stato')}</span><span>{t('Aggiornata')}</span></div>
  {#each shown as r (r.namespace + '/' + r.name)}
    <div class="row" class:sel={open?.name === r.name && open?.namespace === r.namespace} role="button" tabindex="0" onclick={() => pick(r)} onkeydown={(e) => e.key === 'Enter' && pick(r)}>
      <span class="n">{r.name}</span><span class="dim">{r.namespace}</span>
      <span class="mono">{r.chart}-{r.chartVersion}</span><span class="mono dim">{r.appVersion}</span><span class="mono">{r.revision}</span>
      <span><b class="pill {tone(r.status === 'deployed' ? 'Active' : r.status)}">{r.status}</b></span><span class="dim">{ago(r.updated)} {t('fa')}</span>
    </div>
  {/each}
  {#if loaded && !shown.length && !err}
    <div class="empty dim">{t('Nessuna release Helm trovata.')}<br /><span class="faint">{t('Sono lette dai Secret')} <span class="mono">helm.sh/release.v1</span> {t('(sola lettura).')}</span></div>
  {/if}

  {#if open}
    <div class="panel">
      <div class="ph"><b>{open.name}</b><span class="faint">{open.namespace} · rev {open.revision}</span><span style="flex:1"></span>
        {#if hasHelm}<button class="btn sm" onclick={() => (S.helmInstall = { release: open.name, ns: open.namespace, upgrade: true })}>{t('Aggiorna')}</button>{/if}
        {#if hasHelm}<button class="btn sm danger" onclick={uninstall}><Trash2 size={13} /> {t('Disinstalla')}</button>{/if}
        <button class="icon-btn" onclick={() => (open = null)}><X size={16} /></button></div>
      <div class="tabs">{#each [['values', 'Values'], ['manifest', 'Manifest'], ['notes', 'Note'], ['history', 'Storico']] as [k, l]}<button class:on={tab === k} onclick={() => (tab = k)}>{t(l)}</button>{/each}</div>
      <div class="pb">
        {#if !det}<div class="dim p">{t('Caricamento…')}</div>
        {:else if tab === 'values'}<pre class="mono">{det.values}</pre>
        {:else if tab === 'manifest'}<pre class="mono">{det.manifest}</pre>
        {:else if tab === 'notes'}<pre class="mono">{det.notes || '—'}</pre>
        {:else}
          {#each det.history as h}<div class="hr"><span class="mono">#{h.revision}</span><span class="mono grow">{h.chart}</span><b class="pill {tone(h.status === 'deployed' ? 'Active' : h.status)}">{h.status}</b><span class="faint">{ago(h.updated)} {t('fa')}</span>
            {#if hasHelm && h.revision !== open.revision}<button class="btn sm" onclick={() => rollback(h)}><Undo2 size={13} /> Rollback</button>{/if}</div>{/each}
          {#if !hasHelm}<div class="faint p">{t('Installa il comando')} <span class="mono">helm</span> {t('per abilitare rollback e disinstallazione da qui.')}</div>{/if}
        {/if}
      </div>
    </div>
  {/if}
</div>

<style>
  .hv { flex: 1; min-height: 0; overflow: auto; position: relative; }
  .row { display: grid; grid-template-columns: 1.6fr 1fr 1.8fr .8fr .4fr .9fr .9fr; gap: 12px; align-items: center; height: 36px; padding: 0 14px; border-bottom: 1px solid var(--line); cursor: pointer; }
  .row span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .row:not(.head):hover { background: var(--s1); } .row.sel { background: var(--s2); box-shadow: inset 2px 0 var(--accent); }
  .head { position: sticky; top: 0; z-index: 2; background: var(--bg); height: 34px; cursor: default; border-bottom-color: var(--line2); color: var(--faint); font-size: 11px; font-weight: 500; text-transform: uppercase; letter-spacing: .05em; }
  .n { font-weight: 500; }
  .empty { text-align: center; padding: 80px 0; line-height: 1.8; }
  .err { margin: 10px 14px; padding: 8px 12px; border: 1px solid var(--bad); border-radius: var(--r); color: var(--bad); }
  .panel { position: fixed; top: 46px; right: 0; bottom: 0; width: min(640px, 55%); background: var(--s1); border-left: 1px solid var(--line2); display: flex; flex-direction: column; box-shadow: -12px 0 32px #0008; z-index: 20; }
  .ph { display: flex; align-items: baseline; gap: 10px; padding: 10px 14px; border-bottom: 1px solid var(--line); }
  .tabs { display: flex; padding: 0 8px; border-bottom: 1px solid var(--line); }
  .tabs button { background: none; border: 0; padding: 8px 12px; color: var(--dim); border-bottom: 2px solid transparent; margin-bottom: -1px; }
  .tabs button.on { color: var(--text); border-bottom-color: var(--accent); font-weight: 500; }
  .pb { flex: 1; overflow: auto; } .p { padding: 16px; }
  pre { margin: 0; padding: 12px 16px; white-space: pre-wrap; word-break: break-word; background: var(--code); min-height: 100%; }
  .hr { display: flex; gap: 14px; align-items: center; padding: 9px 16px; border-bottom: 1px solid var(--line); } .grow { flex: 1; }
</style>
