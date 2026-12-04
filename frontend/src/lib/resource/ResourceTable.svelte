<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { S, type Row } from '../core/store.svelte'
  import ContainerDots from './ContainerDots.svelte'
  import { STATUS_COLS, tone, cmp } from '../core/util'
  import { compile } from '../core/filter'
  import { P } from '../core/prefs.svelte'
  import { DeleteObject, RolloutRestart } from '../../../wailsjs/go/app/App'
  import { AlertTriangle, Inbox, Trash2, RotateCw, X } from '@lucide/svelte'

  const ROW = $derived(P.rowH)
  let sortCol = $state(-1), dir = $state(1)
  let top = $state(0), h = $state(600)

  const showNs = $derived(!!S.kind?.namespaced && S.ns === '')
  const cols = $derived(S.columns.map((c, i) => ({ ...c, i })).filter((c) => S.wide || c.priority === 0))
  const grid = $derived(
    '28px ' + (showNs ? 'minmax(110px,.9fr) ' : '') + cols.map((c, n) => (n === 0 ? 'minmax(200px,2.4fr)' : STATUS_COLS.has(c.name) ? 'minmax(150px,1.2fr)' : 'minmax(70px,1fr)')).join(' ')
  )

  const rows = $derived.by(() => {
    const keep = compile(S.filter, S.columns.map((c) => c.name))
    let r = S.filter.trim() ? S.rows.filter(keep) : [...S.rows]
    if (sortCol >= 0) r.sort((a, b) => dir * cmp(a.cells[sortCol] ?? '', b.cells[sortCol] ?? ''))
    else if (sortCol === -2) r.sort((a, b) => dir * a.namespace.localeCompare(b.namespace))
    return r
  })
  const start = $derived(Math.max(0, Math.floor(top / ROW) - 6))
  const end = $derived(Math.min(rows.length, start + Math.ceil(h / ROW) + 12))

  const key = (r: Row) => r.namespace + '/' + r.name
  const nChecked = $derived(Object.values(S.checked).filter(Boolean).length)
  const allOn = $derived(rows.length > 0 && rows.every((r) => S.checked[key(r)]))
  const statusIdx = $derived(S.columns.findIndex((c) => STATUS_COLS.has(c.name)))
  const bad = (r: Row) => statusIdx >= 0 && tone(r.cells[statusIdx] ?? '') === 'bad'
  const canRestart = $derived(['deployments', 'statefulsets', 'daemonsets'].includes(S.kind?.resource ?? ''))
  $effect(() => { S.visible = rows })

  function toggleAll() { const on = !allOn; const c = { ...S.checked }; for (const r of rows) c[key(r)] = on; S.checked = c }
  function picked() { return S.rows.filter((r) => S.checked[key(r)]) }
  async function bulk(label: string, fn: (r: Row) => Promise<unknown>, confirm?: string) {
    const sel = picked()
    if (confirm && !(await S.ask(confirm, sel.map((r) => r.name).slice(0, 8).join(', ') + (sel.length > 8 ? '…' : ''), t('Conferma'), true))) return
    let ok = 0
    for (const r of sel) { try { await fn(r); ok++ } catch (e) { S.toast(`${r.name}: ${e}`, 'err') } }
    S.toast(`${label}: ${ok}/${sel.length}`); S.checked = {}
  }
  function sort(i: number) { if (sortCol === i) dir = -dir; else { sortCol = i; dir = 1 } }
  const isSel = (r: Row) => S.selected?.name === r.name && S.selected?.ns === r.namespace
  function ready(v: string) { const m = /^(\d+)\/(\d+)$/.exec(v); return m ? (m[1] === m[2] ? '' : +m[1] === 0 ? 'bad' : 'warn') : '' }
  $effect(() => { S.ref; sortCol = -1; dir = 1 })
</script>

