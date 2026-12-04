<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { S } from '../core/store.svelte'
  import Logo from '../ui/Logo.svelte'
  import KindIcon from '../ui/KindIcon.svelte'
  import { AddKubeconfig, RemoveContext, HiddenContexts, RestoreContexts } from '../../../wailsjs/go/app/App'
  import { groupKinds } from '../core/util'
  import { LayoutDashboard, Cable, ChevronRight, ChevronsUpDown, Check, Loader, FilePlus2, Package, Waypoints, LayoutGrid, X, Activity, HardDrive, Eraser, ShieldCheck, Star, History, GitBranch, Gauge, ShieldAlert, Bookmark, Table2 } from '@lucide/svelte'

  let menu = $state(false)
  let open = $state<Record<string, boolean>>({ Workloads: true })
  const groups = $derived(groupKinds(S.kinds))
  const builtin = $derived(groups.filter((g) => !g.custom))
  const custom = $derived(groups.filter((g) => g.custom))

  async function addKc() {
    menu = false
    try { const r = await AddKubeconfig(); if (r) { await S.reloadContexts(); S.toast('Kubeconfig aggiunto') } } catch (e) { S.toast(String(e), 'err') }
  }
  let hidden = $state<string[]>([])
  $effect(() => { if (menu) HiddenContexts().then((h) => (hidden = h ?? [])) })
  async function remove(e: Event, c: string) {
    e.stopPropagation()
    if (!(await S.ask(t('Rimuovere il cluster?'), t('«{c}» sparirà dall\'elenco. Il file kubeconfig non viene modificato e potrai ripristinarlo.', { c }), t('Rimuovi'), true))) return
    try {
      await RemoveContext(c); await S.reloadContexts()
      if (c === S.cluster && S.contexts.length) S.connect(S.contexts[0])
    } catch (err) { S.toast(String(err), 'err') }
  }
  async function restore() { await RestoreContexts(); await S.reloadContexts(); hidden = [] }
  function pick(c: string) { menu = false; if (c !== S.cluster) S.connect(c) }
</script>

