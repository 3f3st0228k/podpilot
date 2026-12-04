<script lang="ts">
  import { t } from './prefs.svelte'
  import { S } from './store.svelte'
  import { StopPortForward, OpenURL } from '../../wailsjs/go/main/App'
  import { ExternalLink, Square, Cable } from '@lucide/svelte'
</script>

<div class="pf">
  {#if !S.forwards.length}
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
</div>

<style>
  .pf { padding: 16px 18px; overflow: auto; height: 100%; }
  .r { display: flex; align-items: center; gap: 14px; padding: 12px 16px; border-top: 1px solid var(--line); } .r:first-child { border: 0; }
  .grow { flex: 1; }
  .dot { width: 7px; height: 7px; border-radius: 1px; background: var(--ok); }
  .empty { display: grid; justify-items: center; gap: 8px; padding: 100px 0; color: var(--faint); }
</style>
