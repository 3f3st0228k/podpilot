<script lang="ts">
  import { onMount } from 'svelte'
  import { PodsBySelector } from '../../../wailsjs/go/app/App'
  import { S, type Sel } from '../core/store.svelte'
  import { t } from '../core/prefs.svelte'
  import Terminal from './Terminal.svelte'

  let { sel, selector }: { sel: Sel; selector: string } = $props()
  let pods = $state<any[]>([]), pod = $state(''), loaded = $state(false)
  onMount(async () => {
    pods = (await PodsBySelector(S.cluster, sel.ns, selector).catch(() => [])) ?? []
    pod = (pods.find((p) => p.status === 'Running') ?? pods[0])?.name ?? ''
    loaded = true
  })
</script>

{#if loaded && !pods.length}<div class="dim" style="padding:16px">{t('Nessun pod in esecuzione per questo workload.')}</div>
{:else if pod}
  <div class="pick"><span class="faint">{t('Pod')}</span>
    <select bind:value={pod}>{#each pods as p}<option value={p.name}>{p.name} · {p.status}</option>{/each}</select></div>
  {#key pod}<Terminal sel={{ ...sel, name: pod, resource: 'pods', kind: 'Pod' }} />{/key}
{/if}

<style>
  .pick { display: flex; align-items: center; gap: 8px; padding: 6px 12px; border-bottom: 1px solid var(--line); font-size: 12px; background: var(--s1); }
</style>
