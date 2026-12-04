<script lang="ts">
  import { S } from './store.svelte'
  import { P, t, ACCENTS } from './prefs.svelte'
  import { onMount } from 'svelte'
  import { About, Kubeconfigs, AddKubeconfig, RemoveKubeconfig, HiddenContexts, RestoreContexts, OpenURL, CheckUpdate } from '../../wailsjs/go/main/App'
  import Logo from './Logo.svelte'
  import { Palette, SlidersHorizontal, FileKey, Info, X, ExternalLink, FilePlus2 } from '@lucide/svelte'

  const sections = [['look', 'Aspetto', Palette], ['general', 'Generale', SlidersHorizontal], ['kube', 'Kubeconfig', FileKey], ['about', 'Informazioni', Info]] as const
  let sec = $state<string>('look')
  let info = $state<any>(null), files = $state<string[]>([]), hidden = $state<string[]>([])
  const close = () => (S.settings = false)

  async function refresh() { files = (await Kubeconfigs()) ?? []; hidden = (await HiddenContexts()) ?? [] }
  onMount(() => { About().then((i) => (info = i)); refresh() })
  async function add() { try { if (await AddKubeconfig()) { await S.reloadContexts(); await refresh() } } catch (e) { S.toast(String(e), 'err') } }
  async function rm(p: string) { await RemoveKubeconfig(p); await S.reloadContexts(); await refresh() }
  let upd = $state('')
  async function checkUpd() {
    try { const u = await CheckUpdate(); upd = u.newer ? t('Disponibile {v}', { v: u.latest }) + ' — ' + u.url : t('Sei aggiornato ({v})', { v: u.latest }) } catch (e) { upd = String(e) }
  }
  async function restore() { await RestoreContexts(); await S.reloadContexts(); await refresh() }
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && close()} />

