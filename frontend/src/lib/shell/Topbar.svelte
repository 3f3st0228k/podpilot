<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { S } from '../core/store.svelte'
  import { Search, Command, Plus, Columns3, X, Download, Bookmark, Link2 } from '@lucide/svelte'
  import { SaveText } from '../../../wailsjs/go/app/App'
  import FilterMenu from '../resource/FilterMenu.svelte'
  let input = $state<HTMLInputElement>()
  export function focus() { input?.focus() }
  async function exportCsv() {
    try { const p = await SaveText(`${S.kind?.resource ?? 'export'}.csv`, S.csv()); if (p) S.toast('Salvato in ' + p) } catch (e) { S.toast(String(e), 'err') }
  }
  // the webview has no window.prompt: name = cluster + page (+ filter), saving again replaces it
  function saveView() {
    const name = [S.cluster, title, S.filter].filter(Boolean).join(' · ')
    S.saveView(name); S.toast(t('Vista salvata: {n}', { n: name }))
  }
  const copyLink = () => navigator.clipboard.writeText(S.link()).then(() => S.toast(t('Link copiato')))
  const title = $derived(
    S.view === 'overview' ? 'Overview' : S.view === 'forwards' ? 'Port forward' : S.view === 'helm' ? 'Helm' : S.view === 'topology' ? 'Mappa' : S.view === 'fleet' ? 'Flotta' : S.view === 'events' ? 'Eventi' : S.view === 'storage' ? 'Storage' : S.view === 'unused' ? 'Risorse inutilizzate' : S.view === 'rbac' ? 'Permessi (RBAC)' : S.view === 'history' ? 'Cronologia' : S.view === 'gitops' ? 'GitOps' : S.view === 'sizing' ? 'Dimensionamento' : S.view === 'security' ? 'Sicurezza' : S.view === 'custom' ? S.custom : S.kind?.kind ?? ''
  )
</script>

<header>
  <div class="crumb"><span class="dim">{S.cluster}</span><span class="faint">/</span><b>{title}</b>
    {#if S.view === 'resource' && !S.loading}<span class="count">{S.rows.length}</span>{/if}
  </div>

  <div class="grow"></div>

  {#if ['topology', 'events', 'unused', 'storage', 'rbac', 'sizing', 'security', 'custom'].includes(S.view)}
    <select value={S.ns} onchange={(e) => S.setNs(e.currentTarget.value)}>
      <option value="">{t('Tutti i namespace')}</option>
      {#each S.namespaces as n}<option value={n}>{n}</option>{/each}
    </select>
  {/if}
  {#if S.view === 'resource' || S.view === 'helm'}
    <div class="search">
      <Search size={14} />
      <input bind:this={input} placeholder={t('Filtra…  ( / )')} bind:value={S.filter} />
      {#if S.filter}<button class="icon-btn" style="width:20px;height:20px" onclick={() => (S.filter = '')}><X size={12} /></button>{/if}
    </div>
    {#if S.view === 'resource'}<FilterMenu />{/if}
    {#if S.view === 'helm' || S.kind?.namespaced}
      <select value={S.ns} onchange={(e) => S.setNs(e.currentTarget.value)}>
        <option value="">{t('Tutti i namespace')}</option>
        {#each S.namespaces as n}<option value={n}>{n}</option>{/each}
      </select>
    {/if}
    {#if S.view === 'resource'}<button class="icon-btn" title={t('Esporta CSV')} onclick={exportCsv} disabled={!S.visible.length}><Download size={16} /></button>
    <button class="icon-btn" class:on={S.wide} title={t('Mostra tutte le colonne')} onclick={() => (S.wide = !S.wide)}><Columns3 size={16} /></button>{/if}
  {/if}
  {#if S.view === 'helm'}<button class="btn sm" onclick={() => (S.helmInstall = { release: '', ns: S.ns, upgrade: false })}><Plus size={14} /> {t('Installa chart')}</button>{/if}
  <button class="icon-btn" title={t('Salva vista')} onclick={saveView} disabled={!S.cluster}><Bookmark size={16} /></button>
  <button class="icon-btn" title={t('Copia link podpilot://')} onclick={copyLink} disabled={!S.cluster}><Link2 size={16} /></button>
  <button class="btn sm" onclick={() => (S.applyOpen = true)} disabled={!S.cluster}><Plus size={14} /> Apply YAML</button>
  <button class="btn sm ghost" onclick={() => (S.palette = true)}><Command size={14} /> <span class="kbd">Ctrl K</span></button>
</header>

<style>
  header { display: flex; align-items: center; gap: 8px; padding: 0 14px; height: 46px; border-bottom: 1px solid var(--line); flex: none; }
  .crumb { display: flex; align-items: center; gap: 8px; font-size: 13.5px; min-width: 0; }
  .crumb b { font-weight: 600; }
  .count { font-size: 11px; font-family: var(--mono); color: var(--dim); border: 1px solid var(--line2); padding: 0 6px; border-radius: 3px; }
  .grow { flex: 1; }
  .search { display: flex; align-items: center; gap: 6px; background: var(--s2); border: 1px solid var(--line2); border-radius: var(--r); padding: 0 8px; color: var(--faint); }
  .search:focus-within { border-color: var(--accent); color: var(--accent); }
  .search input { border: 0; background: none; width: 210px; padding: 5px 2px; }
</style>
