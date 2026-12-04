<script lang="ts">
  type Pt = { t: number; v: number }
  let { series, fmt = (v: number) => String(Math.round(v)), limit = 0, limitLabel = '', height = 130, compact = false }: {
    series: { label: string; color: string; pts: Pt[] }[]; fmt?: (v: number) => string
    limit?: number; limitLabel?: string; height?: number; compact?: boolean
  } = $props()

  const W = 600
  const L = $derived(compact ? 2 : 52), R = 8, T = 8, B = $derived(compact ? 2 : 20)
  const all = $derived(series.flatMap((s) => s.pts))
  const t0 = $derived(all.length ? Math.min(...all.map((p) => p.t)) : 0)
  const t1 = $derived(all.length ? Math.max(...all.map((p) => p.t)) : 1)
  const max = $derived(Math.max(limit, ...all.map((p) => p.v), 1) * 1.08)
  const x = (t: number) => L + (t1 === t0 ? 0.5 : (t - t0) / (t1 - t0)) * (W - L - R)
  const y = (v: number) => T + (1 - v / max) * (height - T - B)
  const path = (pts: Pt[]) => pts.map((p, i) => `${i ? 'L' : 'M'}${x(p.t).toFixed(1)} ${y(p.v).toFixed(1)}`).join('')
  const clock = (t: number) => new Date(t * 1000).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  let hover = $state<number | null>(null) // timestamp under the cursor

  function move(e: MouseEvent) {
    const r = (e.currentTarget as SVGElement).getBoundingClientRect()
    const px = ((e.clientX - r.left) / r.width) * W
    const t = t0 + ((px - L) / (W - L - R)) * (t1 - t0)
    hover = all.length ? all.reduce((a, p) => (Math.abs(p.t - t) < Math.abs(a - t) ? p.t : a), all[0].t) : null
  }
</script>

{#if all.length}
  <div class="ch">
    <svg viewBox="0 0 {W} {height}" preserveAspectRatio="none" style:height="{height}px" role="img"
      onmousemove={compact ? undefined : move} onmouseleave={() => (hover = null)}>
      {#if !compact}
        {#each [0, 0.5, 1] as f}
          <line x1={L} x2={W - R} y1={y(max / 1.08 * f)} y2={y(max / 1.08 * f)} class="grid" />
          <text x={L - 6} y={y(max / 1.08 * f) + 3} class="ax" text-anchor="end">{fmt(max / 1.08 * f)}</text>
        {/each}
        <text x={L} y={height - 4} class="ax">{clock(t0)}</text>
        <text x={W - R} y={height - 4} class="ax" text-anchor="end">{clock(t1)}</text>
      {/if}
      {#if limit > 0}
        <line x1={L} x2={W - R} y1={y(limit)} y2={y(limit)} class="lim" />
        {#if !compact}<text x={W - R} y={y(limit) - 4} class="ax" text-anchor="end">{limitLabel}</text>{/if}
      {/if}
      {#each series as s}
        {#if s.pts.length > 1}<path d="{path(s.pts)}L{x(s.pts[s.pts.length - 1].t)} {y(0)}L{x(s.pts[0].t)} {y(0)}Z" fill={s.color} opacity=".1" />{/if}
        <path d={path(s.pts)} fill="none" stroke={s.color} stroke-width="1.6" vector-effect="non-scaling-stroke" />
      {/each}
      {#if hover !== null && !compact}<line x1={x(hover)} x2={x(hover)} y1={T} y2={height - B} class="cur" />{/if}
    </svg>
    {#if hover !== null && !compact}
      <div class="tip mono">{clock(hover)}{#each series as s}{@const p = s.pts.find((q) => q.t === hover)}{#if p} · <span style:color={s.color}>{s.label} {fmt(p.v)}</span>{/if}{/each}</div>
    {/if}
  </div>
{/if}

<style>
  .ch { position: relative; }
  svg { width: 100%; display: block; overflow: visible; }
  .grid { stroke: var(--line); stroke-width: 1; vector-effect: non-scaling-stroke; }
  .lim { stroke: var(--warn); stroke-width: 1; stroke-dasharray: 4 3; vector-effect: non-scaling-stroke; opacity: .8; }
  .cur { stroke: var(--faint); stroke-width: 1; vector-effect: non-scaling-stroke; }
  .ax { fill: var(--faint); font-size: 10px; font-family: var(--mono); }
  .tip { position: absolute; top: -2px; right: 0; background: var(--s2); border: 1px solid var(--line2); padding: 1px 8px; border-radius: 3px; font-size: 11px; }
</style>