<div class="page">
  <nav>
    <h3>{t('Impostazioni')}</h3>
    {#each sections as [k, label, I]}
      <button class:on={sec === k} onclick={() => (sec = k)}><I size={15} /> {t(label)}</button>
    {/each}
  </nav>

  <div class="pane">
    <button class="icon-btn closeb" title="Esc" onclick={close}><X size={16} /></button>
    <div class="col">
      {#if sec === 'look'}
        <h2>{t('Aspetto')}</h2>
        <div class="r"><span>{t('Tema')}</span>
          <div class="seg">{#each [['dark', 'Scuro'], ['light', 'Chiaro'], ['system', 'Sistema']] as [v, l]}<button class:on={P.theme === v} onclick={() => P.set({ theme: v as 'dark' | 'light' | 'system' })}>{t(l)}</button>{/each}</div></div>
        <div class="r"><span>{t('Colore d\'accento')}</span>
          <div class="sw">{#each Object.entries(ACCENTS) as [k, [d]]}<button class="dot" class:on={P.accent === k} style:background={d} title={k} aria-label={k} onclick={() => P.set({ accent: k })}></button>{/each}</div></div>
        <div class="r"><span>{t('Densità delle tabelle')}</span>
          <div class="seg">{#each [['compact', 'Compatta'], ['normal', 'Normale'], ['comfortable', 'Ampia']] as [v, l]}<button class:on={P.density === v} onclick={() => P.set({ density: v as 'compact' | 'normal' | 'comfortable' })}>{t(l)}</button>{/each}</div></div>
        <div class="r"><span>{t('Dimensione del testo')}</span>
          <div class="seg">{#each [12, 13, 14, 15] as v}<button class:on={P.fontSize === v} onclick={() => P.set({ fontSize: v })}>{v}</button>{/each}</div></div>
      {:else if sec === 'general'}
        <h2>{t('Generale')}</h2>
        <div class="r"><span>{t('Lingua')}</span>
          <div class="seg">{#each [['it', 'Italiano'], ['en', 'English']] as [v, l]}<button class:on={P.lang === v} onclick={() => P.set({ lang: v as 'it' | 'en' })}>{l}</button>{/each}</div></div>
        <div class="r"><span>{t('All\'avvio apri')}</span>
          <div class="seg">{#each [['cluster', 'Ultimo cluster'], ['fleet', 'Flotta']] as [v, l]}<button class:on={P.startView === v} onclick={() => P.set({ startView: v as 'cluster' | 'fleet' })}>{t(l)}</button>{/each}</div></div>
        <div class="r"><span>{t('Notifiche desktop per pod in errore e nodi NotReady')}</span>
          <div class="seg">{#each [[true, 'Sì'], [false, 'No']] as [v, l]}<button class:on={P.notify === v} onclick={() => P.set({ notify: v as boolean })}>{t(l as string)}</button>{/each}</div></div>
        <div class="r"><span>{t('Controlla gli aggiornamenti all\'avvio (contatta GitHub)')}</span>
          <div class="seg">{#each [[true, 'Sì'], [false, 'No']] as [v, l]}<button class:on={P.updateCheck === v} onclick={() => P.set({ updateCheck: v as boolean })}>{t(l as string)}</button>{/each}</div></div>
        <div class="r"><span class="faint">{t('Le preferenze sono salvate su questo computer.')}</span>
          <button class="btn sm" onclick={() => P.reset()}>{t('Ripristina predefiniti')}</button></div>
      {:else if sec === 'kube'}
        <h2>Kubeconfig</h2>
        <p class="dim">{t('Oltre a KUBECONFIG e ~/.kube/config, PodPilot legge i file che aggiungi qui.')}</p>
        {#each files as f}
          <div class="r"><span class="mono path" title={f}>{f}</span><button class="btn sm" onclick={() => rm(f)}>{t('Rimuovi')}</button></div>
        {:else}<div class="r faint">{t('Nessun file aggiunto.')}</div>{/each}
        <div class="actions">
          <button class="btn sm" onclick={add}><FilePlus2 size={14} /> {t('Aggiungi kubeconfig…')}</button>
          {#if hidden.length}<button class="btn sm" onclick={restore}>{t('Ripristina {n} nascosti', { n: hidden.length })}</button>{/if}
        </div>
      {:else}
        <div class="about">
          <Logo size={56} />
          <div><h2>PodPilot</h2><span class="dim">{t('Gestore Kubernetes multi-cluster')}</span></div>
        </div>
        {#if info}
          <dl>
            <dt>{t('Versione')}</dt><dd class="mono">{info.version}</dd>
            <dt>{t('Autore')}</dt><dd>{info.author}</dd>
            <dt>GitHub</dt><dd><button class="link" onclick={() => OpenURL(info.repo)}>{info.repo} <ExternalLink size={12} /></button></dd>
            <dt>{t('Sistema')}</dt><dd class="mono">{info.os} · {info.go}</dd>
            <dt>client-go</dt><dd class="mono">{info.client}</dd>
            <dt>{t('Aggiornamenti')}</dt><dd><button class="btn sm" onclick={checkUpd}>{t('Controlla ora')}</button> <span class="dim">{upd}</span></dd>
            <dt>{t('Configurazione')}</dt><dd class="mono path" title={info.config}>{info.config}</dd>
          </dl>
        {/if}
      {/if}
    </div>
  </div>
</div>

<style>
  .page { position: fixed; inset: 34px 0 0 0; z-index: 105; display: grid; grid-template-columns: 220px 1fr; background: var(--bg); }
  nav { background: var(--s1); border-right: 1px solid var(--line); padding: 14px 10px; display: flex; flex-direction: column; gap: 2px; }
  nav h3 { margin: 4px 8px 12px; font-size: 11px; text-transform: uppercase; letter-spacing: .06em; font-weight: 500; color: var(--faint); }
  nav button { display: flex; align-items: center; gap: 10px; background: none; border: 0; border-left: 2px solid transparent; border-radius: 0 var(--r) var(--r) 0; padding: 8px 10px; color: var(--dim); text-align: left; }
  nav button:hover { background: var(--s3); color: var(--text); } nav button.on { background: var(--s3); color: var(--text); border-left-color: var(--accent); }
  .pane { position: relative; overflow: auto; }
  .closeb { position: absolute; top: 12px; right: 14px; }
  .col { max-width: 640px; padding: 28px 32px; }
  h2 { margin: 0 0 14px; font-size: 18px; font-weight: 600; }
  p { margin: 0 0 10px; }
  .r { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 12px 0; border-bottom: 1px solid var(--line); }
  .path { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; }
  .actions { display: flex; gap: 8px; margin-top: 14px; }
  .seg { display: flex; border: 1px solid var(--line2); border-radius: var(--r); overflow: hidden; }
  .seg button { background: none; border: 0; padding: 4px 12px; color: var(--dim); border-right: 1px solid var(--line2); } .seg button:last-child { border: 0; }
  .seg button:hover { background: var(--s3); } .seg button.on { background: var(--accent); color: var(--on-accent); font-weight: 500; }
  .sw { display: flex; gap: 8px; }
  .dot { width: 20px; height: 20px; border-radius: 3px; border: 2px solid transparent; padding: 0; } .dot.on { outline: 2px solid var(--text); outline-offset: 1px; }
  .about { display: flex; align-items: center; gap: 18px; margin-bottom: 18px; } .about h2 { margin: 0 0 2px; }
  dl { display: grid; grid-template-columns: 140px 1fr; margin: 0; } dt, dd { padding: 10px 0; border-bottom: 1px solid var(--line); margin: 0; min-width: 0; } dt { color: var(--faint); }
  .link { background: none; border: 0; padding: 0; color: var(--accent); display: inline-flex; gap: 6px; align-items: center; } .link:hover { text-decoration: underline; }
</style>
