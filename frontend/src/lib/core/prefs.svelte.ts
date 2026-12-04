import { EN } from './i18n'

export type Lang = 'it' | 'en'
export type Theme = 'dark' | 'light' | 'system'
export type Density = 'compact' | 'normal' | 'comfortable'
export type Saved = { name: string; q: string }

// accent: [dark theme, light theme] (the light variants keep enough contrast on white)
export const ACCENTS: Record<string, [string, string]> = {
  cyan: ['#35d0e8', '#0a7f95'], blue: ['#5b8def', '#2f6fe0'], teal: ['#2fb5a6', '#13877b'], violet: ['#9686f5', '#6d5bd9'],
  amber: ['#d9a441', '#a96f0b'], green: ['#4fb286', '#1f8f5f'],
}
const ROW_H: Record<Density, number> = { compact: 30, normal: 36, comfortable: 44 }
const KEY = 'pp.prefs'

type Data = { lang: Lang; theme: Theme; accent: string; density: Density; fontSize: number; startView: 'cluster' | 'fleet'; notify: boolean; updateCheck: boolean; saved: Saved[] }
const DEFAULTS: Data = { lang: 'it', theme: 'dark', accent: 'cyan', density: 'normal', fontSize: 13, startView: 'cluster', notify: true, updateCheck: false, saved: [] }

class Prefs {
  lang = $state<Lang>(DEFAULTS.lang)
  theme = $state<Theme>(DEFAULTS.theme)
  accent = $state(DEFAULTS.accent)
  density = $state<Density>(DEFAULTS.density)
  fontSize = $state(DEFAULTS.fontSize)
  startView = $state<'cluster' | 'fleet'>(DEFAULTS.startView)
  notify = $state(DEFAULTS.notify)
  updateCheck = $state(DEFAULTS.updateCheck)
  saved = $state<Saved[]>([])
  private sys = $state(true) // OS prefers dark

  constructor() {
    try { Object.assign(this, { ...DEFAULTS, ...JSON.parse(localStorage.getItem(KEY) ?? '{}') }) } catch { /* corrupt value: use defaults */ }
    const mq = matchMedia('(prefers-color-scheme: dark)')
    this.sys = mq.matches
    mq.addEventListener('change', (e) => { this.sys = e.matches; this.apply() })
    this.apply()
  }

  get resolved(): 'dark' | 'light' { return this.theme === 'system' ? (this.sys ? 'dark' : 'light') : this.theme }
  get rowH() { return ROW_H[this.density] }

  apply() {
    const r = document.documentElement
    r.dataset.theme = this.resolved
    r.style.setProperty('--accent', (ACCENTS[this.accent] ?? ACCENTS.cyan)[this.resolved === 'dark' ? 0 : 1])
    r.style.fontSize = this.fontSize + 'px'
    r.lang = this.lang
  }

  set(p: Partial<Data>) {
    Object.assign(this, p)
    localStorage.setItem(KEY, JSON.stringify({ lang: this.lang, theme: this.theme, accent: this.accent, density: this.density, fontSize: this.fontSize, startView: this.startView, notify: this.notify, updateCheck: this.updateCheck, saved: this.saved }))
    this.apply()
  }
  reset() { this.set({ ...DEFAULTS, saved: this.saved }) }
}

export const P = new Prefs()

// Italian text is the key; English comes from the dictionary. {name} placeholders are replaced.
export function t(key: string, params?: Record<string, string | number>): string {
  let s = P.lang === 'en' ? (EN[key] ?? key) : key
  if (params) for (const k in params) s = s.replaceAll('{' + k + '}', String(params[k]))
  return s
}
