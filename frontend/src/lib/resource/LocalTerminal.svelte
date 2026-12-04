<script lang="ts">
  import { onMount } from 'svelte'
  import { Terminal } from '@xterm/xterm'
  import { FitAddon } from '@xterm/addon-fit'
  import { StartLocalShell, LocalInput, LocalResize, StopLocal } from '../../../wailsjs/go/app/App'
  import { EventsOn } from '../../../wailsjs/runtime/runtime'
  import { S } from '../core/store.svelte'
  import { P, t } from '../core/prefs.svelte'
  import { RotateCw } from '@lucide/svelte'

  let { shellId, cluster, active }: { shellId: string; cluster: string; active: boolean } = $props()
  let host: HTMLDivElement, closed = $state(false)
  let term: Terminal = $state.raw(undefined as any), fit: FitAddon, id = '', off: (() => void) | null = null

  const DARK = { background: '#080a0d', foreground: '#c9ced8', cursor: '#5b8def', selectionBackground: '#5b8def44' }
  const LIGHT = { background: '#f4f5f8', foreground: '#2b3140', cursor: '#2f6fe0', selectionBackground: '#2f6fe033' }
  $effect(() => { const th = P.resolved === 'dark' ? DARK : LIGHT; if (term) term.options.theme = th })
  $effect(() => { if (active && term) { try { fit.fit() } catch {} term.focus() } }) // refit when the tab becomes visible

  async function start() {
    stop(); closed = false; term.reset()
    try {
      fit.fit()
      id = await StartLocalShell(cluster, shellId, term.cols, term.rows)
      off = EventsOn('local:' + id, (d: any) => {
        if (d.data) term.write(Uint8Array.from(atob(d.data), (c) => c.charCodeAt(0)))
        if (d.end) { closed = true; term.writeln(`\r\n\x1b[90m[${t('sessione chiusa')}]\x1b[0m`) }
      })
    } catch (e) { closed = true; term.writeln(`\x1b[31m${e}\x1b[0m`); S.toast(String(e), 'err') }
  }
  function stop() { off?.(); off = null; if (id) StopLocal(id); id = '' }

  onMount(() => {
    term = new Terminal({ fontFamily: 'IBM Plex Mono, monospace', fontSize: 13, cursorBlink: true, allowProposedApi: true, theme: P.resolved === 'dark' ? DARK : LIGHT })
    term.attachCustomKeyEventHandler((e) => {
      if (e.type !== 'keydown' || !e.ctrlKey) return true
      const k = e.key.toLowerCase()
      if (k === 'c' && (e.shiftKey || term.hasSelection())) { navigator.clipboard.writeText(term.getSelection()); return false }
      if (k === 'v' && e.shiftKey) { navigator.clipboard.readText().then((x) => term.paste(x)); return false }
      return true
    })
    fit = new FitAddon(); term.loadAddon(fit); term.open(host)
    term.onData((d) => id && LocalInput(id, d))
    term.onResize(({ cols, rows }) => id && LocalResize(id, cols, rows))
    const ro = new ResizeObserver(() => { if (host.offsetParent) try { fit.fit() } catch {} }); ro.observe(host)
    start()
    return () => { ro.disconnect(); stop(); term.dispose() }
  })
</script>

<div class="lt">
  <div class="host" bind:this={host}></div>
  {#if closed}<button class="btn sm re" onclick={start}><RotateCw size={13} /> {t('Riavvia')}</button>{/if}
</div>

<style>
  .lt { position: relative; height: 100%; background: var(--code); }
  .host { height: 100%; padding: 6px 0 2px 10px; box-sizing: border-box; }
  .re { position: absolute; right: 12px; top: 8px; }
</style>
