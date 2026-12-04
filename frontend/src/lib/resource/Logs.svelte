<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { onMount, tick } from 'svelte'
  import { PodContainers, StreamLogs, StreamLogsBySelector, StopLogs, SaveText } from '../../../wailsjs/go/app/App'
  import { EventsOn } from '../../../wailsjs/runtime/runtime'
  import { S, type Sel } from '../core/store.svelte'
  import { Search, WrapText, Copy, Pause, Play, Trash2, Download } from '@lucide/svelte'

  let { sel, selector = '' }: { sel: Sel; selector?: string } = $props()
  const MAX = 20000, SHOW = 3000
  let containers = $state<string[]>([]), container = $state('')
  let tail = $state(500), follow = $state(true), previous = $state(false), timestamps = $state(false), wrap = $state(false)
  let paused = $state(false), held = $state<string[]>([]), stick = $state(true)
  let q = $state(''), lines = $state<string[]>([]), ended = $state(''), box: HTMLDivElement
  let id = '', off: (() => void) | null = null

  const ANSI = /\x1b\[[0-9;]*[A-Za-z]/g
  const shown = $derived.by(() => {
    const t = q.toLowerCase()
    const f = t ? lines.filter((l) => l.toLowerCase().includes(t)) : lines
    return f.length > SHOW ? f.slice(-SHOW) : f
  })
  const lvl = (l: string) => /\b(error|fatal|panic|exception)\b/i.test(l) ? 'e' : /\b(warn|warning)\b/i.test(l) ? 'w' : ''

  async function start() {
    stop(); lines = []; held = []; ended = ''; stick = true
    if (!selector && !container) return
    try {
      id = selector
        ? await StreamLogsBySelector(S.cluster, sel.ns, selector, tail, follow, timestamps)
        : await StreamLogs(S.cluster, sel.ns, sel.name, container, tail, follow, previous, timestamps)
      off = EventsOn('log:' + id, async (d: any) => {
        if (d.end) { ended = d.error ?? 'stream terminato'; return }
        const nl = (d.lines as string[]).map((l) => l.replace(ANSI, ''))
        if (paused) { held = [...held, ...nl].slice(-MAX); return } // keep them: pausing must not lose output
        add(nl)
      })
    } catch (e) { ended = String(e) }
  }
  async function add(nl: string[]) {
    lines = lines.length + nl.length > MAX ? [...lines, ...nl].slice(-MAX) : [...lines, ...nl]
    if (stick) { await tick(); down() }
  }
  const down = () => { if (box) box.scrollTop = box.scrollHeight }
  // reading older lines turns auto-scroll off; reaching the bottom again turns it back on
  const onscroll = () => { stick = box.scrollHeight - box.scrollTop - box.clientHeight < 24 }
  function togglePause() { paused = !paused; if (!paused && held.length) { const h = held; held = []; add(h) } }
  function stop() { off?.(); off = null; if (id) StopLogs(id); id = '' }

  onMount(() => {
    if (selector) return stop
    PodContainers(S.cluster, sel.ns, sel.name).then((c) => { containers = c ?? []; container = c?.[c.length - 1] ?? ''; })
    return stop
  })
  $effect(() => { container; tail; follow; previous; timestamps; if (container || selector) start() })
  // each pod of a merged stream gets a stable hue
  const pfx = /^\[([^\]]+)\] /
  function hue(l: string) {
    const m = pfx.exec(l); if (!m) return ''
    let h = 0; for (const ch of m[1].split('/')[0]) h = (h * 31 + ch.charCodeAt(0)) % 360
    return `hsl(${h} 70% 68%)`
  }
  async function save() {
    try { const p = await SaveText(`${sel.name}-logs.txt`, shown.join('\n')); if (p) S.toast('Salvato in ' + p) } catch (e) { S.toast(String(e), 'err') }
  }
  async function copy() { await navigator.clipboard.writeText(shown.join('\n')); S.toast('Log copiati') }
</script>

<div class="logs">
  <div class="bar">
    {#if selector}<span class="pill ok">{t('tutti i pod')}</span>{:else}<select bind:value={container}>{#each containers as c}<option>{c}</option>{/each}</select>{/if}
    <select bind:value={tail}>
      <option value={100}>{t('100 righe')}</option><option value={500}>500</option><option value={2000}>2000</option><option value={0}>{t('tutte')}</option>
    </select>
    <div class="search"><Search size={13} /><input placeholder={t('Filtra log')} bind:value={q} /></div>
    <label><input type="checkbox" bind:checked={follow} /> follow</label>
    <label><input type="checkbox" bind:checked={timestamps} /> timestamp</label>
    {#if !selector}<label><input type="checkbox" bind:checked={previous} /> {t('precedente')}</label>{/if}
    <span class="grow"></span>
    <button class="icon-btn" class:on={paused} title={paused ? 'Riprendi' : 'Pausa'} onclick={togglePause}>{#if paused}<Play size={15} />{:else}<Pause size={15} />{/if}</button>
    <button class="icon-btn" class:on={wrap} title={t('A capo')} onclick={() => (wrap = !wrap)}><WrapText size={15} /></button>
    <button class="icon-btn" title={t('Copia')} onclick={copy}><Copy size={15} /></button>
    <button class="icon-btn" title={t('Salva su file')} onclick={save}><Download size={15} /></button>
    <button class="icon-btn" title={t('Svuota')} onclick={() => (lines = [])}><Trash2 size={15} /></button>
  </div>
  <div class="out mono" class:wrap bind:this={box} {onscroll}>
    {#each shown as l}{@const c = selector ? hue(l) : ''}<div class="l {lvl(l)}">{#if c}<span style:color={c}>{pfx.exec(l)?.[0]}</span>{l.replace(pfx, '')}{:else}{l}{/if}</div>{/each}
    {#if ended}<div class="end">— {ended} —</div>{/if}
  </div>
  {#if !stick}<button class="btn sm jump" onclick={() => { stick = true; down() }}>↓ {t('Vai in fondo')}</button>{/if}
  <div class="foot faint">{lines.length} {t('righe')}{paused && held.length ? ' · ' + t('{n} in attesa', { n: held.length }) : ''}{q ? ' · ' + t('{n} filtrate', { n: shown.length }) : ''}</div>
</div>

<style>
  .logs { position: relative; display: flex; flex-direction: column; height: 100%; min-height: 0; }
  .bar { display: flex; align-items: center; gap: 10px; padding: 6px 12px; border-bottom: 1px solid var(--line); flex-wrap: wrap; font-size: 12px; }
  .bar select { padding: 3px 6px; }
  .bar label { display: flex; gap: 5px; align-items: center; color: var(--dim); }
  .grow { flex: 1; }
  .search { display: flex; align-items: center; gap: 5px; color: var(--faint); background: var(--s2); border: 1px solid var(--line2); border-radius: var(--r); padding: 0 8px; }
  .search input { border: 0; background: none; padding: 3px 0; width: 130px; }
  .out { flex: 1; overflow: auto; padding: 6px 12px; background: var(--code); line-height: 1.55; }
  .l { white-space: pre; color: var(--code-text); } .wrap .l { white-space: pre-wrap; word-break: break-all; }
  .l.e { color: var(--bad); } .l.w { color: var(--warn); }
  .jump { position: absolute; right: 18px; bottom: 32px; }
  .end { color: var(--faint); text-align: center; padding: 10px; }
  .foot { padding: 3px 12px; font-size: 11px; border-top: 1px solid var(--line); font-family: var(--mono); }
</style>
