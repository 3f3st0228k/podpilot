<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { onMount } from 'svelte'
  import { RolloutHistory, RolloutUndo } from '../../../wailsjs/go/app/App'
  import { S, type Sel } from '../core/store.svelte'
  import { ago } from '../core/util'
  import { Undo2 } from '@lucide/svelte'

  let { sel }: { sel: Sel } = $props()
  let revs = $state<any[]>([]), err = $state(''), loaded = $state(false)

  async function load() {
    try { revs = (await RolloutHistory(S.cluster, sel.ns, sel.name)) ?? []; err = '' } catch (e) { err = String(e) }
    loaded = true
  }
  async function undo(r: any) {
    if (!(await S.ask(t('Tornare alla revisione {rev}?', { rev: r.revision }), t('Il template dei pod di {name} verrà ripristinato ({images}) e partirà un nuovo rollout.', { name: sel.name, images: r.images.join(', ') }), t('Ripristina')))) return
    try { await RolloutUndo(S.cluster, sel.ns, sel.name, r.revision); S.toast(t('Ripristinata la revisione {rev}', { rev: r.revision })); setTimeout(load, 1500) } catch (e) { S.toast(String(e), 'err') }
  }
  onMount(() => { load(); const t = setInterval(load, 5000); return () => clearInterval(t) })
</script>

<div class="rv">
  {#if err}<div class="bad">{err}</div>{/if}
  {#if loaded && !revs.length && !err}<div class="dim p">{t('Nessuna revisione')}</div>{/if}
  {#each revs as r (r.name)}
    <div class="r" class:cur={r.current}>
      <span class="n mono">#{r.revision}</span>
      <div class="grow">
        <div class="mono img">{r.images.join('  ·  ')}</div>
        <div class="faint">{ago(r.created)} {t('fa ·')} {r.replicas} {t('repliche')}{r.cause ? ' · ' + r.cause : ''}</div>
      </div>
      {#if r.current}<span class="pill ok">{t('attuale')}</span>
      {:else}<button class="btn sm" onclick={() => undo(r)}><Undo2 size={13} /> {t('Ripristina')}</button>{/if}
    </div>
  {/each}
</div>

<style>
  .rv { overflow: auto; height: 100%; }
  .r { display: flex; align-items: center; gap: 14px; padding: 10px 16px; border-bottom: 1px solid var(--line); }
  .r.cur { box-shadow: inset 2px 0 var(--ok); }
  .n { color: var(--faint); width: 34px; } .grow { flex: 1; min-width: 0; }
  .img { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; margin-bottom: 2px; }
  .p, .bad { padding: 16px; } .bad { color: var(--bad); }
</style>
