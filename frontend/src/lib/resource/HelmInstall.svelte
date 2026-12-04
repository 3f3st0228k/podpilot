<script lang="ts">
  import { HelmInstall, HelmShowValues } from '../../../wailsjs/go/app/App'
  import { S } from '../core/store.svelte'
  import { t } from '../core/prefs.svelte'

  const d = $derived(S.helmInstall!)
  let release = $state(S.helmInstall!.release), ns = $state(S.helmInstall!.ns || S.ns || 'default')
  let chart = $state(''), repo = $state(''), version = $state(''), values = $state(''), busy = $state(false), out = $state(''), err = $state('')
  async function show() {
    busy = true; err = ''
    try { values = await HelmShowValues(chart, repo, version) } catch (e) { err = String(e) }
    busy = false
  }
  async function go() {
    busy = true; err = ''; out = ''
    try { out = await HelmInstall(S.cluster, ns, release, chart, repo, version, values, d.upgrade); S.toast(d.upgrade ? t('Release aggiornata') : t('Release installata')) }
    catch (e) { err = String(e) }
    busy = false
  }
  const close = () => (S.helmInstall = null)
</script>

<div class="back" role="presentation" onclick={close}>
  <div class="dlg card" role="dialog" tabindex="-1" onclick={(e) => e.stopPropagation()} onkeydown={(e) => e.key === 'Escape' && close()}>
    <div class="top"><b>{d.upgrade ? t('Aggiorna release') : t('Installa chart')}</b><span class="dim">{S.cluster}</span></div>
    <div class="form">
      <label>{t('Release')}<input bind:value={release} disabled={d.upgrade} /></label>
      <label>Namespace<input bind:value={ns} disabled={d.upgrade} /></label>
      <label class="w">{t('Chart (percorso, repo/nome o oci://)')}<input placeholder="nginx  ·  oci://registry-1.docker.io/bitnamicharts/nginx" bind:value={chart} /></label>
      <label>{t('URL del repository (opz.)')}<input placeholder="https://charts.bitnami.com/bitnami" bind:value={repo} /></label>
      <label>{t('Versione (opz.)')}<input bind:value={version} /></label>
    </div>
    <div class="vh"><span class="dim">values.yaml {d.upgrade ? t('(vuoto = mantieni i valori attuali)') : ''}</span><span style="flex:1"></span>
      <button class="btn sm" onclick={show} disabled={!chart || busy}>{t('Carica i valori predefiniti')}</button></div>
    <textarea class="mono" spellcheck="false" bind:value={values}></textarea>
    {#if err}<div class="msg bad">{err}</div>{/if}
    {#if out}<pre class="msg mono">{out}</pre>{/if}
    <div class="acts"><span class="faint">{t('Richiede il comando helm nel PATH.')}</span><span style="flex:1"></span>
      <button class="btn" onclick={close}>{t('Chiudi')}</button>
      <button class="btn primary" onclick={go} disabled={busy || !chart || !release}>{d.upgrade ? t('Aggiorna') : t('Installa')}</button></div>
  </div>
</div>

<style>
  .back { position: fixed; inset: 0; z-index: 115; background: #000a; display: grid; place-items: center; }
  .dlg { width: min(760px, 94vw); max-height: 88vh; display: flex; flex-direction: column; background: var(--s1); border-color: var(--line2); box-shadow: 0 16px 48px #000c; }
  .top { display: flex; align-items: baseline; gap: 12px; padding: 12px 16px; border-bottom: 1px solid var(--line); }
  .form { display: flex; flex-wrap: wrap; gap: 10px; padding: 12px 16px; }
  label { display: grid; gap: 4px; color: var(--faint); font-size: 11px; flex: 1 1 200px; } label.w { flex-basis: 100%; }
  .vh { display: flex; align-items: center; padding: 0 16px 6px; }
  textarea { margin: 0 16px; height: 220px; resize: vertical; background: var(--code); color: var(--code-text); border: 1px solid var(--line2); border-radius: var(--r); padding: 8px; }
  .msg { margin: 8px 16px 0; white-space: pre-wrap; max-height: 120px; overflow: auto; } .bad { color: var(--bad); }
  .acts { display: flex; align-items: center; gap: 8px; padding: 12px 16px; }
</style>
