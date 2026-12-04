<script lang="ts">
  import { onMount } from 'svelte'
  import { History, UndoChange } from '../../../wailsjs/go/app/App'
  import { S } from '../core/store.svelte'
  import { t } from '../core/prefs.svelte'
  import { ago } from '../core/util'
  import { Undo2, GitCompare } from '@lucide/svelte'

  let rows = $state<any[]>([]), loading = $state(true)
  async function load() { rows = ((await History(S.cluster).catch(() => [])) ?? []).slice().sort((a: any, b: any) => b.time - a.time); loading = false }
  onMount(load)
  const label: Record<string, string> = { update: 'Modifica', delete: 'Eliminazione', scale: 'Scala', cordon: 'Cordon', apply: 'Apply', restart: 'Restart' }
  async function show(c: any) { await S.reviewDiff(c.before, c.after) }
  async function undo(c: any) {
    if (!(await S.ask(t('Annullare questa modifica?'), `${t(label[c.action] ?? c.action)} · ${c.namespace ? c.namespace + '/' : ''}${c.name}`, t('Annulla modifica'), true))) return
    try { await UndoChange(c.id); S.toast(t('Modifica annullata')); load() } catch (e) { S.toast(String(e), 'err') }
  }
</script>

<div class="v">
  <div class="pad faint">{t('Le modifiche fatte da PodPilot su questo cluster. Si può annullare solo ciò che ha uno stato precedente salvato.')}</div>
  {#each rows as c (c.id)}
    <div class="row" class:undone={c.undone}>
      <span class="faint">{ago(c.time)}</span>
      <span class="pill">{t(label[c.action] ?? c.action)}</span>
      <button class="lnk" onclick={() => S.openByRef(S.cluster, c.ref, c.namespace, c.name)}><b class="mono">{c.name}</b></button>
      <span class="dim">{c.namespace}</span>
      <span class="acts">
        {#if c.before || c.after}<button class="icon-btn" title={t('Vedi differenze')} onclick={() => show(c)}><GitCompare size={14} /></button>{/if}
        <button class="icon-btn" title={t('Annulla modifica')} disabled={c.undone || !c.before} onclick={() => undo(c)}><Undo2 size={14} /></button>
      </span>
    </div>
  {:else}<div class="pad dim">{loading ? t('Caricamento…') : t('Ancora nessuna modifica registrata')}</div>{/each}
</div>

<style>
  .v { overflow: auto; height: 100%; } .pad { padding: 14px 16px; }
  .row { display: grid; grid-template-columns: 80px 130px minmax(0, 2fr) 140px 70px; gap: 12px; align-items: center; padding: 8px 16px; border-bottom: 1px solid var(--line); }
  .row.undone { opacity: .5; }
  .lnk { background: none; border: 0; padding: 0; text-align: left; overflow: hidden; text-overflow: ellipsis; } .lnk:hover b { color: var(--accent); }
  .acts { display: flex; justify-content: flex-end; } .icon-btn:disabled { opacity: .3; pointer-events: none; }
</style>
