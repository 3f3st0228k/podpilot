<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { structuredPatch } from 'diff'
  import { S } from '../core/store.svelte'

  const r = $derived(S.review!)
  const hunks = $derived(structuredPatch('a', 'b', r.before, r.after, '', '', { context: 3 }).hunks)
  const changed = $derived(hunks.reduce((n, h) => n + h.lines.filter((l) => l[0] === '+' || l[0] === '-').length, 0))
  function done(v: boolean) { r.resolve(v); S.review = null }
</script>

<div class="back" role="presentation" onclick={() => done(false)}>
  <div class="dlg card" role="dialog" tabindex="-1" onclick={(e) => e.stopPropagation()} onkeydown={(e) => e.key === 'Escape' && done(false)}>
    <div class="top"><b>{t('Verifica modifiche')}</b><span class="dim">{t('diff rispetto allo stato attuale nel cluster (dry-run lato server)')}</span></div>
    <div class="diff mono">
      {#each hunks as h}
        <div class="hh">@@ −{h.oldStart} +{h.newStart} @@</div>
        {#each h.lines as l}<div class="ln" class:add={l[0] === '+'} class:del={l[0] === '-'}><span class="sg">{l[0] === ' ' ? '' : l[0]}</span>{l.slice(1)}</div>{/each}
      {:else}<div class="dim empty">{t('Nessuna differenza: il salvataggio non cambierebbe nulla.')}</div>{/each}
    </div>
    <div class="acts">
      <span class="faint">{changed} {t('righe modificate')}</span><span style="flex:1"></span>
      <button class="btn" onclick={() => done(false)}>{t('Annulla')}</button>
      <button class="btn primary" onclick={() => done(true)} disabled={!changed}>{t('Applica')}</button>
    </div>
  </div>
</div>

<style>
  .back { position: fixed; inset: 0; z-index: 115; background: #000a; display: grid; place-items: center; }
  .dlg { width: min(820px, 92vw); max-height: 80vh; display: flex; flex-direction: column; background: var(--s1); border-color: var(--line2); box-shadow: 0 16px 48px #000c; }
  .top { display: flex; align-items: baseline; gap: 12px; padding: 12px 16px; border-bottom: 1px solid var(--line); }
  .diff { overflow: auto; flex: 1; background: var(--code); padding: 4px 0; line-height: 1.55; }
  .hh { color: var(--faint); padding: 6px 16px 2px; }
  .ln { white-space: pre; padding: 0 16px 0 0; color: var(--dim); display: flex; }
  .sg { width: 28px; text-align: center; flex: none; user-select: none; }
  .add { background: color-mix(in srgb, var(--ok) 11%, transparent); color: var(--ok); }
  .del { background: color-mix(in srgb, var(--bad) 11%, transparent); color: var(--bad); }
  .empty { padding: 28px; text-align: center; font-family: 'IBM Plex Sans', sans-serif; }
  .acts { display: flex; align-items: center; gap: 8px; padding: 10px 16px; border-top: 1px solid var(--line); }
</style>
