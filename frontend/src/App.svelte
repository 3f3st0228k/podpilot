<script lang="ts">
  import { t } from './lib/prefs.svelte'
  import { onMount } from 'svelte'
  import { S } from './lib/store.svelte'
  import Sidebar from './lib/Sidebar.svelte'
  import Topbar from './lib/Topbar.svelte'
  import ResourceTable from './lib/ResourceTable.svelte'
  import Drawer from './lib/Drawer.svelte'
  import Overview from './lib/Overview.svelte'
  import Forwards from './lib/Forwards.svelte'
  import HelmView from './lib/HelmView.svelte'
  import DiffDialog from './lib/DiffDialog.svelte'
  import Topology from './lib/Topology.svelte'
  import Fleet from './lib/Fleet.svelte'
  import Titlebar from './lib/Titlebar.svelte'
  import EventsView from './lib/EventsView.svelte'
  import StorageView from './lib/StorageView.svelte'
  import UnusedView from './lib/UnusedView.svelte'
  import RbacView from './lib/RbacView.svelte'
  import CompareDialog from './lib/CompareDialog.svelte'
  import HelmInstall from './lib/HelmInstall.svelte'
  import Settings from './lib/Settings.svelte'
  import Palette from './lib/Palette.svelte'
  import ApplyDialog from './lib/ApplyDialog.svelte'
  import Dialogs from './lib/Dialogs.svelte'
  import { Loader, PlugZap } from '@lucide/svelte'
  import Logo from './lib/Logo.svelte'

  let top: Topbar
  onMount(() => { S.init() })
  $effect(() => { if (S.selected) S.pushRecent(S.selected) })

  function key(e: KeyboardEvent) {
    const inField = ['INPUT', 'TEXTAREA', 'SELECT'].includes((e.target as HTMLElement).tagName) || (e.target as HTMLElement).closest('.cm-editor, .xterm')
    if ((e.ctrlKey || e.metaKey) && e.key === ',') { e.preventDefault(); S.settings = !S.settings }
    else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') { e.preventDefault(); S.palette = !S.palette }
    else if (e.key === '/' && !inField) { e.preventDefault(); top?.focus() }
    else if (e.key === 'Escape' && !S.palette && !S.applyOpen && !S.asking && !S.settings && S.selected && !inField) S.selected = null
  }
</script>

<svelte:window onkeydown={key} />

<div class="shell">
<Titlebar />
<div class="app">
  <Sidebar />
  <section class="main">
    <Topbar bind:this={top} />
    <div class="content">
      {#if S.view === 'fleet'}<Fleet />
      {:else if S.connecting}
        <div class="center dim"><Logo size={64} /><span><Loader class="spin" size={14} /> {t('Connessione a')} {S.cluster}…</span></div>
      {:else if !S.contexts.length}
        <div class="center"><PlugZap size={34} /><b>{t('Nessun cluster trovato')}</b><span class="dim">{t('Aggiungi un contesto a ~/.kube/config o imposta KUBECONFIG, poi riavvia PodPilot.')}</span></div>
      {:else if S.error && !S.kinds.length}
        <div class="center"><PlugZap size={34} style="color:var(--bad)" /><b>{t('Impossibile connettersi a')} {S.cluster}</b><span class="dim err">{S.error}</span>
          <button class="btn" onclick={() => S.connect(S.cluster)}>{t('Riprova')}</button></div>
      {:else if S.view === 'overview'}<Overview />
      {:else if S.view === 'forwards'}<Forwards />
      {:else if S.view === 'helm'}<HelmView />
      {:else if S.view === 'topology'}<Topology />
      {:else if S.view === 'events'}<EventsView />
      {:else if S.view === 'storage'}<StorageView />
      {:else if S.view === 'unused'}<UnusedView />
      {:else if S.view === 'rbac'}<RbacView />
      {:else}<ResourceTable />{/if}
      {#if S.selected}<Drawer />{/if}
    </div>
  </section>
</div>
</div>

{#if S.palette}<Palette />{/if}
{#if S.applyOpen}<ApplyDialog />{/if}
{#if S.review}<DiffDialog />{/if}
{#if S.compare}<CompareDialog />{/if}
{#if S.helmInstall}<HelmInstall />{/if}
{#if S.settings}<Settings />{/if}
<Dialogs />

<style>
  .shell { display: flex; flex-direction: column; height: 100%; }
  .app { display: flex; flex: 1; min-height: 0; background: var(--bg); }
  .main { flex: 1; min-width: 0; display: flex; flex-direction: column; }
  .content { flex: 1; min-height: 0; position: relative; display: flex; flex-direction: column; overflow: hidden; }
  .center { margin: auto; display: grid; justify-items: center; gap: 10px; text-align: center; max-width: 520px; color: var(--faint); }
  .center b { color: var(--text); font-size: 14px; font-weight: 600; } .err { color: var(--bad); word-break: break-word; }
</style>
