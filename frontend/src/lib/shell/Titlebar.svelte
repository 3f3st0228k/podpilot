<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { S } from '../core/store.svelte'
  import Logo from '../ui/Logo.svelte'
  import { Minus, Square, Copy, X, Settings2, Bell, AppWindow, SquareTerminal } from '@lucide/svelte'
  import { WindowMinimise, WindowToggleMaximise, WindowIsMaximised, Quit } from '../../../wailsjs/runtime/runtime'
  import { NewWindow } from '../../../wailsjs/go/app/App'
  import { ago } from '../core/util'

  let max = $state(false), bell = $state(false)
  const toggleBell = () => { bell = !bell; if (bell) S.unread = 0 }
  const sync = () => WindowIsMaximised().then((m) => (max = m)).catch(() => {})
  const toggle = () => { WindowToggleMaximise(); setTimeout(sync, 150) }
</script>

<svelte:window onresize={sync} />

<div class="tb" role="presentation" ondblclick={toggle}>
  <div class="brand"><Logo size={18} /><span>PodPilot</span></div>
  <div class="grow"></div>
  <div class="ctl" role="presentation" ondblclick={(e) => e.stopPropagation()}>
    <button class:on={S.dock} title="{t('Terminale')} (Ctrl+&#96;)" onclick={() => (S.dock = !S.dock)}><SquareTerminal size={14} /></button>
    <button class:on={bell} title={t('Allarmi')} onclick={toggleBell} class="bellb"><Bell size={14} />{#if S.unread}<i>{S.unread}</i>{/if}</button>
    <button title={t('Nuova finestra')} onclick={() => NewWindow(S.cluster).catch((e) => S.toast(String(e), 'err'))}><AppWindow size={14} /></button>
    <button class:on={S.settings} title="{t('Impostazioni')} (Ctrl+,)" onclick={() => (S.settings = !S.settings)}><Settings2 size={14} /></button>
    <span class="sep"></span>
    <button title={t('Riduci a icona')} onclick={() => WindowMinimise()}><Minus size={14} /></button>
    <button title={max ? t('Ripristina') : t('Ingrandisci')} onclick={toggle}>{#if max}<Copy size={12} />{:else}<Square size={12} />{/if}</button>
    <button class="x" title={t('Chiudi')} onclick={() => Quit()}><X size={15} /></button>
  </div>
</div>
{#if bell}
  <div class="pop card" role="presentation">
    <div class="ph"><b>{t('Allarmi')}</b><span class="faint">{S.cluster}</span></div>
    {#each S.alerts as a}
      <button class="al" onclick={() => { bell = false; a.kind === 'Pod' ? S.openByRef(S.cluster, 'v1/pods', a.namespace, a.name) : S.openByRef(S.cluster, 'v1/nodes', '', a.name) }}>
        <span class="pill bad">{a.message}</span><span class="mono nm">{a.name}</span><span class="faint">{ago(a.time)}</span>
      </button>
    {:else}<div class="faint em">{t('Nessun allarme da quando sei connesso.')}</div>{/each}
  </div>
{/if}

<style>
  .tb { display: flex; align-items: center; height: 34px; flex: none; background: var(--s1); border-bottom: 1px solid var(--line); --wails-draggable: drag; user-select: none; }
  .brand { display: flex; align-items: center; gap: 8px; padding-left: 12px; font-size: 12px; font-weight: 600; letter-spacing: .02em; color: var(--dim); }
  .grow { flex: 1; }
  .ctl { display: flex; align-items: stretch; height: 100%; --wails-draggable: no-drag; }
  .ctl button { width: 42px; display: grid; place-items: center; background: none; border: 0; border-radius: 0; color: var(--dim); }
  .ctl button:hover { background: var(--s3); color: var(--text); }
  .ctl button.on { color: var(--accent); }
  .ctl button.x:hover { background: var(--bad); color: #fff; }
  .bellb { position: relative; } .bellb i { position: absolute; top: 5px; right: 8px; min-width: 14px; height: 14px; border-radius: 7px; background: var(--bad); color: #fff; font: 600 9px/14px var(--mono); text-align: center; }
  .pop { position: fixed; top: 36px; right: 100px; width: 360px; max-height: 360px; overflow: auto; z-index: 120; background: var(--s2); border-color: var(--line2); box-shadow: 0 8px 24px #0009; padding: 4px; }
  .ph { display: flex; gap: 8px; padding: 6px 8px; align-items: baseline; } .em { padding: 14px 10px; }
  .al { display: flex; gap: 10px; align-items: center; width: 100%; background: none; border: 0; padding: 6px 8px; text-align: left; border-radius: 3px; } .al:hover { background: var(--s4); }
  .nm { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .sep { width: 1px; margin: 9px 6px; background: var(--line2); }
</style>
