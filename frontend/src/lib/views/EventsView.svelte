<script lang="ts">
  import { onMount } from 'svelte'
  import { ClusterEvents } from '../../../wailsjs/go/app/App'
  import { S } from '../core/store.svelte'
  import { t } from '../core/prefs.svelte'
  import { ago } from '../core/util'

  let ev = $state<any[]>([]), warn = $state(false), q = $state(''), err = $state('')
  async function load() {
    try { ev = (await ClusterEvents(S.cluster, S.ns, warn)) ?? []; err = '' } catch (e) { err = String(e) }
  }
  // events change constantly: poll every 4 s while the view is open, and reload on filter changes
  onMount(() => { const i = setInterval(load, 4000); return () => clearInterval(i) })
  $effect(() => { warn; S.ns; load() })
  const shown = $derived(ev.filter((e) => !q || (e.reason + e.message + e.object).toLowerCase().includes(q.toLowerCase())))
  const open = (e: any) => { const [k, n] = e.object.split('/'); S.openByKind(k, e.namespace, n) }
</script>

<div class="v">
  <div class="bar">
    <div class="seg">{#each [[false, 'Tutti'], [true, 'Solo warning']] as [v, l]}<button class:on={warn === v} onclick={() => (warn = v as boolean)}>{t(l as string)}</button>{/each}</div>
    <input placeholder={t('Filtra eventi')} bind:value={q} />
    <span class="faint">{shown.length} · {t('aggiornamento ogni 4 s')}</span>
  </div>
  {#if err}<div class="pad bad">{err}</div>{/if}
  <div class="list">
    {#each shown as e}
      <button class="ev" onclick={() => open(e)}>
        <span class="pill {e.type === 'Warning' ? 'warn' : 'ok'}">{e.reason}</span>
        <span class="mono obj">{e.object}</span><span class="faint ns">{e.namespace}</span>
        <span class="msg dim">{e.message}{e.count > 1 ? ` (×${e.count})` : ''}</span>
        <span class="faint t">{ago(e.time)}</span>
      </button>
    {:else}<div class="pad dim">{t('Nessun evento')}</div>{/each}
  </div>
</div>

<style>
  .v { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  .bar { display: flex; align-items: center; gap: 12px; padding: 10px 16px; border-bottom: 1px solid var(--line); }
  .bar input { width: 260px; }
  .seg { display: flex; border: 1px solid var(--line2); border-radius: var(--r); overflow: hidden; }
  .seg button { background: none; border: 0; padding: 4px 12px; color: var(--dim); border-right: 1px solid var(--line2); } .seg button:last-child { border: 0; }
  .seg button.on { background: var(--accent); color: var(--on-accent); font-weight: 500; }
  .list { overflow: auto; flex: 1; }
  .ev { display: grid; grid-template-columns: 150px minmax(0, 1.2fr) 110px minmax(0, 3fr) 50px; gap: 12px; align-items: start; width: 100%; padding: 8px 16px; background: none; border: 0; border-bottom: 1px solid var(--line); text-align: left; }
  .ev:hover { background: var(--s2); }
  .obj, .ns { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; } .msg { word-break: break-word; line-height: 1.4; } .t { text-align: right; }
  .pad { padding: 16px; } .bad { color: var(--bad); }
</style>
