<script lang="ts">
  import { t } from '../core/prefs.svelte'
  // value: "kind/name/state/reason;..." (kind i=init c=container e=ephemeral; state r n w d e), built by the backend
  let { value }: { value: string } = $props()
  const items = $derived(value ? value.split(';').map((p) => { const [kind, name, state, reason] = p.split('/'); return { kind, name, state, reason } }) : [])
  const label = (s: string) => ({ r: 'in esecuzione', n: 'in esecuzione, non pronto', w: 'in attesa', d: 'completato', e: 'errore' })[s] ?? s
</script>

<span class="dots">
  {#each items as c}
    <i class="s-{c.state}" class:init={c.kind === 'i'} class:dbg={c.kind === 'e'} title="{c.name} · {t(label(c.state))}{c.reason ? ' (' + c.reason + ')' : ''}"></i>
  {/each}
</span>

<style>
  .dots { display: inline-flex; gap: 3px; align-items: center; }
  i { width: 8px; height: 8px; border-radius: 2px; background: var(--faint); }
  .s-r { background: var(--ok); } .s-n, .s-w { background: var(--warn); } .s-e { background: var(--bad); } .s-d { background: var(--dim); }
  .init { background: none; box-shadow: inset 0 0 0 1.5px currentColor; } .init.s-r { color: var(--ok); } .init.s-d { color: var(--dim); } .init.s-w { color: var(--warn); } .init.s-e { color: var(--bad); }
  .dbg { border-radius: 4px; }
</style>
