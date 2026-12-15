// Access to the data and the actions. Three modes:
// - "window": Wails app, calls the Go backend with window.go.main.App.*
// - "web": server version (web.go), opened in the browser; same functions via POST /api/<Method>
// - "preview": `npm run dev`, only for the design, with the snapshot of the FAKE data; no actions.
import type { Account, AccountValue, Budget, Category, Data, FixedCost, Transaction } from './types'
import { t } from './i18n.svelte'

type Backend = Record<string, (...a: unknown[]) => Promise<any>>
export type Mode = 'window' | 'web' | 'preview'
let activeMode: Mode = (window as any).go?.main?.App ? 'window' : 'preview'

const web: Backend = new Proxy({}, {
  get: (_, name: string) => async (...args: unknown[]) => {
    let r: Response
    try {
      r = await fetch(`/api/${name}`, {
        method: 'POST', headers: { 'Content-Type': 'application/json', 'X-Cheapy': '1' }, body: JSON.stringify(args),
      })
    } catch {
      throw new Error(t('api.not_responding'))
    }
    const j = await r.json().catch(() => ({ error: `error ${r.status}` }))
    if (j.error) throw new Error(j.error)
    return j.result
  },
})

/** Finds out how the interface runs: call it at start, before anything else. */
export async function prepare(): Promise<Mode> {
  if (activeMode === 'window') return activeMode
  try {
    const r = await fetch('/api/Info', { method: 'POST', headers: { 'X-Cheapy': '1' }, body: '[]' })
    if (r.ok && (await r.json()).result) activeMode = 'web'
  } catch { /* preview */ }
  return activeMode
}

export const mode = () => activeMode

function backend(): Backend | null {
  if (activeMode === 'window') return (window as any).go.main.App
  return activeMode === 'web' ? web : null
}

export const inApp = () => backend() !== null

async function call<T>(name: string, ...args: unknown[]): Promise<T> {
  const b = backend()
  if (!b) throw new Error(t('api.preview_only'))
  try {
    return await b[name](...args)
  } catch (e) {
    const msg = typeof e === 'string' ? e : e instanceof Error ? e.message : String(e)
    throw new Error(msg.charAt(0).toUpperCase() + msg.slice(1))
  }
}

export async function loadData(): Promise<Data> {
  if (inApp()) return call('Data')
  const { default: snapshot } = await import('./mock/snapshot.json')
  return structuredClone(snapshot) as unknown as Data
}

export interface Info { data_dir: string; statements_dir: string; first_run: boolean; version: string; language: string; reports: boolean; safety: string; beta_updates: boolean; bank: boolean }
export const info = (): Promise<Info> => inApp() ? call('Info')
  : Promise.resolve({ data_dir: '(preview)', statements_dir: '(preview)', first_run: new URLSearchParams(location.search).has('wizard'),
    version: 'preview', language: new URLSearchParams(location.search).get('lang') ?? '', reports: true,
    safety: 'https://github.com/Simon3Ragusa/Cheapy/blob/main/docs/sicurezza.md', beta_updates: false, bank: false })
export const setLanguage = (lang: string) => inApp() ? call<void>('SetLanguage', lang) : Promise.resolve()

// ---- transactions
export interface TransactionIn { date: string; category: string; amount: number; note: string }
export const addTransaction = (m: TransactionIn) => call<string>('AddTransaction', m)
export const editTransaction = (month: string, ref: string, m: TransactionIn) => call<string>('EditTransaction', month, ref, m)
export const deleteTransaction = (month: string, ref: string) => call<void>('DeleteTransaction', month, ref)
export const applyFixedCosts = (month: string) => call<number>('ApplyFixedCosts', month)

// ---- review
export const balanceAt = (when: string) => inApp() ? call<number | null>('BalanceAt', when) : Promise.resolve(null)
export const createCheckpoint = (when: string, balance: number, book: boolean, note: string, accounts: AccountValue[]) =>
  call<void>('CreateCheckpoint', when, balance, book, note, accounts)
export const deleteCheckpoint = (id: string, deleteAdjustment: boolean) => call<void>('DeleteCheckpoint', id, deleteAdjustment)

