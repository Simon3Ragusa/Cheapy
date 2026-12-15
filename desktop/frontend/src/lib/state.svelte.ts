// Shared state of the interface (Svelte 5 runes).
import type { Data, Transaction } from './types'
import { DARK, LIGHT } from './theme'
import { loadData, setLanguage, type AutomationsResult, type UpdateInfo } from './api'
import { i18n, type Lang } from './i18n.svelte'

export type Page = 'overview' | 'analysis' | 'forecast' | 'budget' | 'review' | 'settings'

export type Dialog =
  | { kind: 'transaction'; tx?: Transaction; month?: string }
  | { kind: 'export'; fromStart?: boolean }
  | { kind: 'review' }
  | { kind: 'budget' }
  | { kind: 'bank' }
  | { kind: 'update' }
  | { kind: 'tour' }
  | { kind: 'whats-new' }
  | { kind: 'account'; id: string }

export type ThemePreference = 'sistema' | 'chiaro' | 'scuro'
const systemTheme = matchMedia('(prefers-color-scheme: dark)')
const savedTheme = localStorage.getItem('tema')
const preference: ThemePreference = savedTheme === 'scuro' || savedTheme === 'chiaro' ? savedTheme : 'sistema'

export const ui = $state({
  page: 'overview' as Page,
  themePreference: preference as ThemePreference,
  dark: preference === 'sistema' ? systemTheme.matches : preference === 'scuro',
  month: '', // "YYYY-MM" selected in Overview and Budget
  dialog: null as Dialog | null,
  firstRun: false,
  settingsSection: 'general',
})

export const app = $state({
  version: '',
  data: null as Data | null,
  error: '',
  automations: null as AutomationsResult | null,
  update: null as UpdateInfo | null,
})

export function theme() {
  return ui.dark ? DARK : LIGHT
}

export function applyTheme() {
  document.documentElement.classList.toggle('dark', ui.dark)
}

export function setTheme(preference: ThemePreference) {
  ui.themePreference = preference
  localStorage.setItem('tema', preference)
  syncDeviceTheme()
}

function syncDeviceTheme() {
  ui.dark = ui.themePreference === 'sistema' ? systemTheme.matches : ui.themePreference === 'scuro'
  applyTheme()
}

export function watchDeviceTheme() {
  const listener = () => { if (ui.themePreference === 'sistema') syncDeviceTheme() }
  systemTheme.addEventListener('change', listener)
  return () => systemTheme.removeEventListener('change', listener)
}

export function monthKeys(): string[] {
  return app.data ? Object.keys(app.data.months).sort() : []
}

/** Reads all the data again from the backend; `month` (if given) becomes the selected month. */
export async function reload(month?: string) {
  try {
    app.data = await loadData()
    app.error = ''
  } catch (e) {
    app.error = (e as Error).message
    return
  }
  const keys = monthKeys()
  const chosen = month ?? ui.month
  if (chosen && keys.includes(chosen)) ui.month = chosen
  else {
    const current = app.data!.today.slice(0, 7)
    ui.month = keys.includes(current) ? current : keys[keys.length - 1] ?? current
  }
}

// ---- notifications at the bottom right
export interface Toast { id: number; text: string; kind: 'ok' | 'error' | 'info' }
export const toasts = $state<Toast[]>([])
let next = 1

export function notify(text: string, kind: Toast['kind'] = 'ok', duration = kind === 'error' ? 8000 : 4000) {
  const id = next++
  toasts.push({ id, text, kind })
  setTimeout(() => closeToast(id), duration)
}

export function closeToast(id: number) {
  const i = toasts.findIndex((n) => n.id === id)
  if (i >= 0) toasts.splice(i, 1)
}

/** Runs an action that changes the data: reloads and notifies; on error shows the message. */
export async function run<T>(action: () => Promise<T>, message?: (r: T) => string | undefined, month?: (r: T) => string | undefined) {
  try {
    const r = await action()
    await reload(month?.(r))
    const text = message?.(r)
    if (text) notify(text)
    return { ok: true as const, r }
  } catch (e) {
    notify((e as Error).message, 'error')
    return { ok: false as const }
  }
}

/** Changes the language of the whole app: interface at once, then backend texts (chat, Excel, errors). */
export async function changeLanguage(lang: Lang) {
  if (lang === i18n.lang) return
  i18n.lang = lang
  document.documentElement.lang = lang
  try {
    await setLanguage(lang)
    await reload()
  } catch (e) {
    notify((e as Error).message, 'error')
  }
}
