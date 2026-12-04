<script lang="ts">
  import { onMount } from 'svelte'
  import { Fleet, SearchFleet } from '../../wailsjs/go/main/App'
  import { S } from './store.svelte'
  import { t } from './prefs.svelte'
  import { RefreshCw, ShieldAlert, Search } from '@lucide/svelte'

  let fl = $state<any[]>([]), loading = $state(true), at = $state(0)
  async function load() {
    loading = true
    try { fl = (await Fleet()) ?? []; at = Date.now() } catch (e) { S.toast(String(e), 'err') }
    loading = false
  }
  onMount(() => { load() })
  let q = $state(''), hits = $state<any[]>([]), searching = $state(false)
  async function search() {
    if (!q.trim()) { hits = []; return }
    searching = true
    try { hits = (await SearchFleet(q)) ?? [] } catch (e) { S.toast(String(e), 'err') }
    searching = false
  }
  const problems = $derived(fl.flatMap((c) => c.problems ?? []))
  const total = $derived({ clusters: fl.length, bad: fl.reduce((a, c) => a + c.podsBad, 0), pods: fl.reduce((a, c) => a + c.pods, 0), down: fl.filter((c) => c.error).length })

  async function open(c: string, view: 'overview' | 'pods' = 'overview') {
    await S.connect(c)
    if (view === 'pods') { S.go('v1/pods'); S.filter = 'is:problem' }
  }
  async function openPod(p: any) { await S.connect(p.cluster); S.go('v1/pods'); S.filter = p.name }
</script>

