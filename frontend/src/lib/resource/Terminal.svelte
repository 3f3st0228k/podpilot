<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { onMount } from 'svelte'
  import { Terminal } from '@xterm/xterm'
  import { FitAddon } from '@xterm/addon-fit'
  import { PodContainers, StartExec, ExecInput, ExecResize, StopExec, AddDebugContainer } from '../../../wailsjs/go/app/App'
  import { EventsOn } from '../../../wailsjs/runtime/runtime'
  import { S, type Sel } from '../core/store.svelte'
  import { P } from '../core/prefs.svelte'
  import { RotateCw, Bug } from '@lucide/svelte'

  let { sel }: { sel: Sel } = $props()
  let host: HTMLDivElement
  let containers = $state<string[]>([]), container = $state('')
  let closed = $state(false), dbgOpen = $state(false), dbgImage = $state('busybox:1.36'), dbgBusy = $state(false)
  let term: Terminal = $state.raw(undefined as any), fit: FitAddon, id = '', off: (() => void) | null = null

  async function connect() {
    disconnect(); closed = false; term.reset()
    try {
      id = await StartExec(S.cluster, sel.ns, sel.name, container)
      off = EventsOn('exec:' + id, (d: any) => {
        if (d.data) term.write(Uint8Array.from(atob(d.data), (c) => c.charCodeAt(0)))
        if (d.end) { closed = true; term.writeln(`\r\n\x1b[90m[sessione chiusa${d.error ? ': ' + d.error : ''}]\x1b[0m`) }
      })
      fit.fit(); ExecResize(id, term.cols, term.rows); term.focus()
    } catch (e) { closed = true; term.writeln(`\x1b[31m${e}\x1b[0m`) }
  }
  // ephemeral container: a shell even when the image has none (distroless); shares the target's processes
  async function debug() {
    dbgBusy = true
    try {
      const name = await AddDebugContainer(S.cluster, sel.ns, sel.name, container, dbgImage)
      containers = (await PodContainers(S.cluster, sel.ns, sel.name)) ?? containers
      container = name; dbgOpen = false; connect()
    } catch (e) { S.toast(String(e), 'err') }
    dbgBusy = false
  }
  function disconnect() { off?.(); off = null; if (id) StopExec(id); id = '' }

  $effect(() => {
    const dark = P.resolved === 'dark'
    if (term) term.options.theme = dark
      ? { background: '#080a0d', foreground: '#c9ced8', cursor: '#5b8def', selectionBackground: '#5b8def44' }
      : { background: '#f4f5f8', foreground: '#2b3140', cursor: '#2f6fe0', selectionBackground: '#2f6fe033' }
  })

  onMount(() => {
    term = new Terminal({
      fontFamily: 'IBM Plex Mono, monospace', fontSize: 13, cursorBlink: true, allowProposedApi: true,
      theme: P.resolved === 'dark'
        ? { background: '#080a0d', foreground: '#c9ced8', cursor: '#5b8def', selectionBackground: '#5b8def44' }
        : { background: '#f4f5f8', foreground: '#2b3140', cursor: '#2f6fe0', selectionBackground: '#2f6fe033' },
    })
    // Ctrl+C copies when something is selected (otherwise it is SIGINT), Ctrl+Shift+C/V always copy/paste
    term.attachCustomKeyEventHandler((e) => {
      if (e.type !== 'keydown' || !e.ctrlKey) return true
      const k = e.key.toLowerCase()
      if ((k === 'c' && (e.shiftKey || term.hasSelection())) ) { navigator.clipboard.writeText(term.getSelection()); return false }
      if (k === 'v' && e.shiftKey) { navigator.clipboard.readText().then((x) => term.paste(x)); return false }
      return true
    })
    fit = new FitAddon(); term.loadAddon(fit); term.open(host); fit.fit()
    term.onData((d) => id && ExecInput(id, d))
    term.onResize(({ cols, rows }) => id && ExecResize(id, cols, rows))
    const ro = new ResizeObserver(() => { try { fit.fit() } catch {} }); ro.observe(host)
    PodContainers(S.cluster, sel.ns, sel.name).then((c) => { containers = c ?? []; container = c?.[c.length - 1] ?? ''; connect() })
    return () => { ro.disconnect(); disconnect(); term.dispose() }
  })
</script>

<div class="t">
  <div class="bar">
    <select bind:value={container} onchange={connect}>{#each containers as c}<option>{c}</option>{/each}</select>
    <span class="faint">{t('bash / sh nel container')}</span>
    <button class="btn sm" onclick={() => (dbgOpen = !dbgOpen)} title={t('Container di debug effimero')}><Bug size={13} /> Debug</button>
    {#if dbgOpen}<input class="mono" bind:value={dbgImage} style="width:190px" title={t('Immagine del container di debug')} />
      <button class="btn sm primary" onclick={debug} disabled={dbgBusy || !dbgImage}>{dbgBusy ? t('Avvio…') : t('Avvia')}</button>{/if}
    <span style="flex:1"></span>
    {#if closed}<button class="btn sm" onclick={connect}><RotateCw size={13} /> {t('Riconnetti')}</button>{/if}
  </div>
  <div class="host" bind:this={host}></div>
</div>

<style>
  .t { display: flex; flex-direction: column; height: 100%; min-height: 0; background: var(--code); }
  .bar { display: flex; align-items: center; gap: 10px; padding: 6px 12px; border-bottom: 1px solid var(--line); background: var(--s1); font-size: 12px; }
  .bar select { padding: 3px 6px; }
  .host { flex: 1; min-height: 0; padding: 8px 0 4px 12px; }
</style>
