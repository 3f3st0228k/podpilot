<script lang="ts">
  import { onMount } from 'svelte'
  import { LocalShells } from '../../../wailsjs/go/app/App'
  import { S } from '../core/store.svelte'
  import { t } from '../core/prefs.svelte'
  import LocalTerminal from './LocalTerminal.svelte'
  import { Plus, X, SquareTerminal } from '@lucide/svelte'

  type Tab = { key: number; shell: string; name: string; cluster: string }
  let shells = $state<{ id: string; name: string }[]>([]), tabs = $state<Tab[]>([]), cur = $state(0), seq = 0, h = $state(300), pick = $state('')

  function add(id: string) {
    const sh = shells.find((s) => s.id === id)
    if (!sh) return
    const tab = { key: ++seq, shell: id, name: sh.name, cluster: S.cluster }
    tabs.push(tab); cur = tab.key
  }
  function close(k: number) {
    tabs = tabs.filter((x) => x.key !== k)
    if (cur === k) cur = tabs[tabs.length - 1]?.key ?? 0
    if (!tabs.length) S.dock = false
  }
  onMount(async () => {
    shells = (await LocalShells()) ?? []
    pick = shells[0]?.id ?? ''
    if (shells.length) add(shells[0].id); else S.toast(t('Nessuna shell trovata su questo computer.'), 'err')
  })

  // drag the top edge to resize
  function drag(e: PointerEvent) {
    const y0 = e.clientY, h0 = h
    const move = (m: PointerEvent) => (h = Math.max(120, Math.min(window.innerHeight * 0.75, h0 + (y0 - m.clientY))))
    const up = () => { window.removeEventListener('pointermove', move); window.removeEventListener('pointerup', up) }
    window.addEventListener('pointermove', move); window.addEventListener('pointerup', up)
  }
</script>

<div class="dock" style:height="{h}px">
  <div class="grip" role="separator" aria-orientation="horizontal" onpointerdown={drag}></div>
  <div class="bar">
    <SquareTerminal size={14} />
    {#each tabs as x (x.key)}
      <div class="tab" class:on={cur === x.key}>
        <button class="tl" onclick={() => (cur = x.key)} title={x.cluster}>{x.name}{#if x.cluster}<span class="faint"> · {x.cluster}</span>{/if}</button>
        <button class="icon-btn tx" title={t('Chiudi')} onclick={() => close(x.key)}><X size={12} /></button>
      </div>
    {/each}
    <select bind:value={pick} title={t('Shell per la nuova scheda')}>{#each shells as s}<option value={s.id}>{s.name}</option>{/each}</select>
    <button class="icon-btn" title={t('Nuova scheda')} onclick={() => add(pick)}><Plus size={15} /></button>
    <span style="flex:1"></span>
    <button class="icon-btn" title={t('Chiudi il terminale')} onclick={() => (S.dock = false)}><X size={15} /></button>
  </div>
  <div class="body">
    {#each tabs as x (x.key)}
      <div class="pane" class:hide={cur !== x.key}><LocalTerminal shellId={x.shell} cluster={x.cluster} active={cur === x.key} /></div>
    {/each}
  </div>
</div>

<style>
  .dock { position: relative; flex: none; display: flex; flex-direction: column; border-top: 1px solid var(--line2); background: var(--s1); min-height: 0; }
  .grip { position: absolute; left: 0; right: 0; top: -3px; height: 6px; cursor: ns-resize; z-index: 5; }
  .bar { display: flex; align-items: center; gap: 6px; padding: 0 8px; height: 32px; border-bottom: 1px solid var(--line); color: var(--faint); font-size: 12px; flex: none; }
  .bar select { padding: 2px 6px; max-width: 170px; }
  .tab { display: flex; align-items: center; border: 1px solid transparent; border-radius: var(--r); } .tab.on { background: var(--s3); border-color: var(--line2); }
  .tl { background: none; border: 0; padding: 4px 6px 4px 10px; color: var(--dim); } .tab.on .tl { color: var(--text); }
  .tx { width: 20px; height: 20px; margin-right: 3px; }
  .body { flex: 1; min-height: 0; position: relative; }
  .pane { position: absolute; inset: 0; } .pane.hide { visibility: hidden; pointer-events: none; }
</style>