<div class="fl">
  <div class="head">
    <div class="sum">
      <div><b class="mono">{total.clusters}</b><span>{t('cluster')}</span></div>
      <div><b class="mono" class:bad={total.down}>{total.down}</b><span>{t('non raggiungibili')}</span></div>
      <div><b class="mono">{total.pods}</b><span>pod</span></div>
      <div><b class="mono" class:bad={total.bad}>{total.bad}</b><span>{t('pod in errore')}</span></div>
    </div>
    <span class="grow"></span>
    {#if at}<span class="faint">{t('aggiornato alle')} {new Date(at).toLocaleTimeString()}</span>{/if}
    <button class="btn sm" onclick={load} disabled={loading}><RefreshCw size={13} class={loading ? 'spin' : ''} /> {t('Aggiorna')}</button>
  </div>
  <div class="find"><Search size={14} /><input placeholder={t('Cerca pod, deployment, servizi in tutti i cluster…')} bind:value={q} onkeydown={(e) => e.key === 'Enter' && search()} />
    <button class="btn sm" onclick={search} disabled={searching || !q.trim()}>{searching ? t('Cerco…') : t('Cerca')}</button></div>
  {#if hits.length}
    {#each hits as h}
      <button class="hit" onclick={() => S.openByRef(h.cluster, h.ref, h.namespace, h.name)}>
        <span class="pill">{h.kind}</span><b class="mono">{h.name}</b><span class="dim">{h.namespace}</span><span class="dim">{h.cluster}</span><span class="faint">{h.info}</span>
      </button>
    {/each}
  {:else if q && !searching}<div class="note faint">{t('Premi Invio per cercare.')}</div>{/if}
  <div class="note faint">{t('Questa vista contatta tutti i contesti del kubeconfig (anche eventuali plugin di autenticazione) ogni volta che la apri o la aggiorni.')}</div>

  <div class="row hd"><span>{t('Cluster')}</span><span>{t('Versione')}</span><span>{t('Nodi')}</span><span>Pod</span><span>{t('In errore')}</span><span>Warning</span><span></span></div>
  {#each fl as c (c.name)}
    <div class="row" class:down={c.error}>
      <span class="n"><i class="dot" class:ok={!c.error && c.podsBad === 0 && c.nodesReady === c.nodes} class:bad={c.error || c.nodesReady < c.nodes} class:warn={!c.error && c.podsBad > 0 && c.nodesReady === c.nodes}></i>{c.name}</span>
      {#if c.error}<span class="err" title={c.error}>{c.error}</span>
      {:else}
        <span class="mono dim">{c.version}</span>
        <span class="mono" class:bad={c.nodesReady < c.nodes}>{c.nodesReady}/{c.nodes}</span>
        <span class="mono">{c.pods}</span>
        <span class="mono" class:bad={c.podsBad > 0}>{c.podsBad}</span>
        <span class="mono dim">{c.warnings}</span>{/if}
      <span class="act">
        {#if !c.error && c.podsBad}<button class="btn sm" onclick={() => open(c.name, 'pods')}>{t('Vedi problemi')}</button>{/if}
        <button class="btn sm" onclick={() => open(c.name)} disabled={!!c.error}>{t('Apri')}</button></span>
    </div>
  {/each}
  {#if loading && !fl.length}<div class="p dim">{t('Controllo i cluster…')}</div>{/if}

  {#if problems.length}
    <h4><ShieldAlert size={13} /> {t('Pod in errore in tutti i cluster')}</h4>
    {#each problems as p}
      <button class="pr" onclick={() => openPod(p)}>
        <span class="mono n">{p.name}</span><span class="dim">{p.namespace}</span><span class="dim">{p.cluster}</span><b class="pill bad">{p.status}</b>
      </button>
    {/each}
  {/if}
</div>

<style>
  .fl { flex: 1; min-height: 0; overflow: auto; padding-bottom: 20px; }
  .head { display: flex; align-items: center; gap: 12px; padding: 14px 18px 8px; }
  .sum { display: flex; border: 1px solid var(--line); border-radius: 6px; background: var(--s1); }
  .sum div { display: grid; padding: 8px 18px; border-right: 1px solid var(--line); } .sum div:last-child { border: 0; }
  .sum b { font-size: 20px; font-weight: 500; } .sum span { color: var(--dim); font-size: 11.5px; }
  .bad { color: var(--bad); } .grow { flex: 1; }
  .find { display: flex; align-items: center; gap: 8px; margin: 0 18px 10px; padding: 0 8px; background: var(--s2); border: 1px solid var(--line2); border-radius: var(--r); color: var(--faint); } .find input { flex: 1; border: 0; background: none; padding: 7px 2px; }
  .hit { display: grid; grid-template-columns: 130px 2fr 1fr 1.2fr 1.6fr; gap: 12px; align-items: center; width: calc(100% - 36px); margin: 0 18px; padding: 6px 0; background: none; border: 0; border-bottom: 1px solid var(--line); text-align: left; } .hit:hover { background: var(--s1); }
  .note { padding: 0 18px 12px; font-size: 11.5px; }
  .row { display: grid; grid-template-columns: 2fr 1fr .7fr .7fr .8fr .8fr 1.6fr; gap: 12px; align-items: center; height: 40px; padding: 0 18px; border-bottom: 1px solid var(--line); }
  .row.hd { height: 32px; color: var(--faint); font-size: 11px; font-weight: 500; text-transform: uppercase; letter-spacing: .05em; border-bottom-color: var(--line2); }
  .row span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .row.down .err { grid-column: span 5; color: var(--bad); }
  .n { font-weight: 500; display: flex; align-items: center; gap: 9px; }
  .dot { width: 7px; height: 7px; border-radius: 1px; background: var(--faint); flex: none; } .dot.ok { background: var(--ok); } .dot.warn { background: var(--warn); } .dot.bad { background: var(--bad); }
  .act { display: flex; gap: 6px; justify-content: flex-end; }
  h4 { margin: 22px 18px 6px; font-size: 11px; text-transform: uppercase; letter-spacing: .06em; font-weight: 500; color: var(--faint); display: flex; gap: 6px; align-items: center; }
  .pr { display: grid; grid-template-columns: 2.4fr 1fr 1.4fr 1.2fr; gap: 12px; width: 100%; background: none; border: 0; border-bottom: 1px solid var(--line); padding: 8px 18px; text-align: left; }
  .pr:hover { background: var(--s1); } .p { padding: 18px; }
</style>
