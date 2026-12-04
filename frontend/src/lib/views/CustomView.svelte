<script lang="ts">
  import { ListWithPaths } from '../../../wailsjs/go/app/App'
  import { S } from '../core/store.svelte'
  import { t } from '../core/prefs.svelte'

  const v = $derived(S.customViews.find((x) => x.name === S.custom))
  let rows = $state<any[]>([]), err = $state(''), loading = $state(true)
  async function load() {
    if (!v) return
    loading = true
    try { rows = (await ListWithPaths(S.cluster, v.ref, S.ns, v.columns.map((c) => c.path))) ?? []; err = '' } catch (e) { err = String(e); rows = [] }
    loading = false
  }
  $effect(() => { v; S.cluster; S.ns; load() })
  const k = $derived(S.kinds.find((x) => x.ref === v?.ref))
</script>

<div class="v">
  {#if err}<div class="pad bad">{err}</div>{/if}
  {#if v}
    <table>
      <thead><tr><th>{t('Nome')}</th>{#if k?.namespaced}<th>Namespace</th>{/if}{#each v.columns as c}<th>{c.title}</th>{/each}</tr></thead>
      <tbody>
        {#each rows as r}
          <tr onclick={() => S.openByRef(S.cluster, v.ref, r.namespace, r.name)}>
            <td class="mono"><b>{r.name}</b></td>{#if k?.namespaced}<td class="dim">{r.namespace}</td>{/if}
            {#each r.cells as c}<td class="mono">{c}</td>{/each}
          </tr>
        {:else}<tr><td class="dim" colspan="9">{loading ? t('Caricamento…') : t('Nessun elemento')}</td></tr>{/each}
      </tbody>
    </table>
  {/if}
</div>

<style>
  .v { overflow: auto; height: 100%; } .pad { padding: 14px 16px; } .bad { color: var(--bad); }
  table { width: 100%; border-collapse: collapse; }
  th { text-align: left; font-weight: 500; color: var(--faint); padding: 8px 16px; border-bottom: 1px solid var(--line2); position: sticky; top: 0; background: var(--bg); }
  td { padding: 8px 16px; border-bottom: 1px solid var(--line); max-width: 320px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  tbody tr { cursor: pointer; } tbody tr:hover { background: var(--s2); }
</style>