<div class="wrap">
  {#if nChecked}
    <div class="bulk">
      <b>{nChecked}</b> {nChecked === 1 ? t('selezionato') : t('selezionati')}
      <span style="flex:1"></span>
      {#if canRestart}<button class="btn sm" onclick={() => bulk(t('Restart avviato'), (r) => RolloutRestart(S.cluster, S.kind!.ref, r.namespace, r.name))}><RotateCw size={13} /> Restart</button>{/if}
      <button class="btn sm danger" onclick={() => bulk(t('Eliminati'), (r) => DeleteObject(S.cluster, S.kind!.ref, r.namespace, r.name), t('Eliminare {n} risorse?', { n: nChecked }))}><Trash2 size={13} /> {t('Elimina')}</button>
      <button class="icon-btn" onclick={() => (S.checked = {})}><X size={15} /></button>
    </div>
  {/if}
  {#if S.error}<div class="err"><AlertTriangle size={15} /> {S.error}</div>{/if}

  <div class="table" bind:clientHeight={h} onscroll={(e) => (top = e.currentTarget.scrollTop)}>
    {#if cols.length}
      <div class="row head" style:grid-template-columns={grid}>
        <input type="checkbox" checked={allOn} onchange={toggleAll} aria-label={t('Seleziona tutto')} />
        {#if showNs}<button onclick={() => sort(-2)}>Namespace{sortCol === -2 ? (dir > 0 ? ' ↑' : ' ↓') : ''}</button>{/if}
        {#each cols as c}
          <button onclick={() => sort(c.i)}>{c.name}{sortCol === c.i ? (dir > 0 ? ' ↑' : ' ↓') : ''}</button>
        {/each}
      </div>
      <div style:height="{start * ROW}px"></div>
      {#each rows.slice(start, end) as r (r.uid || r.namespace + '/' + r.name)}
        <div class="row" class:sel={isSel(r)} class:bad={bad(r)} style:grid-template-columns={grid} style:height="{ROW}px" role="button" tabindex="0"
          onclick={() => S.open(r)} onkeydown={(e) => e.key === 'Enter' && S.open(r)}>
          <input type="checkbox" checked={!!S.checked[key(r)]} onclick={(e) => e.stopPropagation()} onchange={() => (S.checked[key(r)] = !S.checked[key(r)])} />
          {#if showNs}<span class="dim">{r.namespace}</span>{/if}
          {#each cols as c, n}
            {@const v = r.cells[c.i] ?? ''}
            {#if STATUS_COLS.has(c.name)}
              <span><b class="pill {tone(v)}">{v}</b></span>
            {:else if c.name === 'Containers'}
              <span><ContainerDots value={v} /></span>
            {:else if c.name === 'Ready' && ready(v) !== undefined && /^\d+\/\d+$/.test(v)}
              <span class="t-{ready(v)}">{v}</span>
            {:else if c.name === 'Restarts' && parseInt(v) > 0}
              <span class="t-warn">{v}</span>
            {:else}
              <span class:name={n === 0} class:dim={n > 0 && c.name === 'Age'} title={v}>{v}</span>
            {/if}
          {/each}
        </div>
      {/each}
      <div style:height="{Math.max(0, rows.length - end) * ROW}px"></div>
    {/if}

    {#if S.loading}
      {#each Array(10) as _, i}<div class="skel" style:opacity={1 - i * 0.09}></div>{/each}
    {:else if !rows.length && !S.error}
      <div class="empty"><Inbox size={34} /><div>{S.filter ? 'Nessun risultato per il filtro' : 'Nessuna risorsa'}</div></div>
    {/if}
  </div>
</div>

<style>
  .wrap { flex: 1; min-height: 0; display: flex; flex-direction: column; }
  .table { flex: 1; overflow: auto; padding: 0 0 12px; }
  .row { display: grid; gap: 12px; align-items: center; padding: 0 14px; border-bottom: 1px solid var(--line); cursor: pointer; }
  .row span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .row span:has(> .pill) { display: flex; align-items: center; }
  .row:not(.head):hover { background: var(--s1); }
  .row.sel { background: var(--s2); box-shadow: inset 2px 0 var(--accent); }
  .row.bad:not(.sel) { box-shadow: inset 2px 0 color-mix(in srgb, var(--bad) 60%, transparent); }
  .head { position: sticky; top: 0; z-index: 2; background: var(--bg); height: 34px; cursor: default; border-bottom: 1px solid var(--line2); }
  .head button { background: none; border: 0; padding: 0; text-align: left; color: var(--faint); font-size: 11px; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .head button:hover { color: var(--text); }
  .bulk { display: flex; align-items: center; gap: 10px; padding: 6px 14px; background: var(--s2); border-bottom: 1px solid var(--line2); border-left: 2px solid var(--accent); }
  .name { font-weight: 500; }
  .t-warn { color: var(--warn); } .t-bad { color: var(--bad); }
  .err { margin: 10px 14px 0; padding: 8px 12px; border-radius: var(--r); display: flex; gap: 8px; align-items: center; color: var(--bad); border: 1px solid color-mix(in srgb, var(--bad) 40%, var(--line)); background: color-mix(in srgb, var(--bad) 7%, transparent); }
  .empty { display: grid; justify-items: center; gap: 8px; padding: 80px 0; color: var(--faint); }
  .skel { height: 1px; margin: 17px 14px; background: var(--line); }
</style>