<aside>
  <div class="brand"><Logo size={30} text /></div>

  <div class="switch">
    <button class="cur" onclick={() => (menu = !menu)}>
      <span class="dot" class:live={!S.connecting && !S.error && S.cluster}></span>
      <span class="grow">
        <span class="name">{S.cluster || 'Nessun cluster'}</span>
        <span class="ver faint">{S.connecting ? 'connessione…' : S.version}</span>
      </span>
      <ChevronsUpDown size={14} />
    </button>
    {#if menu}
      <div class="pop card">
        {#each S.contexts as c}
          <div class="row">
            <button class="opt" onclick={() => pick(c)}>
              <span class="grow">{c}</span>{#if c === S.cluster}<Check size={14} />{/if}
            </button>
            <button class="rm" title={t('Rimuovi dall\'elenco')} onclick={(e) => remove(e, c)}><X size={13} /></button>
          </div>
        {:else}<div class="dim p">{t('Nessun contesto in kubeconfig')}</div>{/each}
        {#if hidden.length}<button class="opt faint" onclick={restore}>{t('Ripristina {n} nascosti', { n: hidden.length })}</button>{/if}
        <button class="opt add" onclick={addKc}><FilePlus2 size={14} /> {t('Aggiungi kubeconfig…')}</button>
      </div>
    {/if}
  </div>

  <nav>
    <button class="item" class:active={S.view === 'fleet'} onclick={() => S.show('fleet')}>
      <LayoutGrid size={15} /> {t('Flotta')}
    </button>
    {#if S.connecting}<div class="dim p"><Loader size={14} class="spin" /> {t('Scopro le risorse…')}</div>{/if}
    <button class="item" class:active={S.view === 'overview'} onclick={() => S.show('overview')} disabled={!S.kinds.length}>
      <LayoutDashboard size={15} /> Overview
    </button>
    <button class="item" class:active={S.view === 'forwards'} onclick={() => S.show('forwards')}>
      <Cable size={15} /> Port forward
      {#if S.forwards.length}<span class="badge">{S.forwards.length}</span>{/if}
    </button>

    <button class="item" class:active={S.view === 'topology'} onclick={() => S.show('topology')} disabled={!S.kinds.length}>
      <Waypoints size={15} /> {t('Mappa')}
    </button>
    <button class="item" class:active={S.view === 'helm'} onclick={() => S.show('helm')} disabled={!S.kinds.length}>
      <Package size={15} /> Helm
    </button>

    <button class="grp" onclick={() => (open['Strumenti'] = !(open['Strumenti'] ?? true))}>
      <ChevronRight size={12} class={open['Strumenti'] ?? true ? 'rot' : ''} /> {t('Strumenti')}
    </button>
    {#if open['Strumenti'] ?? true}
      {#each [{ v: 'events', label: 'Eventi', I: Activity }, { v: 'storage', label: 'Storage', I: HardDrive }, { v: 'unused', label: 'Risorse inutilizzate', I: Eraser }, { v: 'rbac', label: 'Permessi (RBAC)', I: ShieldCheck }, { v: 'security', label: 'Sicurezza', I: ShieldAlert }, { v: 'sizing', label: 'Dimensionamento', I: Gauge }, { v: 'gitops', label: 'GitOps', I: GitBranch }, { v: 'history', label: 'Cronologia', I: History }] as { v, label, I }}
        <button class="item sub" class:active={S.view === v} onclick={() => S.show(v as 'events')} disabled={!S.kinds.length}><I size={14} /> {t(label)}</button>
      {/each}
    {/if}
    {#if S.customViews.length}
      <button class="grp" onclick={() => (open['Viste'] = !(open['Viste'] ?? true))}>
        <ChevronRight size={12} class={open['Viste'] ?? true ? 'rot' : ''} /> {t('Viste personalizzate')}
      </button>
      {#if open['Viste'] ?? true}
        {#each S.customViews as v}
          <button class="item sub" class:active={S.view === 'custom' && S.custom === v.name} onclick={() => S.showCustom(v.name)} disabled={!S.kinds.length}><Table2 size={14} /> {v.name}</button>
        {/each}
      {/if}
    {/if}
    {#if S.saved.length}
      <button class="grp" onclick={() => (open['Salvate'] = !(open['Salvate'] ?? true))}>
        <ChevronRight size={12} class={open['Salvate'] ?? true ? 'rot' : ''} /> {t('Viste salvate')}
      </button>
      {#if open['Salvate'] ?? true}
        {#each S.saved as v}
          <div class="srow"><button class="item sub" onclick={() => S.applyView(v)} title={v.cluster}><Bookmark size={13} /> <span class="fn">{v.name}</span></button>
            <button class="rm" title={t('Rimuovi')} onclick={() => S.removeView(v.name)}><X size={12} /></button></div>
        {/each}
      {/if}
    {/if}
    {#if S.favs.length}
      <button class="grp" onclick={() => (open['Preferiti'] = !(open['Preferiti'] ?? true))}>
        <ChevronRight size={12} class={open['Preferiti'] ?? true ? 'rot' : ''} /> {t('Preferiti')}
      </button>
      {#if open['Preferiti'] ?? true}
        {#each S.favs as f}
          <button class="item sub" onclick={() => S.openFav(f)} title="{f.cluster} · {f.kind}"><Star size={13} /> <span class="fn">{f.name}</span></button>
        {/each}
      {/if}
    {/if}

    {#each [...builtin, ...custom] as g}
      <button class="grp" onclick={() => (open[g.name] = !open[g.name])}>
        <ChevronRight size={12} class={open[g.name] ? 'rot' : ''} /> {g.name}
        {#if g.custom}<span class="tag">CRD</span>{/if}
      </button>
      {#if open[g.name] || (S.kind && g.kinds.some((k) => k.ref === S.ref) && S.view === 'resource' && open[g.name] !== false)}
        {#each g.kinds as k}
          <button class="item sub" class:active={S.view === 'resource' && S.ref === k.ref} onclick={() => S.go(k.ref)}><KindIcon resource={k.resource} size={15} />{k.kind}</button>
        {/each}
      {/if}
    {/each}
  </nav>
</aside>

<style>
  aside { background: var(--s1); border-right: 1px solid var(--line); display: flex; flex-direction: column; min-height: 0; width: 232px; }
  .brand { padding: 14px 14px 12px; border-bottom: 1px solid var(--line); }
  .switch { position: relative; padding: 10px 10px 8px; }
  .cur { width: 100%; display: flex; align-items: center; gap: 9px; background: var(--s2); border: 1px solid var(--line2); border-radius: var(--r); padding: 6px 9px; text-align: left; }
  .cur:hover { border-color: var(--faint); }
  .grow { flex: 1; min-width: 0; display: flex; flex-direction: column; }
  .name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-weight: 600; }
  .ver { font-size: 11px; font-family: var(--mono); }
  .dot { width: 7px; height: 7px; border-radius: 1px; background: var(--faint); flex: none; }
  .dot.live { background: var(--route); box-shadow: var(--glow) var(--route); } /* the active route */
  .pop { position: absolute; left: 10px; right: 10px; top: 56px; z-index: 30; padding: 3px; max-height: 320px; overflow: auto; background: var(--s2); border-color: var(--line2); box-shadow: 0 8px 24px #0009; }
  .opt { display: flex; width: 100%; background: none; border: 0; padding: 6px 8px; border-radius: 3px; text-align: left; }
  .row { display: flex; align-items: center; } .row .opt { flex: 1; }
  .fn { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .rm { background: none; border: 0; color: var(--faint); padding: 6px; border-radius: 3px; opacity: 0; } .row:hover .rm { opacity: 1; } .rm:hover { color: var(--bad); background: var(--s4); }
  .opt:hover { background: var(--s4); }
  .opt.add { margin-top: 3px; border-top: 1px solid var(--line2); border-radius: 0; color: var(--accent); gap: 8px; align-items: center; }
  nav { flex: 1; overflow: auto; padding: 4px 6px 16px; }
  .item { display: flex; align-items: center; gap: 9px; width: 100%; background: none; border: 0; border-left: 2px solid transparent; padding: 5px 10px; border-radius: 0 4px 4px 0; color: var(--dim); text-align: left; }
  .item:hover:not(:disabled) { background: var(--s2); color: var(--text); }
  .item:disabled { opacity: .4; }
  .item.active { background: linear-gradient(90deg, color-mix(in srgb, var(--accent) 14%, var(--s2)), var(--s2) 70%); color: var(--text); border-left-color: var(--accent); }
  .item.sub { padding-left: 18px; }
  .grp { display: flex; align-items: center; gap: 5px; width: 100%; margin-top: 10px; background: none; border: 0; padding: 4px 8px; color: var(--faint); font-size: 11.5px; font-weight: 500; }
  .grp:hover { color: var(--dim); }
  .grp :global(.rot) { transform: rotate(90deg); }
  .tag { font-size: 9.5px; padding: 0 4px; border-radius: 2px; border: 1px solid var(--line2); color: var(--faint); margin-left: auto; font-family: var(--mono); }
  .badge { margin-left: auto; background: var(--accent); color: var(--on-accent); font-weight: 600; font-size: 10.5px; padding: 0 5px; border-radius: 2px; font-family: var(--mono); }
  .srow { display: flex; align-items: center; } .srow .item { flex: 1; min-width: 0; } .srow .rm { opacity: 0; } .srow:hover .rm { opacity: 1; }
  .p { padding: 10px; font-size: 12px; display: flex; gap: 6px; align-items: center; }
</style>
