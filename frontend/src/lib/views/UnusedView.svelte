<script lang="ts">
  import { onMount } from 'svelte'
  import { UnusedResources, DeleteObject } from '../../../wailsjs/go/app/App'
  import { S } from '../core/store.svelte'
  import { t } from '../core/prefs.svelte'
  import { ago } from '../core/util'
  import { Trash2 } from '@lucide/svelte'

  let rows = $state<any[]>([]), err = $state(''), loading = $state(true)
  async function load() {
    loading = true
    try { rows = (await UnusedResources(S.cluster, S.ns)) ?? []; err = '' } catch (e) { err = String(e) }
    loading = false
  }
  onMount(load)
  $effect(() => { S.ns; load() })
  async function del(r: any) {
    if (!(await S.ask(t('Eliminare {k}?', { k: r.kind }), `${r.namespace}/${r.name}`, t('Elimina'), true))) return
    try { await DeleteObject(S.cluster, r.ref, r.namespace, r.name); S.toast(t('Eliminato')); load() } catch (e) { S.toast(String(e), 'err') }
  }
</script>

<div class="v">
  <div class="pad faint">{t('Candidati all\'eliminazione: i riferimenti da CRD o da fuori dal cluster non sono visibili, controlla prima di eliminare.')}</div>
  {#if err}<div class="pad bad">{err}</div>{/if}
  {#each rows as r}
    <div class="row">
      <span class="pill">{r.kind}</span>
      <button class="lnk" onclick={() => S.openByRef(S.cluster, r.ref, r.namespace, r.name)}><b class="mono">{r.name}</b></button>
      <span class="dim">{r.namespace}</span><span class="faint">{t(r.why)}</span><span class="faint">{ago(r.age)}</span>
      <button class="icon-btn" title={t('Elimina')} onclick={() => del(r)}><Trash2 size={14} /></button>
    </div>
  {:else}<div class="pad dim">{loading ? t('Analisi in corso…') : t('Nessuna risorsa inutilizzata trovata')}</div>{/each}
</div>

<style>
  .v { overflow: auto; height: 100%; }
  .row { display: grid; grid-template-columns: 170px minmax(0, 2fr) 130px minmax(0, 1.4fr) 60px 36px; gap: 12px; align-items: center; padding: 8px 16px; border-bottom: 1px solid var(--line); }
  .lnk { background: none; border: 0; padding: 0; text-align: left; overflow: hidden; text-overflow: ellipsis; } .lnk:hover b { color: var(--accent); }
  .pad { padding: 14px 16px; } .bad { color: var(--bad); }
</style>
