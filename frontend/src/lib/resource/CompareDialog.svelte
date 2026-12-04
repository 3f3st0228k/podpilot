<script lang="ts">
  import { structuredPatch } from 'diff'
  import { ObjectForCompare } from '../../../wailsjs/go/app/App'
  import { S } from '../core/store.svelte'
  import { t } from '../core/prefs.svelte'

  const sel = $derived(S.compare!)
  let other = $state(''), a = $state(''), b = $state(''), err = $state(''), busy = $state(false)
  const choices = $derived(S.contexts.filter((c) => c !== S.cluster))
  async function run() {
    busy = true; err = ''; a = b = ''
    try {
      ;[a, b] = await Promise.all([ObjectForCompare(S.cluster, sel.ref, sel.ns, sel.name), ObjectForCompare(other, sel.ref, sel.ns, sel.name)])
    } catch (e) { err = String(e) }
    busy = false
  }
  const hunks = $derived(a && b ? structuredPatch('a', 'b', a, b, '', '', { context: 3 }).hunks : [])
  const close = () => (S.compare = null)
</script>

<div class="back" role="presentation" onclick={close}>
  <div class="dlg card" role="dialog" tabindex="-1" onclick={(e) => e.stopPropagation()} onkeydown={(e) => e.key === 'Escape' && close()}>
    <div class="top"><b>{t('Confronta con un altro cluster')}</b><span class="dim mono">{sel.kind} {sel.ns ? sel.ns + '/' : ''}{sel.name}</span></div>
    <div class="pick">
      <span class="dim">{S.cluster} ⟷</span>
      <select bind:value={other}><option value="">{t('scegli cluster…')}</option>{#each choices as c}<option>{c}</option>{/each}</select>
      <button class="btn sm primary" onclick={run} disabled={!other || busy}>{t('Confronta')}</button>
      <span class="faint">{t('− {x}  + {y}', { x: S.cluster, y: other || '…' })}</span>
    </div>
    <div class="diff mono">
      {#if err}<div class="bad pad">{err}</div>
      {:else if a && !hunks.length}<div class="dim pad">{t('Nessuna differenza (esclusi status e metadati di sistema).')}</div>{/if}
      {#each hunks as h}
        <div class="hh">@@ −{h.oldStart} +{h.newStart} @@</div>
        {#each h.lines as l}<div class="ln" class:add={l[0] === '+'} class:del={l[0] === '-'}><span class="sg">{l[0] === ' ' ? '' : l[0]}</span>{l.slice(1)}</div>{/each}
      {/each}
    </div>
    <div class="acts"><span style="flex:1"></span><button class="btn" onclick={close}>{t('Chiudi')}</button></div>
  </div>
</div>

<style>
  .back { position: fixed; inset: 0; z-index: 115; background: #000a; display: grid; place-items: center; }
  .dlg { width: min(900px, 94vw); height: 78vh; display: flex; flex-direction: column; background: var(--s1); border-color: var(--line2); box-shadow: 0 16px 48px #000c; }
  .top { display: flex; align-items: baseline; gap: 12px; padding: 12px 16px; border-bottom: 1px solid var(--line); }
  .pick { display: flex; align-items: center; gap: 10px; padding: 10px 16px; border-bottom: 1px solid var(--line); }
  .diff { overflow: auto; flex: 1; background: var(--code); padding: 4px 0; line-height: 1.55; }
  .hh { color: var(--faint); padding: 6px 16px 2px; }
  .ln { white-space: pre; padding: 0 16px 0 0; color: var(--dim); display: flex; }
  .sg { width: 28px; text-align: center; flex: none; user-select: none; }
  .add { background: color-mix(in srgb, var(--ok) 11%, transparent); color: var(--ok); } .del { background: color-mix(in srgb, var(--bad) 11%, transparent); color: var(--bad); }
  .pad { padding: 20px; font-family: 'IBM Plex Sans', sans-serif; } .bad { color: var(--bad); }
  .acts { display: flex; padding: 10px 16px; border-top: 1px solid var(--line); }
</style>
