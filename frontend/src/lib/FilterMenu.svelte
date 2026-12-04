<script lang="ts">
  import { S } from './store.svelte'
  import { P, t } from './prefs.svelte'
  import { Filter, Bookmark, X, Trash2 } from '@lucide/svelte'

  let open = $state(false), name = $state('')
  const EX: [string, string][] = [
    ['status:crash|error', 'stato contiene…'], ['restarts>3', 'maggiore di'], ['age<1h', 'più recenti di 1 ora'],
    ['ns:prod -ns:kube-system', 'namespace, esclusioni'], ['app=web', 'label'], ['is:problem', 'solo risorse in errore'], ['/^api-\\d+$/', 'espressione regolare'],
  ]
  const active = $derived(/[:=<>!]|\/.+\//.test(S.filter))
  function save() {
    if (!name.trim() || !S.filter.trim()) return
    P.set({ saved: [...P.saved.filter((x) => x.name !== name.trim()), { name: name.trim(), q: S.filter }] }); name = ''
  }
  function apply(q: string) { S.filter = q; open = false }
  const togglePb = () => (S.filter.includes('is:problem') ? (S.filter = S.filter.replace(/\s*is:problem/g, '').trim()) : (S.filter = (S.filter + ' is:problem').trim()))
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && open && (open = false)} onclick={(e) => open && !(e.target as Element).closest('.fm') && (open = false)} />

<div class="fm">
  <button class="icon-btn" class:on={open || active} title={t('Filtri avanzati')} onclick={() => (open = !open)}><Filter size={16} /></button>
  {#if open}
    <div class="pop card" role="dialog">
      <div class="top"><b>{t('Filtri avanzati')}</b><span style="flex:1"></span><button class="icon-btn" onclick={() => (open = false)}><X size={14} /></button></div>
      <button class="btn sm" class:primary={S.filter.includes('is:problem')} onclick={togglePb}>{t('Solo problemi')}</button>

      <h5>{t('Sintassi')}</h5>
      {#each EX as [q, d]}<button class="ex" onclick={() => apply((S.filter + ' ' + q).trim())}><span class="mono">{q}</span><span class="faint">{t(d)}</span></button>{/each}

      <h5>{t('Filtri salvati')}</h5>
      {#each P.saved as f}
        <div class="sv"><button class="ex" onclick={() => apply(f.q)}><Bookmark size={12} /><b>{f.name}</b><span class="mono faint">{f.q}</span></button>
          <button class="icon-btn" onclick={() => P.set({ saved: P.saved.filter((x) => x !== f) })}><Trash2 size={13} /></button></div>
      {:else}<div class="faint p">{t('Nessun filtro salvato')}</div>{/each}
      <div class="add"><input placeholder={t('Nome del filtro')} bind:value={name} onkeydown={(e) => e.key === 'Enter' && save()} />
        <button class="btn sm" onclick={save} disabled={!name.trim() || !S.filter.trim()}>{t('Salva corrente')}</button></div>
    </div>
  {/if}
</div>

<style>
  .fm { position: relative; }
  .pop { position: absolute; right: 0; top: 34px; width: 360px; padding: 12px; z-index: 40; background: var(--s2); border-color: var(--line2); box-shadow: 0 8px 24px #0009; display: grid; gap: 4px; }
  .top { display: flex; align-items: center; margin-bottom: 6px; }
  h5 { margin: 10px 0 2px; font-size: 11px; font-weight: 500; text-transform: uppercase; letter-spacing: .05em; color: var(--faint); }
  .ex { display: flex; gap: 10px; align-items: baseline; justify-content: space-between; background: none; border: 0; padding: 3px 4px; border-radius: 3px; text-align: left; width: 100%; min-width: 0; }
  .ex:hover { background: var(--s4); } .ex span { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .sv { display: flex; align-items: center; } .p { padding: 4px; }
  .add { display: flex; gap: 6px; margin-top: 8px; } .add input { flex: 1; min-width: 0; }
</style>
