// Query language for the resource tables. Self-contained (no framework imports) so it can be unit-tested with node.
//
//   text            free text: matches namespace, name or any cell (all words must match)
//   status:err|oom  column contains one of the alternatives     -status:run   negation
//   status=Running  exact match            status!=Running      restarts>3  age<2h  (numbers / 3d4h durations)
//   ns:prod         namespace              name:api
//   label:app=web   label equals           label:app  label exists      app=web  (unknown field = label shorthand)
//   is:problem      pods/rows in a bad state     /regex/   regular expression on name, namespace or any cell
//   "two words"     quoted free text

export type FRow = { name: string; namespace: string; cells: string[]; labels?: Record<string, string> }

const PROBLEM = /(error|backoff|fail|oom|evict|unknown|invalid|crash|imageinspect|notready|pending|terminating)/i
const STATUS_COLS = ['status', 'phase', 'state']

export function secs(s: string) {
  if (!/^(\d+[dhms])+$/.test(s)) return NaN
  const u: Record<string, number> = { d: 86400, h: 3600, m: 60, s: 1 }
  return [...s.matchAll(/(\d+)([dhms])/g)].reduce((a, m) => a + +m[1] * u[m[2]], 0)
}
const num = (s: string) => { const d = secs(s); return isNaN(d) ? parseFloat(s) : d }

export function tokenize(q: string) {
  const out: string[] = []
  const re = /(-?[^\s"]*"[^"]*"[^\s"]*|\S+)/g
  for (const m of q.matchAll(re)) out.push(m[0].replace(/"/g, ''))
  return out
}

type Pred = (r: FRow) => boolean
const TOKEN = /^(-?)([\w./-]+?)(!=|>=|<=|=|>|<|:)(.*)$/

export function compile(q: string, cols: string[]): Pred {
  const lc = cols.map((c) => c.toLowerCase())
  const preds: Pred[] = []
  for (const tok of tokenize(q.trim())) {
    const rx = /^\/(.+)\/$/.exec(tok)
    if (rx) {
      try { const re = new RegExp(rx[1], 'i'); preds.push((r) => [r.namespace, r.name, ...r.cells].some((x) => re.test(x))) } catch { /* invalid regex: ignore token */ }
      continue
    }
    const m = TOKEN.exec(tok)
    if (!m) {
      const t = tok.toLowerCase()
      const neg = t.startsWith('-') && t.length > 1
      const w = neg ? t.slice(1) : t
      preds.push((r) => (r.namespace + ' ' + r.name + ' ' + r.cells.join(' ')).toLowerCase().includes(w) !== neg)
      continue
    }
    const [, neg, field, op, value] = m
    const f = field.toLowerCase()
    const alts = value.toLowerCase().split('|').filter(Boolean)
    const cmpStr = (cell: string): boolean => {
      const c = cell.toLowerCase()
      switch (op) {
        case ':': return alts.some((a) => c.includes(a))
        case '=': return alts.some((a) => c === a)
        case '!=': return !alts.some((a) => c === a)
        default: { const a = num(cell), b = num(value); if (isNaN(a) || isNaN(b)) return false
          return op === '>' ? a > b : op === '<' ? a < b : op === '>=' ? a >= b : a <= b }
      }
    }
    let p: Pred
    if (f === 'is' && alts[0] === 'problem') {
      p = (r) => lc.some((c, i) => (STATUS_COLS.includes(c) && PROBLEM.test(r.cells[i] ?? '')) ||
        (c === 'ready' && /^(\d+)\/(\d+)$/.test(r.cells[i] ?? '') && !/^(\d+)\/\1$/.test(r.cells[i])))
    } else if (f === 'ns' || f === 'namespace') p = (r) => cmpStr(r.namespace)
    else if (f === 'name') p = (r) => cmpStr(r.name)
    else if (f === 'label' || f === 'l') {
      p = (r) => {
        const labels = r.labels ?? {}
        const eq = value.indexOf('=')
        if (op === ':' && eq >= 0) return labels[value.slice(0, eq)]?.toLowerCase() === value.slice(eq + 1).toLowerCase()
        if (op === ':') return value in labels
        return (labels[value] ?? '') !== '' && op === '='
      }
    } else {
      let i = lc.indexOf(f)
      if (i < 0) i = lc.findIndex((c) => c.startsWith(f))
      if (i >= 0) p = (r) => cmpStr(r.cells[i] ?? '')
      else p = (r) => { // unknown field: label shorthand (app=web, tier!=db)
        const v = r.labels?.[field]
        if (op === '=') return alts.some((a) => (v ?? '').toLowerCase() === a)
        if (op === '!=') return !alts.some((a) => (v ?? '').toLowerCase() === a)
        return v !== undefined && alts.some((a) => v.toLowerCase().includes(a))
      }
    }
    preds.push(neg ? (r) => !p(r) : p)
  }
  return (r) => preds.every((p) => p(r))
}
