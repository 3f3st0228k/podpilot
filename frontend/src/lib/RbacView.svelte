<script lang="ts">
  import { MyPermissions, CanI } from '../../wailsjs/go/main/App'
  import { S } from './store.svelte'
  import { t } from './prefs.svelte'

  let rules = $state<any[]>([]), err = $state('')
  let who = $state(''), verb = $state('get'), resource = $state('pods'), group = $state(''), name = $state(''), res = $state<any>(null), busy = $state(false)
  const ns = $derived(S.ns || 'default')
  $effect(() => { ns; MyPermissions(S.cluster, ns).then((r) => { rules = r ?? []; err = '' }).catch((e) => { rules = []; err = String(e) }) })
  async function check() {
    busy = true; res = null
    try { res = await CanI(S.cluster, ns, who.trim(), verb, group.trim(), resource.trim(), name.trim()) } catch (e) { res = { error: String(e) } }
    busy = false
  }
  const j = (a: string[] | null) => (a?.length ? a.join(', ') : '—')
</script>

<div class="v">
  <section>
    <h4>{t('Verifica un permesso')} <span class="faint">· namespace {ns}</span></h4>
    <div class="form">
      <label>{t('Soggetto')}<input placeholder={t('io (vuoto) oppure system:serviceaccount:ns:nome')} bind:value={who} /></label>
      <label>{t('Verbo')}<select bind:value={verb}>{#each ['get', 'list', 'watch', 'create', 'update', 'patch', 'delete', 'exec'] as v}<option>{v}</option>{/each}</select></label>
      <label>{t('Risorsa')}<input bind:value={resource} /></label>
      <label>API group<input placeholder="apps" bind:value={group} /></label>
      <label>{t('Nome (opz.)')}<input bind:value={name} /></label>
      <button class="btn primary" onclick={check} disabled={busy || !resource}>{t('Verifica')}</button>
    </div>
    {#if res}
      <div class="res" class:ok={res.allowed} class:no={res.allowed === false}>
        {#if res.error}{res.error}{:else}{res.allowed ? t('✓ Consentito') : t('✗ Negato')}{#if res.reason}<span class="faint"> · {res.reason}</span>{/if}{/if}
      </div>
    {/if}
  </section>
  <section>
    <h4>{t('I miei permessi')} <span class="faint">· namespace {ns}</span></h4>
    {#if err}<div class="bad">{err}</div>{/if}
    <div class="r hd"><span>{t('Verbi')}</span><span>API group</span><span>{t('Risorse')}</span><span>{t('Nomi')}</span></div>
    {#each rules as r}<div class="r mono"><span>{j(r.verbs)}</span><span>{j(r.groups ?? r.urls)}</span><span>{j(r.resources)}</span><span>{j(r.names)}</span></div>{/each}
  </section>
</div>

<style>
  .v { overflow: auto; height: 100%; padding: 16px 18px; display: grid; gap: 20px; align-content: start; }
  h4 { margin: 0 0 10px; font-size: 11px; text-transform: uppercase; letter-spacing: .06em; font-weight: 500; color: var(--faint); }
  .form { display: flex; gap: 10px; align-items: end; flex-wrap: wrap; }
  label { display: grid; gap: 4px; color: var(--faint); font-size: 11px; } label input { width: 200px; } label select { width: 110px; }
  .res { margin-top: 12px; padding: 10px 12px; border: 1px solid var(--line2); border-radius: var(--r); } .res.ok { color: var(--ok); } .res.no { color: var(--bad); }
  .r { display: grid; grid-template-columns: 1.3fr 1fr 2fr 1fr; gap: 12px; padding: 6px 0; border-bottom: 1px solid var(--line); font-size: 12px; word-break: break-word; }
  .hd { color: var(--faint); font-size: 11px; text-transform: uppercase; font-family: inherit; }
  .bad { color: var(--bad); }
</style>
