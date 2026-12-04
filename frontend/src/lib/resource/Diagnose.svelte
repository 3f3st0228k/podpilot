<script lang="ts">
  import { Diagnose, DiagnoseSelector } from '../../../wailsjs/go/app/App'
  import { S, type Sel } from '../core/store.svelte'
  import { t } from '../core/prefs.svelte'
  import { Stethoscope, RefreshCw } from '@lucide/svelte'

  let { sel, selector }: { sel: Sel; selector: string } = $props()
  let res = $state<any[]>([]), err = $state(''), busy = $state(true)
  async function run() {
    busy = true
    try {
      res = sel.resource === 'pods' ? [await Diagnose(S.cluster, sel.ns, sel.name)] : ((await DiagnoseSelector(S.cluster, sel.ns, selector)) ?? [])
      err = ''
    } catch (e) { err = String(e) }
    busy = false
  }
  $effect(() => { sel.name; sel.ns; run() })
  const tone = (s: string) => (s === 'error' ? 'bad' : s === 'warn' ? 'warn' : '')
</script>

<div class="dx">
  <div class="bar"><Stethoscope size={15} /> <b>{t('Perché non parte?')}</b><span class="grow"></span>
    <button class="btn sm" onclick={run} disabled={busy}><RefreshCw size={13} class={busy ? 'spin' : ''} /> {t('Ricontrolla')}</button></div>
  {#if err}<div class="bad pad">{err}</div>{/if}
  {#each res as r}
    <section>
      {#if sel.resource !== 'pods'}<h4 class="mono">{r.pod} <span class="faint">{r.status}</span></h4>{/if}
      {#each r.findings as f}
        <article class="f {tone(f.severity)}">
          <div class="t"><span class="pill {tone(f.severity)}">{t(f.title)}</span></div>
          {#if f.detail}<pre class="d">{f.detail}</pre>{/if}
          {#if f.fix}<div class="fix">{t(f.fix)}</div>{/if}
        </article>
      {:else}<div class="ok pad"><span class="pill ok">{t('Nessun problema trovato')}</span></div>{/each}
    </section>
  {:else}{#if !busy && !err}<div class="pad dim">{t('Tutti i pod di questo carico sono pronti.')}</div>{/if}{/each}
</div>

<style>
  .dx { height: 100%; overflow: auto; }
  .bar { display: flex; align-items: center; gap: 8px; padding: 10px 16px; border-bottom: 1px solid var(--line); }
  .grow { flex: 1; } .pad { padding: 14px 16px; } .bad { color: var(--bad); }
  h4 { margin: 0; padding: 12px 16px 4px; font-weight: 500; }
  .f { padding: 12px 16px; border-bottom: 1px solid var(--line); border-left: 2px solid var(--line2); display: grid; gap: 6px; }
  .f.bad { border-left-color: var(--bad); } .f.warn { border-left-color: var(--warn); }
  .d { margin: 0; font-family: var(--mono); font-size: 12px; color: var(--dim); white-space: pre-wrap; word-break: break-word; max-height: 220px; overflow: auto; }
  .fix { color: var(--text); line-height: 1.5; }
  .fix::before { content: '→ '; color: var(--accent); }
</style>