// ---- configuration
export const saveBudget = (b: Budget) => call<void>('SaveBudget', b)
export const budgetAverages = () => inApp() ? call<{ averages: Record<string, number>; months: number }>('BudgetAverages')
  : Promise.resolve({ averages: {}, months: 0 })
export const saveCategories = (c: Category[], rename: Record<string, string>) => call<void>('SaveCategories', c, rename)
export const saveFixedCosts = (c: FixedCost[]) => call<void>('SaveFixedCosts', c)
export interface SettingsIn {
  initial_balance: number; initial_balance_date: string; output_dir: string
  mark_exported: boolean; log_in_chat: boolean; chat_commands: boolean; monthly_report: boolean
  review_reminder_days: number; pay_day: number; salary_category: string
  savings_goal: number; extraordinary_threshold: number
  accounts: Account[]; initial_accounts: AccountValue[]
}
export const saveSettings = (s: SettingsIn) => call<void>('SaveSettings', s)
export const chooseStatementsDir = () => call<string>('ChooseStatementsDir')
export const completeSetup = (c: { settings: SettingsIn; categories: Category[]; fixed_costs: FixedCost[]; budget: Budget }) =>
  call<void>('CompleteSetup', c)

// ---- Telegram
export interface TelegramStatus { configured: boolean; connected: boolean; user: string; chat: string; chat_type?: TelegramChat['type']; error: string; has_chat?: boolean; channel_pending?: boolean }
export interface TelegramChat { id: number; name: string; type: 'user' | 'saved' | 'group' | 'channel' }
export const telegramSaveCredentials = (apiID: string, apiHash: string) => call<void>('TelegramSaveCredentials', apiID, apiHash)
export const telegramStatus = () => inApp() ? call<TelegramStatus>('TelegramStatus')
  : Promise.resolve({ configured: false, connected: false, user: '', chat: '', error: '' })
/** QR login: the codes arrive with the event 'telegram-qr'; true if the account then needs its password. */
export const telegramQR = () => call<boolean>('TelegramQR')
export const telegramQRCancel = () => call<void>('TelegramQRCancel')
export const telegramSendCode = (phone: string) => call<void>('TelegramSendCode', phone)
export const telegramSignIn = (code: string) => call<boolean>('TelegramSignIn', code)
export const telegramPassword = (pw: string) => call<void>('TelegramPassword', pw)
export const telegramChats = () => call<TelegramChat[]>('TelegramChats')
export const telegramChooseChat = (id: number) => call<void>('TelegramChooseChat', id)
/** Creates and chooses the private expenses channel (only with no chat chosen); returns its name. */
export const telegramCreateChannel = () => call<string>('TelegramCreateChannel')
export const telegramLogOut = () => call<void>('TelegramLogOut')

// ---- export
export interface TelegramMessage {
  id: number; date: string; text: string; written_category: string; amount: number; note: string; category: string; error: string
  suggestion: string; warning: string
  deferred: boolean; linked: boolean; matches: Transaction[]
}
export interface ExportPreview {
  from_start: boolean; valid: TelegramMessage[]; to_map: TelegramMessage[]; invalid: TelegramMessage[]
  ambiguous: TelegramMessage[]; present: TelegramMessage[]
  already_present: number; fixed_costs: Transaction[]; anomalies: number; linked_refs: string[] | null
}
export type ExportAction = 'import' | 'link' | 'later' | 'discard'
export interface ExportChoice { action: ExportAction; ref: string }
export interface ExportResult { months: string[]; added: number; marked: number; warning: string }
export const prepareExport = (fromStart: boolean) => call<ExportPreview>('PrepareExport', fromStart)
export const confirmExport = (mapping: Record<string, string>, choices: Record<string, ExportChoice>) =>
  call<ExportResult>('ConfirmExport', mapping, choices)

