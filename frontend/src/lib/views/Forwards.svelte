<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { S } from '../core/store.svelte'
  import { onMount } from 'svelte'
  import { StopPortForward, OpenURL, SavedForwards, RemoveSavedForward } from '../../../wailsjs/go/app/App'
  import { ExternalLink, Square, Cable, Pin, Trash2 } from '@lucide/svelte'
  let saved = $state<any[]>([])
  const load = async () => (saved = (await SavedForwards().catch(() => [])) ?? [])
  onMount(load)
  $effect(() => { S.forwards; load() })
  async function drop(id: string) { await RemoveSavedForward(id); load() }
</script>

<div class="pf">
  {#if !S.forwards.length && !saved.length}
    <div class="empty"><Cable size={34} /><div>{t('Nessun port-forward attivo')}</div>
      <span class="faint">{t('Apri un pod o un servizio e usa il pulsante “Forward”.')}</span></div>
  {:else}
    <div class="card">
      {#each S.forwards as f (f.id)}
        <div class="r">
          <span class="dot"></span>
          <div class="grow"><b class="mono">localhost:{f.local}</b> <span class="faint">→</span> <b>{f.target}</b><span class="mono dim">:{f.remote}</span>
            <div class="faint">{f.cluster} · {f.namespace}{f.target.startsWith('svc/') ? ` · pod ${f.pod}` : ''}</div></div>
          <button class="btn sm" onclick={() => OpenURL(`http://localhost:${f.local}`)}><ExternalLink size={13} /> {t('Apri')}</button>
          <button class="btn sm danger" onclick={() => StopPortForward(f.id)}><Square size={13} /> Stop</button>
        </div>
      {/each}
    </div>
  {/if}
  {#if saved.length}
    <h4 class="faint">{t('Salvati: si riaprono da soli se cadono o al riavvio')}</h4>
    <div class="card">
      {#each saved as f (f.id)}
        <div class="r">
          <span class="dot" class:off={!f.active}></span>
          <div class="grow"><b class="mono">localhost:{f.local}</b> <span class="faint">→</span> <b>{f.name}</b><span class="mono dim">:{f.remote}</span>
            <div class="faint">{f.cluster} · {f.namespace} · {f.kind}</div></div>
          <span class="pill" class:ok={f.active}>{f.active ? t('Attivo') : t('In attesa')}</span>
          <button class="icon-btn" title={t('Rimuovi')} onclick={() => drop(f.id)}><Trash2 size={14} /></button>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .pf { padding: 16px 18px; overflow: auto; height: 100%; }
  .r { display: flex; align-items: center; gap: 14px; padding: 12px 16px; border-top: 1px solid var(--line); } .r:first-child { border: 0; }
  .grow { flex: 1; }
  .dot { width: 7px; height: 7px; border-radius: 1px; background: var(--ok); } .dot.off { background: var(--faint); }
  h4 { margin: 22px 0 8px; font-weight: 500; }
  .empty { display: grid; justify-items: center; gap: 8px; padding: 100px 0; color: var(--faint); }
</style>
