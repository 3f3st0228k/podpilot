<script lang="ts">
  import { t } from './lib/core/prefs.svelte'
  import { onMount, untrack } from 'svelte'
  import { S } from './lib/core/store.svelte'
  import Sidebar from './lib/shell/Sidebar.svelte'
  import Topbar from './lib/shell/Topbar.svelte'
  import ResourceTable from './lib/resource/ResourceTable.svelte'
  import Drawer from './lib/shell/Drawer.svelte'
  import Overview from './lib/views/Overview.svelte'
  import Forwards from './lib/views/Forwards.svelte'
  import HelmView from './lib/views/HelmView.svelte'
  import DiffDialog from './lib/resource/DiffDialog.svelte'
  import Topology from './lib/views/Topology.svelte'
  import Fleet from './lib/views/Fleet.svelte'
  import TerminalDock from './lib/resource/TerminalDock.svelte'
  import Titlebar from './lib/shell/Titlebar.svelte'
  import EventsView from './lib/views/EventsView.svelte'
  import StorageView from './lib/views/StorageView.svelte'
  import UnusedView from './lib/views/UnusedView.svelte'
  import History from './lib/views/History.svelte'
  import GitOps from './lib/views/GitOps.svelte'
  import Sizing from './lib/views/Sizing.svelte'
  import Security from './lib/views/Security.svelte'
  import CustomView from './lib/views/CustomView.svelte'
  import RbacView from './lib/views/RbacView.svelte'
  import CompareDialog from './lib/resource/CompareDialog.svelte'
  import HelmInstall from './lib/resource/HelmInstall.svelte'
  import Settings from './lib/shell/Settings.svelte'
  import Palette from './lib/shell/Palette.svelte'
  import ApplyDialog from './lib/resource/ApplyDialog.svelte'
  import Dialogs from './lib/shell/Dialogs.svelte'
  import { Loader, PlugZap } from '@lucide/svelte'
  import Logo from './lib/ui/Logo.svelte'
  import { explain } from './lib/core/errors'

  let top: Topbar
  onMount(() => { S.init() })
  // untrack: pushRecent reads and rewrites S.recent, which would re-trigger this effect forever
  $effect(() => { const s = S.selected; if (s) untrack(() => S.pushRecent(s)) })

  function key(e: KeyboardEvent) {
    const inField = ['INPUT', 'TEXTAREA', 'SELECT'].includes((e.target as HTMLElement).tagName) || (e.target as HTMLElement).closest('.cm-editor, .xterm')
    if (e.ctrlKey && e.key === '`') { e.preventDefault(); S.dock = !S.dock }
    else if ((e.ctrlKey || e.metaKey) && e.key === ',') { e.preventDefault(); S.settings = !S.settings }
    else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') { e.preventDefault(); S.palette = !S.palette }
    else if (e.key === '/' && !inField) { e.preventDefault(); top?.focus() }
    else if (e.key === 'Escape' && !S.palette && !S.applyOpen && !S.asking && !S.settings && S.selected && !inField) S.selected = null
  }
</script>

<svelte:window onkeydown={key} />

<div class="shell">
<Titlebar />
{#if S.prot}<div class="band {S.prot}">{S.prot === 'readonly' ? t('Sola lettura: le modifiche a {c} sono bloccate', { c: S.cluster }) : t('Cluster protetto: le azioni distruttive richiedono conferma scritta ({c})', { c: S.cluster })}</div>{/if}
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
          {#if explain(S.error)}<span class="dim">{t(explain(S.error)!.hint)}</span>{/if}
          <button class="btn" onclick={() => S.connect(S.cluster)}>{t('Riprova')}</button></div>
      {:else if S.view === 'overview'}<Overview />
      {:else if S.view === 'forwards'}<Forwards />
      {:else if S.view === 'helm'}<HelmView />
      {:else if S.view === 'topology'}<Topology />
      {:else if S.view === 'events'}<EventsView />
      {:else if S.view === 'storage'}<StorageView />
      {:else if S.view === 'unused'}<UnusedView />
      {:else if S.view === 'rbac'}<RbacView />
      {:else if S.view === 'history'}<History />
      {:else if S.view === 'gitops'}<GitOps />
      {:else if S.view === 'sizing'}<Sizing />
      {:else if S.view === 'security'}<Security />
      {:else if S.view === 'custom'}<CustomView />
      {:else}<ResourceTable />{/if}
      {#if S.selected}<Drawer />{/if}
    </div>
    {#if S.dock}<TerminalDock />{/if}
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
  .band { flex: none; padding: 3px 14px; font-size: 11.5px; font-weight: 500; color: var(--on-accent); background: var(--warn); }
  .band.readonly { background: var(--bad); color: #fff; }
  .app { display: flex; flex: 1; min-height: 0; background: var(--bg); }
  .main { flex: 1; min-width: 0; display: flex; flex-direction: column; }
  .content { flex: 1; min-height: 0; position: relative; display: flex; flex-direction: column; overflow: hidden; }
  .center { margin: auto; display: grid; justify-items: center; gap: 10px; text-align: center; max-width: 520px; color: var(--faint); }
  .center b { color: var(--text); font-size: 14px; font-weight: 600; } .err { color: var(--bad); word-break: break-word; }
</style>
