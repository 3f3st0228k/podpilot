<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { S } from '../core/store.svelte'
  import { CheckCircle2, XCircle, X } from '@lucide/svelte'
  let typed = $state('')
  function done(v: boolean) { S.asking?.resolve(v); S.asking = null; typed = '' }
</script>

{#if S.asking}
  <div class="back" role="presentation" onclick={() => done(false)}>
    <div class="dlg card" role="alertdialog" tabindex="-1" onclick={(e) => e.stopPropagation()} onkeydown={(e) => e.key === 'Escape' && done(false)}>
      <h3>{S.asking.title}</h3>
      <p class="dim">{S.asking.msg}</p>
      {#if S.asking.typed}
        <label class="typed">{t('Cluster protetto: scrivi {c} per confermare', { c: S.asking.typed })}
          <input bind:value={typed} placeholder={S.asking.typed} /></label>
      {/if}
      <div class="acts">
        <button class="btn" onclick={() => done(false)}>{t('Annulla')}</button>
        <button class="btn" disabled={!!S.asking.typed && typed !== S.asking.typed} class:danger={S.asking.danger} class:primary={!S.asking.danger} onclick={() => done(true)}>{t(S.asking.ok)}</button>
      </div>
    </div>
  </div>
{/if}

<div class="toasts">
  {#each S.toasts as x (x.id)}
    <div class="toast card" class:err={x.type === 'err'} role="alert" onmouseenter={() => S.hold(x.id)} onmouseleave={() => S.release(x.id)}>
      {#if x.type === 'err'}<XCircle size={16} />{:else}<CheckCircle2 size={16} />{/if}
      <div class="tx">
        {#if x.title}<b>{t(x.title)}</b>{/if}
        <span>{x.msg}</span>
        {#if x.hint}<span class="hint">{t(x.hint)}</span>{/if}
        {#if x.action}<button class="btn sm" onclick={() => S.runAction(x.id, x.action!)}>{x.action === 'rbac' ? t('Apri Permessi') : t('Riconnetti')}</button>{/if}
      </div>
      <button class="icon-btn cx" title={t('Chiudi')} onclick={() => S.dismiss(x.id)}><X size={14} /></button>
    </div>
  {/each}
</div>

<style>
  .back { position: fixed; inset: 0; z-index: 110; background: #000a; display: grid; place-items: center; }
  .dlg { width: min(420px, 90vw); padding: 18px; background: var(--s1); border-color: var(--line2); box-shadow: 0 16px 48px #000c; }
  h3 { margin: 0 0 6px; font-size: 14px; font-weight: 600; } p { margin: 0 0 18px; line-height: 1.5; word-break: break-word; }
  .typed { display: grid; gap: 6px; margin: -6px 0 16px; color: var(--warn); } .typed input { color: var(--text); }
  .acts { display: flex; justify-content: flex-end; gap: 8px; }
  .toasts { position: fixed; right: 16px; bottom: 16px; z-index: 120; display: grid; gap: 6px; max-width: 460px; }
  .toast { display: flex; gap: 10px; align-items: flex-start; padding: 9px 12px; background: var(--s2); border-color: var(--line2); border-left: 2px solid var(--ok); color: var(--ok); box-shadow: 0 8px 24px #0009; }
  .tx { display: grid; gap: 4px; flex: 1; min-width: 0; justify-items: start; } .tx b { color: var(--text); font-weight: 600; }
  .toast span { color: var(--text); word-break: break-word; } .toast .hint { color: var(--dim); line-height: 1.45; }
  .cx { margin: -3px -6px 0 0; width: 22px; height: 22px; flex: none; color: var(--faint); }
  .toast.err { border-left-color: var(--bad); color: var(--bad); }
</style>
