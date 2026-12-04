<script lang="ts">
  import { t } from './prefs.svelte'
  import { S } from './store.svelte'
  import { CheckCircle2, XCircle } from '@lucide/svelte'
  function done(v: boolean) { S.asking?.resolve(v); S.asking = null }
</script>

{#if S.asking}
  <div class="back" role="presentation" onclick={() => done(false)}>
    <div class="dlg card" role="alertdialog" tabindex="-1" onclick={(e) => e.stopPropagation()} onkeydown={(e) => e.key === 'Escape' && done(false)}>
      <h3>{S.asking.title}</h3>
      <p class="dim">{S.asking.msg}</p>
      <div class="acts">
        <button class="btn" onclick={() => done(false)}>{t('Annulla')}</button>
        <button class="btn" class:danger={S.asking.danger} class:primary={!S.asking.danger} onclick={() => done(true)}>{t(S.asking.ok)}</button>
      </div>
    </div>
  </div>
{/if}

<div class="toasts">
  {#each S.toasts as t (t.id)}
    <div class="toast card" class:err={t.type === 'err'}>
      {#if t.type === 'err'}<XCircle size={16} />{:else}<CheckCircle2 size={16} />{/if}<span>{t.msg}</span>
    </div>
  {/each}
</div>

<style>
  .back { position: fixed; inset: 0; z-index: 110; background: #000a; display: grid; place-items: center; }
  .dlg { width: min(420px, 90vw); padding: 18px; background: var(--s1); border-color: var(--line2); box-shadow: 0 16px 48px #000c; }
  h3 { margin: 0 0 6px; font-size: 14px; font-weight: 600; } p { margin: 0 0 18px; line-height: 1.5; word-break: break-word; }
  .acts { display: flex; justify-content: flex-end; gap: 8px; }
  .toasts { position: fixed; right: 16px; bottom: 16px; z-index: 120; display: grid; gap: 6px; max-width: 460px; }
  .toast { display: flex; gap: 10px; align-items: flex-start; padding: 9px 12px; background: var(--s2); border-color: var(--line2); border-left: 2px solid var(--ok); color: var(--ok); box-shadow: 0 8px 24px #0009; }
  .toast span { color: var(--text); word-break: break-word; }
  .toast.err { border-left-color: var(--bad); color: var(--bad); }
</style>