// ---- bank
export interface Mapping { date: number | null; amount: number | null; credits: number | null; debits: number | null; description: number[] }
export interface BankFile { name: string; header: string[]; preview: string[][]; rows: number; mapping: Mapping }
export interface BankTx { ref: string; date: string; amount: number; description: string; category: string }
export interface BankComparison {
  start: string; end: string; skipped: number; tolerance: number
  matched: { bank: BankTx; recorded: Transaction }[]; only_bank: BankTx[]; only_recorded: Transaction[]; ignored: BankTx[]
}
/** Sends the file chosen by the user (input type=file) to the backend. */
export async function loadBankFile(file: File): Promise<BankFile> {
  const bytes = new Uint8Array(await file.arrayBuffer())
  let bin = ''
  for (let i = 0; i < bytes.length; i += 0x8000) bin += String.fromCharCode(...bytes.subarray(i, i + 0x8000))
  return call<BankFile>('LoadBankFile', file.name, btoa(bin))
}
export const compareBank = (m: Mapping) => call<BankComparison>('CompareBank', m)
export const addFromBank = (chosen: { ref: string; category: string; note: string }[]) => call<number>('AddFromBank', chosen)

/** Opens an internet address in the browser (in the Wails window normal links do not leave the app). */
export function openLink(url: string) {
  const rt = (window as any).runtime
  if (activeMode === 'window' && rt?.BrowserOpenURL) rt.BrowserOpenURL(url)
  else window.open(url, '_blank', 'noopener')
}

// ---- updates
export interface UpdateInfo { current: string; latest: string; available: boolean; notes: string; page: string; supported: boolean }
export const checkUpdate = () => call<UpdateInfo>('CheckUpdate')
export const setBetaUpdates = (on: boolean) => inApp() ? call<void>('SetBetaUpdates', on) : Promise.resolve()
export const update = () => call<string>('Update')
export const restart = () => call<void>('Restart')
/** Browser version: waits for the server to start again with the new version, then reloads the page. */
export async function waitForRestart(version: string) {
  for (let i = 0; i < 120; i++) {
    await new Promise((ok) => setTimeout(ok, 500))
    try {
      const r = await fetch('/api/Info', { method: 'POST', headers: { 'X-Cheapy': '1' }, body: '[]' })
      if (r.ok && (await r.json()).result?.version === version) { location.reload(); return }
    } catch { /* still off */ }
  }
  location.reload()
}

// ---- iPhone shortcut
export interface Shortcut { configured: boolean; bot: string; sent: boolean; stale: boolean; outdated: boolean; legacy: boolean; guide: string; download: string }
export const shortcut = () => call<Shortcut>('Shortcut')
/** Adds the bot by its public @username (never its token) to the expenses chat. */
export const configureShortcut = (username: string) => call<Shortcut>('ConfigureShortcut', username)
/** Sends the setup code (no secret) to the user's own Saved Messages. */
export const sendShortcutCode = () => call<IPhoneProfile>('SendShortcutCode')
export const disconnectShortcut = () => call<void>('DisconnectShortcut')
export interface IPhoneProfile { code: string; warnings: string[] | null }
export const iPhoneProfile = () => call<IPhoneProfile>('IPhoneProfile')

// ---- misc
export interface AutomationsResult { when: string; sent: string[]; error: string }
export const runAutomations = () => call<AutomationsResult | null>('RunAutomations')
export const sendReport = (month: string) => call<void>('SendReport', month)

// ---- problem reports (to the developer, through Telegram)
export interface ReportIn { description: string; technical: boolean }
export const reportPreview = (r: ReportIn) => inApp() ? call<string>('ReportPreview', r)
  : Promise.resolve(`#Cheapy-report\n${r.description.trim()}${r.technical ? '\n---\nVersione preview · web · lingua it' : ''}`)
export const reportProblem = (r: ReportIn) => call<void>('ReportProblem', r)
export const openExcel = (month: string) => call<void>('OpenExcel', month)
export const openStatementsDir = () => call<void>('OpenStatementsDir')
export const openDataDir = () => call<void>('OpenDataDir')

/** Events from the backend (e.g. the result of the chat automations). Returns the function that stops listening. */
let source: EventSource | null = null
export function listen(event: string, f: (data: any) => void): () => void {
  if (activeMode === 'web') {
    source ??= new EventSource('/api/events')
    const h = (e: Event) => f(JSON.parse((e as MessageEvent).data))
    source.addEventListener(event, h)
    return () => source?.removeEventListener(event, h)
  }
  const rt = (window as any).runtime
  return rt?.EventsOn ? rt.EventsOn(event, f) : () => {}
}
