<script lang="ts">
  let { size = 28, text = false }: { size?: number; text?: boolean } = $props()
  const id = 'lg' + Math.random().toString(36).slice(2, 7)
</script>

<span class="logo" style:--s="{size}px">
  <svg width={size} height={size} viewBox="0 0 128 128" fill="none" aria-label="PodPilot">
    <defs>
      <linearGradient id="{id}a" x1="64" y1="8" x2="64" y2="120" gradientUnits="userSpaceOnUse">
        <stop stop-color="#27c4ff" /><stop offset="1" stop-color="#7d5cff" />
      </linearGradient>
      <linearGradient id="{id}b" x1="0" y1="0" x2="1" y2="1"><stop stop-color="#4f8dff" /><stop offset="1" stop-color="#8b5cf6" /></linearGradient>
    </defs>
    <path d="M64 12 108 37v52L64 114 20 89V37Z" fill="url(#{id}a)" fill-opacity=".1" stroke="url(#{id}a)" stroke-width="7" stroke-linejoin="round" />
    <path d="M52 92h24l-4 17q-8 3-16 0Z" fill="url(#{id}b)" />
    <path d="M30 88q16-2 28 12l-3 9q-14-4-25-14Zm68 0q-16-2-28 12l3 9q14-4 25-14Z" fill="url(#{id}b)" opacity=".85" />
    <path d="M64 50V39" stroke="#27c4ff" stroke-width="4" stroke-linecap="round" />
    <circle cx="64" cy="34" r="5" fill="#27c4ff" />
    <ellipse cx="64" cy="68" rx="27" ry="19" fill="#050818" stroke="#fff" stroke-width="4.5" />
    <circle cx="54.5" cy="66" r="3.4" fill="#fff" /><circle cx="73.5" cy="66" r="3.4" fill="#fff" />
    <path d="M59 75q5 4 10 0" stroke="#fff" stroke-width="2.6" stroke-linecap="round" />
  </svg>
  {#if text}<b class="word">pod<span>pilot</span></b>{/if}
</span>

<style>
  .logo { display: inline-flex; align-items: center; gap: calc(var(--s) * .34); }
  .word { font-size: calc(var(--s) * .62); font-weight: 600; letter-spacing: -.01em; color: var(--text); }
  .word span { color: var(--accent); }
</style>
