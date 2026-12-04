<script lang="ts">
  import { t } from '../core/prefs.svelte'
  import { S } from '../core/store.svelte'
  import Yaml from './Yaml.svelte'
  import { ApplyManifest } from '../../../wailsjs/go/app/App'
  import { X } from '@lucide/svelte'

  const tpl = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: example
spec:
  replicas: 1
  selector:
    matchLabels: { app: example }
  template:
    metadata:
      labels: { app: example }
    spec:
      containers:
        - name: web
          image: nginx:alpine
`
  async function apply(text: string) {
    try {
      const r = await ApplyManifest(S.cluster, text, S.ns)
      S.toast((r ?? []).join('\n') || t('Nulla da applicare'))
      S.applyOpen = false
    } catch (e) { S.toast(String(e), 'err'); throw e }
  }
</script>

<div class="back" role="presentation" onclick={() => (S.applyOpen = false)}>
  <div class="dlg card" role="dialog" tabindex="-1" onclick={(e) => e.stopPropagation()} onkeydown={(e) => e.key === 'Escape' && (S.applyOpen = false)}>
    <div class="top"><b>Apply YAML</b><span class="dim">{t('server-side apply su')} <b>{S.cluster}</b> {t('· namespace di default:')} {S.ns || 'default'}</span>
      <span style="flex:1"></span><button class="icon-btn" onclick={() => (S.applyOpen = false)}><X size={16} /></button></div>
    <div class="body"><Yaml value={tpl} saveLabel="Apply" onsave={apply} /></div>
  </div>
</div>

<style>
  .back { position: fixed; inset: 0; z-index: 100; background: #000a; display: grid; place-items: center; }
  .dlg { width: min(860px, 92vw); height: min(640px, 86vh); background: var(--s1); border-color: var(--line2); display: flex; flex-direction: column; box-shadow: 0 16px 48px #000c; }
  .top { display: flex; align-items: center; gap: 12px; padding: 10px 14px; border-bottom: 1px solid var(--line); }
  .body { flex: 1; min-height: 0; }
</style>
