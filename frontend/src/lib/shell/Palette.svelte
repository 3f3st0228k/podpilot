<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { S } from '../core/store.svelte'
  import { Search } from '@lucide/svelte'
  import { tick } from 'svelte'
  import { NewWindow } from '../../../wailsjs/go/app/App'

  let q = $state(''), idx = $state(0)
  let input: HTMLInputElement
  type Item = { label: string; hint: string; run: () => void }

  const all = $derived<Item[]>([
    { label: 'Overview', hint: 'vista', run: () => S.show('overview') },
    { label: 'Port forward', hint: 'vista', run: () => S.show('forwards') },
    { label: 'Helm', hint: 'vista', run: () => S.show('helm') },
    { label: 'Mappa', hint: 'vista', run: () => S.show('topology') },
    { label: 'Flotta', hint: 'vista', run: () => S.show('fleet') },
    { label: 'Eventi', hint: 'vista', run: () => S.show('events') },
    { label: 'Storage', hint: 'vista', run: () => S.show('storage') },
    { label: 'Risorse inutilizzate', hint: 'vista', run: () => S.show('unused') },
    { label: 'Permessi (RBAC)', hint: 'vista', run: () => S.show('rbac') },
    { label: 'Sicurezza', hint: 'vista', run: () => S.show('security') },
    { label: 'Dimensionamento', hint: 'vista', run: () => S.show('sizing') },
    { label: 'GitOps', hint: 'vista', run: () => S.show('gitops') },
    { label: 'Cronologia', hint: 'vista', run: () => S.show('history') },
    ...S.saved.map((v) => ({ label: v.name, hint: 'vista salvata · ' + v.cluster, run: () => S.applyView(v) })),
    ...S.customViews.map((v) => ({ label: v.name, hint: 'vista personalizzata', run: () => S.showCustom(v.name) })),
    { label: 'Terminale', hint: 'vista', run: () => (S.dock = true) },
    { label: 'Nuova finestra', hint: 'azione', run: () => { NewWindow(S.cluster) } },
    ...S.favs.map((f) => ({ label: f.name, hint: 'preferito · ' + f.cluster, run: () => S.openFav(f) })),
    ...S.recent.map((f) => ({ label: f.name, hint: 'recente · ' + f.cluster, run: () => S.openFav(f) })),
    { label: 'Impostazioni', hint: 'azione', run: () => (S.settings = true) },
    { label: 'Apply YAML…', hint: 'azione', run: () => (S.applyOpen = true) },
    ...S.contexts.map((c) => ({ label: c, hint: 'cluster', run: () => S.connect(c) })),
    ...S.kinds.map((k) => ({ label: k.kind, hint: k.group || 'core', run: () => S.go(k.ref) })),
    { label: 'Tutti i namespace', hint: 'namespace', run: () => S.setNs('') },
    ...S.namespaces.map((n) => ({ label: n, hint: 'namespace', run: () => S.setNs(n) })),
  ])
  const items = $derived.by(() => {
    const t = q.trim().toLowerCase()
    if (t.startsWith('podpilot://')) return [{ label: 'Apri link', hint: 'link', run: () => S.openLink(q.trim()) }]
    if (!t) return all.slice(0, 40)
    return all.map((i) => ({ i, s: score(i.label.toLowerCase() + ' ' + i.hint, t) })).filter((x) => x.s >= 0).sort((a, b) => a.s - b.s).map((x) => x.i).slice(0, 40)
  })
  // subsequence match; lower = better (prefix beats contains beats fuzzy)
  function score(s: string, t: string) {
    if (s.startsWith(t)) return 0
    const p = s.indexOf(t); if (p >= 0) return 1 + p / 100
    let j = 0; for (const ch of s) if (ch === t[j]) j++
    return j === t.length ? 5 : -1
  }
  $effect(() => { q; idx = 0 })
  $effect(() => { tick().then(() => input?.focus()) })

  function key(e: KeyboardEvent) {
    if (e.key === 'ArrowDown') { idx = Math.min(idx + 1, items.length - 1); e.preventDefault() }
    else if (e.key === 'ArrowUp') { idx = Math.max(idx - 1, 0); e.preventDefault() }
    else if (e.key === 'Enter' && items[idx]) { run(items[idx]) }
    else if (e.key === 'Escape') S.palette = false
  }
  function run(i: Item) { S.palette = false; i.run() }
</script>

<div class="back" role="presentation" onclick={() => (S.palette = false)}>
  <div class="box card" role="dialog" tabindex="-1" onclick={(e) => e.stopPropagation()} onkeydown={key}>
    <div class="in"><Search size={16} /><input bind:this={input} bind:value={q} placeholder={t('Vai a cluster, risorsa, namespace…')} /></div>
    <div class="list">
      {#each items as it, n}
        <button class="it" class:on={n === idx} onmousemove={() => (idx = n)} onclick={() => run(it)}>
          <span>{t(it.label)}</span><span class="faint">{t(it.hint)}</span>
        </button>
      {:else}<div class="dim" style="padding:16px">{t('Nessun risultato')}</div>{/each}
    </div>
  </div>
</div>

<style>
  .back { position: fixed; inset: 0; z-index: 100; background: #000a; display: grid; justify-items: center; align-items: start; padding-top: 12vh; }
  .box { width: min(600px, 90vw); background: var(--s1); border-color: var(--line2); box-shadow: 0 16px 48px #000c; overflow: hidden; }
  .in { display: flex; gap: 10px; align-items: center; padding: 0 12px; border-bottom: 1px solid var(--line); color: var(--faint); }
  .in input { flex: 1; border: 0; background: none; padding: 12px 0; font-size: 14px; }
  .list { max-height: 360px; overflow: auto; padding: 4px; }
  .it { display: flex; justify-content: space-between; width: 100%; background: none; border: 0; padding: 6px 10px; border-radius: 3px; text-align: left; }
  .it.on { background: var(--s3); box-shadow: inset 2px 0 var(--accent); }
</style>
