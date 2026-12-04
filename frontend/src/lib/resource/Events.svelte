<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { onMount } from 'svelte'
  import { ObjectEvents } from '../../../wailsjs/go/app/App'
  import { S, type Sel } from '../core/store.svelte'
  import { ago } from '../core/util'

  let { sel }: { sel: Sel } = $props()
  let ev = $state<any[]>([]), loading = $state(true), err = $state('')
  onMount(() => {
    ObjectEvents(S.cluster, sel.ns, sel.kind, sel.name).then((e) => (ev = e ?? [])).catch((e) => (err = String(e))).finally(() => (loading = false))
  })
</script>

<div class="ev">
  {#if loading}<div class="dim">{t('Caricamento…')}</div>
  {:else if err}<div style="color:var(--bad)">{err}</div>
  {:else if !ev.length}<div class="dim">{t('Nessun evento')}</div>{/if}
  {#each ev as e}
    <div class="e">
      <b class="pill {e.type === 'Warning' ? 'warn' : 'ok'}">{e.reason}</b>
      <span class="grow">{e.message}</span>
      <span class="faint">{e.count > 1 ? '×' + e.count + ' · ' : ''}{ago(e.time)}</span>
    </div>
  {/each}
</div>

<style>
  .ev { padding: 0; overflow: auto; height: 100%; display: grid; align-content: start; }
  .e { display: flex; gap: 14px; align-items: baseline; padding: 9px 16px; border-bottom: 1px solid var(--line); }
  .grow { flex: 1; line-height: 1.45; word-break: break-word; }
</style>
