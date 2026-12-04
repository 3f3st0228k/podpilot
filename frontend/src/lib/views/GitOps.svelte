<script lang="ts">
  import { onMount } from 'svelte'
  import { GitOps, GitOpsAction } from '../../../wailsjs/go/app/App'
  import { S } from '../core/store.svelte'
  import { t } from '../core/prefs.svelte'
  import { RefreshCw, RefreshCcw, Pause, Play } from '@lucide/svelte'

  let rows = $state<any[]>([]), err = $state(''), loading = $state(true)
  async function load() {
    try { rows = (await GitOps(S.cluster)) ?? []; err = '' } catch (e) { err = String(e) }
    loading = false
  }
  onMount(load)
  const tone = (s: string) => (['Synced', 'Healthy', 'Ready'].includes(s) ? 'ok' : ['Degraded', 'Failed', 'OutOfSync', 'Missing'].includes(s) ? 'bad' : s ? 'warn' : '')
  async function act(r: any, a: string) {
    try { await GitOpsAction(S.cluster, r.system, r.ref, r.namespace, r.name, a); S.toast(t('Fatto')); setTimeout(load, 800) } catch (e) { S.toast(String(e), 'err') }
  }
</script>

<div class="v">
  {#if err}<div class="pad bad">{err}</div>{/if}
  {#each rows as r}
    <div class="row">
      <span class="pill">{r.system === 'argocd' ? 'Argo CD' : 'Flux'}</span>
      <div class="nm"><button class="lnk" onclick={() => S.openByRef(S.cluster, r.ref, r.namespace, r.name)}><b class="mono">{r.name}</b></button>
        <span class="faint">{r.namespace} · {r.kind}</span></div>
      <span class="pill {tone(r.sync)}">{r.sync || '—'}</span>
      <span class="pill {tone(r.health)}">{r.health || '—'}</span>
      <span class="mono dim" title={r.source}>{r.revision}</span>
      <span class="faint msg" title={r.message}>{r.suspended ? t('Sospeso') + ' · ' : ''}{r.message}</span>
      <span class="acts">
        <button class="icon-btn" title={r.system === 'argocd' ? t('Refresh') : t('Riconcilia')} onclick={() => act(r, 'refresh')}><RefreshCw size={14} /></button>
        {#if r.system === 'argocd'}<button class="icon-btn" title={t('Sync')} onclick={() => act(r, 'sync')}><RefreshCcw size={14} /></button>
        {:else}<button class="icon-btn" title={r.suspended ? t('Riprendi') : t('Sospendi')} onclick={() => act(r, r.suspended ? 'resume' : 'suspend')}>{#if r.suspended}<Play size={14} />{:else}<Pause size={14} />{/if}</button>{/if}
      </span>
    </div>
  {:else}<div class="pad dim">{loading ? t('Caricamento…') : t('Argo CD e Flux non risultano installati in questo cluster')}</div>{/each}
</div>

<style>
  .v { overflow: auto; height: 100%; } .pad { padding: 14px 16px; } .bad { color: var(--bad); }
  .row { display: grid; grid-template-columns: 80px minmax(0, 2fr) 110px 110px 100px minmax(0, 2fr) 70px; gap: 12px; align-items: center; padding: 8px 16px; border-bottom: 1px solid var(--line); }
  .nm { display: grid; min-width: 0; } .msg { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .lnk { background: none; border: 0; padding: 0; text-align: left; overflow: hidden; text-overflow: ellipsis; } .lnk:hover b { color: var(--accent); }
  .acts { display: flex; justify-content: flex-end; }
</style>
