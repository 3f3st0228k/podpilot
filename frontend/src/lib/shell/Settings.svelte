<script lang="ts">
  import { S } from '../core/store.svelte'
  import { P, t, ACCENTS } from '../core/prefs.svelte'
  import { onMount } from 'svelte'
  import { About, Kubeconfigs, AddKubeconfig, RemoveKubeconfig, HiddenContexts, RestoreContexts, OpenURL, CheckUpdate, SetProtection, ExportBundle, ImportBundle, SaveCustomViews } from '../../../wailsjs/go/app/App'
  import Logo from '../ui/Logo.svelte'
  import { Palette, SlidersHorizontal, FileKey, Info, X, ExternalLink, FilePlus2, Table2, Plus, Trash2, Download, Upload } from '@lucide/svelte'

  const sections = [['look', 'Aspetto', Palette], ['general', 'Generale', SlidersHorizontal], ['kube', 'Kubeconfig', FileKey], ['views', 'Viste personalizzate', Table2], ['backup', 'Backup', Download], ['about', 'Informazioni', Info]] as const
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
  async function protect(c: string, mode: string) {
    try { await SetProtection(c, mode); await S.loadLocal() } catch (e) { S.toast(String(e), 'err') }
  }
  // custom views: a resource and the fields to show as columns
  let vs = $state<{ name: string; ref: string; columns: { title: string; path: string }[] }[]>([])
  $effect(() => { vs = JSON.parse(JSON.stringify(S.customViews)) })
  async function saveViews() {
    try { await SaveCustomViews(vs.filter((v) => v.name && v.ref) as any); await S.loadLocal(); S.toast(t('Salvato')) } catch (e) { S.toast(String(e), 'err') }
  }
  const addView = () => (vs = [...vs, { name: '', ref: S.kinds[0]?.ref ?? '', columns: [{ title: '', path: '' }] }])
  const CLIENT_KEYS = ['pp.prefs', 'pp.favs', 'pp.sviews']
  async function exportAll() {
    const client = JSON.stringify(Object.fromEntries(CLIENT_KEYS.map((k) => [k, localStorage.getItem(k)])))
    try { const p = await ExportBundle(client); if (p) S.toast(t('Esportato in {p}', { p })) } catch (e) { S.toast(String(e), 'err') }
  }
  async function importAll() {
    try {
      const client = await ImportBundle()
      await S.loadLocal(); await S.reloadContexts()
      if (!client) return // cancelled, or a bundle without browser-side data
      for (const [k, v] of Object.entries(JSON.parse(client) as Record<string, string | null>)) if (CLIENT_KEYS.includes(k) && v) localStorage.setItem(k, v)
      S.toast(t('Importato: riavvio per applicare')); setTimeout(() => location.reload(), 900)
    } catch (e) { S.toast(String(e), 'err') }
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
        <h3 class="sub">{t('Protezione per cluster')}</h3>
        <p class="dim">{t('«Conferma» chiede di scrivere il nome del cluster prima di ogni azione distruttiva. «Sola lettura» blocca ogni modifica.')}</p>
        {#each S.contexts as c}
          <div class="r"><span class="mono path" title={c}>{c}</span>
            <div class="seg">{#each [['', 'Normale'], ['confirm', 'Conferma'], ['readonly', 'Sola lettura']] as [v, l]}<button class:on={(S.protect[c] ?? '') === v} onclick={() => protect(c, v)}>{t(l)}</button>{/each}</div></div>
        {/each}
        <div class="actions">
          <button class="btn sm" onclick={add}><FilePlus2 size={14} /> {t('Aggiungi kubeconfig…')}</button>
          {#if hidden.length}<button class="btn sm" onclick={restore}>{t('Ripristina {n} nascosti', { n: hidden.length })}</button>{/if}
        </div>
      {:else if sec === 'views'}
        <h2>{t('Viste personalizzate')}</h2>
        <p class="dim">{t('Una tabella tua per qualsiasi risorsa, con le colonne che scegli tu. Il percorso è un campo del manifest, ad esempio status.sync.status.')}</p>
        {#each vs as v, i}
          <div class="vw">
            <div class="vh"><input placeholder={t('Nome')} bind:value={v.name} />
              <select bind:value={v.ref}>{#each S.kinds as k}<option value={k.ref}>{k.kind}{k.group ? ' · ' + k.group : ''}</option>{/each}</select>
              <button class="icon-btn" title={t('Rimuovi')} onclick={() => (vs = vs.filter((_, j) => j !== i))}><Trash2 size={14} /></button></div>
            {#each v.columns as c, j}
              <div class="vc"><input placeholder={t('Titolo')} bind:value={c.title} /><input class="mono" placeholder="status.phase" bind:value={c.path} />
                <button class="icon-btn" onclick={() => (v.columns = v.columns.filter((_, k) => k !== j))}><X size={13} /></button></div>
            {/each}
            <button class="btn sm ghost" onclick={() => v.columns.push({ title: '', path: '' })}><Plus size={13} /> {t('Colonna')}</button>
          </div>
        {/each}
        <div class="actions"><button class="btn sm" onclick={addView}><Plus size={14} /> {t('Nuova vista')}</button>
          <button class="btn sm primary" onclick={saveViews}>{t('Salva')}</button></div>
      {:else if sec === 'backup'}
        <h2>Backup</h2>
        <p class="dim">{t('Un file con preferenze, preferiti, viste, protezioni, port-forward salvati e cluster nascosti. I kubeconfig e le credenziali non sono inclusi.')}</p>
        <div class="actions"><button class="btn sm" onclick={exportAll}><Download size={14} /> {t('Esporta…')}</button>
          <button class="btn sm" onclick={importAll}><Upload size={14} /> {t('Importa…')}</button></div>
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
  nav h3 { margin: 4px 8px 12px; font-size: 11px; font-weight: 500; color: var(--faint); }
  nav button { display: flex; align-items: center; gap: 10px; background: none; border: 0; border-left: 2px solid transparent; border-radius: 0 var(--r) var(--r) 0; padding: 8px 10px; color: var(--dim); text-align: left; }
  nav button:hover { background: var(--s3); color: var(--text); } nav button.on { background: var(--s3); color: var(--text); border-left-color: var(--accent); }
  .pane { position: relative; overflow: auto; }
  .closeb { position: absolute; top: 12px; right: 14px; }
  .col { max-width: 640px; padding: 28px 32px; }
  h2 { margin: 0 0 14px; font-size: 18px; font-weight: 600; }
  p { margin: 0 0 10px; }
  .r { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 12px 0; border-bottom: 1px solid var(--line); }
  .path { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0; }
  .sub { margin: 24px 0 6px; font-size: 13px; font-weight: 600; }
  .vw { border: 1px solid var(--line2); border-radius: var(--r); padding: 10px; margin: 10px 0; display: grid; gap: 6px; }
  .vh, .vc { display: flex; gap: 6px; } .vh input, .vc input { flex: 1; min-width: 0; }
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
