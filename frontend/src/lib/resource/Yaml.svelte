<script lang="ts">
  import { onMount } from 'svelte'
  import { EditorView, basicSetup } from 'codemirror'
  import { keymap } from '@codemirror/view'
  import { Prec } from '@codemirror/state'
  import { yaml } from '@codemirror/lang-yaml'
  import { oneDark } from '@codemirror/theme-one-dark'
  import { Save, RotateCcw } from '@lucide/svelte'
  import { P, t } from '../core/prefs.svelte'

  let { value = '', saveLabel = 'Salva', onsave, onreload }: {
    value?: string; saveLabel?: string; onsave: (text: string) => Promise<void>; onreload?: () => void
  } = $props()

  let host: HTMLDivElement
  let view: EditorView
  let dirty = $state(false), busy = $state(false)

  async function save() {
    busy = true
    // onsave reports its own errors (toast / cancelled review): keep the editor dirty and stay quiet here
    try { await onsave(view.state.doc.toString()); dirty = false } catch {} finally { busy = false }
  }

  onMount(() => {
    view = new EditorView({
      parent: host,
      doc: value,
      extensions: [
        basicSetup, yaml(), ...(P.resolved === 'dark' ? [oneDark] : []),
        keymap.of([{ key: 'Mod-s', run: () => (save(), true) }]),
        EditorView.updateListener.of((u) => { if (u.docChanged) dirty = true }),
        // Prec.highest: extensions listed earlier win, and oneDark paints its own grey background
        Prec.highest(EditorView.theme({
          '&': { height: '100%', backgroundColor: 'var(--code)', fontSize: '12.5px' },
          '.cm-scroller': { fontFamily: 'var(--mono)' },
          '.cm-gutters': { backgroundColor: 'transparent', border: 'none', color: 'var(--faint)' },
          '.cm-activeLine, .cm-activeLineGutter': { backgroundColor: 'color-mix(in srgb, var(--accent) 7%, transparent)' },
        })),
      ],
    })
    return () => view.destroy()
  })
</script>

<div class="ed">
  <div class="bar">
    <span class="faint">{dirty ? '● modificato' : 'Ctrl+S per salvare'}</span>
    <span class="grow"></span>
    {#if onreload}<button class="btn sm ghost" onclick={onreload}><RotateCcw size={13} /> {t('Ricarica')}</button>{/if}
    <button class="btn sm primary" onclick={save} disabled={busy || !dirty}><Save size={13} /> {saveLabel}</button>
  </div>
  <div class="host" bind:this={host}></div>
</div>

<style>
  .ed { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  .bar { display: flex; align-items: center; gap: 8px; padding: 6px 12px; border-bottom: 1px solid var(--line); font-size: 12px; }
  .grow { flex: 1; }
  .host { flex: 1; min-height: 0; overflow: hidden; }
</style>
