// Accounts: the places where money is held or owed, each written by hand at the initial setup and at each
// review. Their values are snapshots with a date, never live balances, and no transaction belongs to one.
import { Banknote, CreditCard, HandCoins, Landmark, PiggyBank, Ticket, Wallet } from '@lucide/svelte'
import type { AccountValue, Data } from './types'
import { parseAmount } from './format'

export const KINDS = ['bank', 'card', 'cash', 'wallet', 'restricted', 'receivable'] as const

const ICONS: Record<string, typeof PiggyBank> = {
  bank: Landmark, card: CreditCard, cash: Banknote, wallet: Wallet, restricted: Ticket, receivable: HandCoins,
}
export const accountIcon = (kind: string) => ICONS[kind] ?? PiggyBank

// A guess of the kind from generic words of the name (never brands), only to propose an icon: the person
// can always choose another kind. Everything stays local.
const HINTS: [RegExp, string][] = [
  [/mi dev|prestat|da ricever|owed|owes me|lent|receivable/i, 'receivable'],
  [/carta|card|prepagat|prepaid/i, 'card'],
  [/buon[oi]|credito|voucher|coupon|punti|points|gift/i, 'restricted'],
  [/contant|cash|spicci|monete|coins/i, 'cash'],
  [/portafogl|wallet/i, 'wallet'],
  [/banca|bank|conto|iban|risparm|saving|deposit/i, 'bank'],
]
export const suggestKind = (name: string) => HINTS.find(([re]) => re.test(name))?.[1] ?? ''

/** Not cash at hand: credit usable only somewhere, and money owed to the person. */
export type Group = 'spendable' | 'restricted' | 'receivable'
export const groupOf = (kind: string): Group => kind === 'restricted' || kind === 'receivable' ? kind : 'spendable'

export const newId = () => Array.from(crypto.getRandomValues(new Uint8Array(4)), (b) => b.toString(16).padStart(2, '0')).join('')

/** A line of the form: `amount` as typed ("" = not written yet, which is not zero). */
export interface AccountRow { id: string; name: string; kind: string; amount: string; excluded: boolean; isNew: boolean; auto: boolean }

export const rowOf = (a: { id: string; name: string; kind: string }, amount = '', excluded = false): AccountRow =>
  ({ id: a.id, name: a.name, kind: a.kind, amount, excluded, isNew: false, auto: false })
export const newRow = (): AccountRow => ({ id: newId(), name: '', kind: '', amount: '', excluded: false, isNew: true, auto: true })

/**
 * What the form adds up: only the lines included now, in cents. A blank amount is an error (write it,
 * even 0, or exclude the line): an older value is never added for it.
 */
export function summarize(rows: AccountRow[]) {
  const sub: Record<Group, number> = { spendable: 0, restricted: 0, receivable: 0 }
  const values: AccountValue[] = []
  const names = new Set<string>()
  let valid = true
  for (const r of rows) {
    const name = r.name.trim()
    if (!name || names.has(name.toLowerCase())) valid = false
    names.add(name.toLowerCase())
    if (r.excluded) continue
    const v = parseAmount(r.amount)
    if (!Number.isFinite(v)) { valid = false; continue }
    const c = Math.round(v * 100)
    sub[groupOf(r.kind)] += c
    values.push({ id: r.id, name, kind: r.kind, amount: c / 100 })
  }
  return {
    values, valid,
    total: (sub.spendable + sub.restricted + sub.receivable) / 100,
    sub: { spendable: sub.spendable / 100, restricted: sub.restricted / 100, receivable: sub.receivable / 100 },
  }
}

export type Summary = ReturnType<typeof summarize>

export interface Observation { date: string; name: string; amount: number; review: boolean }

/** What account `id` showed at the initial setup and at each review, the most recent first. */
export function history(d: Data, id: string): Observation[] {
  const out: Observation[] = []
  const first = d.settings.initial_accounts?.find((v) => v.id === id)
  if (first) out.push({ date: d.settings.initial_balance_date, name: first.name, amount: first.amount, review: false })
  for (const c of d.review.checkpoints) {
    const v = c.accounts?.find((x) => x.id === id)
    if (v) out.push({ date: c.date, name: v.name, amount: v.amount, review: true })
  }
  return out.sort((a, b) => b.date.localeCompare(a.date))
}
