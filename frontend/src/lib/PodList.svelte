<script lang="ts">
  import { t } from './prefs.svelte'
  import { onMount } from 'svelte'
  import { PodsBySelector } from '../../wailsjs/go/main/App'
  import { S } from './store.svelte'
  import { ago, tone } from './util'

  let { ns, selector }: { ns: string; selector: string } = $props()
  let pods = $state<any[]>([]), err = $state(''), loaded = $state(false)
  async function load() {
    try { pods = (await PodsBySelector(S.cluster, ns, selector)) ?? []; err = '' } catch (e) { err = String(e) }
    loaded = true
  }
  onMount(() => { load(); const t = setInterval(load, 4000); return () => clearInterval(t) })
</script>

<div class="pl">
  {#if err}<div style="color:var(--bad)">{err}</div>{/if}
  {#if loaded && !pods.length && !err}<div class="dim">{t('Nessun pod per')} <span class="mono">{selector}</span></div>{/if}
  {#if pods.length}
    <div class="r h"><span>Pod</span><span>Ready</span><span>{t('Stato')}</span><span>Restart</span><span>{t('Nodo')}</span><span>{t('Età')}</span></div>
    {#each pods as p (p.name)}
      <button class="r" onclick={() => S.openRef('Pod', 'v1', ns, p.name)}>
        <span class="mono n" title={p.name}>{p.name}</span><span>{p.ready}</span>
        <span><b class="pill {tone(p.status)}">{p.status}</b></span><span class:w={p.restarts > 0}>{p.restarts}</span>
        <span class="dim">{p.node}</span><span class="dim">{ago(p.created)}</span>
      </button>
    {/each}
  {/if}
</div>

<style>
  .pl { padding: 0; overflow: auto; height: 100%; }
  .r { display: grid; grid-template-columns: 2.4fr .5fr 1.1fr .6fr 1.2fr .4fr; gap: 10px; align-items: center; width: 100%; padding: 8px 16px; background: none; border: 0; border-bottom: 1px solid var(--line); text-align: left; }
  button.r:hover { background: var(--s1); }
  .h { color: var(--faint); font-size: 11px; text-transform: uppercase; letter-spacing: .05em; font-weight: 500; }
  .r span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; } .w { color: var(--warn); }
</style>
