// Shape of the data the backend (Go) passes to the interface: core.Data in core/snapshot.go and
// core/api.go. The two must stay aligned (the golden test compares mock/snapshot.json with Go).

/** Stored values: they do not change with the language. */
export type TxType = 'Spesa' | 'Guadagno'
export const EXPENSE: TxType = 'Spesa'
export const INCOME: TxType = 'Guadagno'
export const SOURCE_FIXED = 'Costo fisso'

export interface Transaction {
  ref: string
  date: string // ISO "YYYY-MM-DDTHH:MM"
  type: TxType
  category: string
  amount: number // always positive
  note: string
  source: string // Telegram | Costo fisso | Manuale | Rettifica | Banca
}

export interface Category {
  name: string
  type: TxType
  aliases: string[]
  exclude_from_chart: boolean
}

export interface BudgetLine {
  name: string
  base: number
  carry_in: number
  spent: number
  budget: number
  remaining: number
  ratio: number
  over: boolean
}

export interface Month {
  year: number
  month: number
  name: string
  expenses: number
  income: number
  comparison: { expenses: number; income: number; label: string } | null
  budget: BudgetLine[]
  transactions: Transaction[]
}

export type Point = [string, number]

export type Outcome = 'ok' | 'tight' | 'red'

export interface Forecast {
  today: string
  ready: boolean // false until the first salary after the setup: the starting balance is unknown
  start: string
  end: string
  updated_to: string
  pay_day: number
  pay_day_auto: boolean
  balance_today: number
  balance_before_salary: number | null
  savings_goal: number
  target: number
  fixed_net: number
  available: number
  per_day: number
  per_day_limit: number
  variable_expenses: number
  total_expenses: number
  income: number
  daily_average: number
  period_days: number
  days_left: number
  days_with_data: number
  days_behind: number
  days_to_project: number
  expected_balance: number
  expected_savings: number | null
  margin: number
  red_day: string | null
  outcome: Outcome
  few_data: boolean
  outcome_text: string
  upcoming_fixed: Transaction[]
  extraordinary: Transaction[]
  series: Point[]
  projection: Point[]
}

export interface Checkpoint {
  id: string
  date: string
  actual_balance: number
  estimated_balance: number
  validated_balance: number
  adjustment: number
  adjustment_ref: string
  expenses: number
  income: number
  n_transactions: number
  note: string
  created_at: string
  drift: number | null
  accounts: AccountValue[] | null // what each account showed (null: a single balance)
}

export interface Account { id: string; name: string; kind: string }
export interface AccountValue extends Account { amount: number }

export interface FixedCost {
  id: string
  description: string
  category: string
  amount: number
  day: number
  from: string
  to: string
  active: boolean
}

export interface Settings {
  initial_balance: number
  initial_balance_date: string
  accounts: Account[] | null
  initial_accounts: AccountValue[] | null
  output_dir: string
  pay_day: number
  salary_category: string
  savings_goal: number
  extraordinary_threshold: number
  mark_exported: boolean
  log_in_chat: boolean
  chat_commands: boolean
  monthly_report: boolean
  review_reminder_days: number
  bot_username: string
  language: string
  [k: string]: unknown
}

export interface Budget {
  total: number
  categories: Record<string, number>
  carry_over: boolean
  alert_threshold: number
}

/** Key of the total line of the budget (a stored value). */
export const TOTAL_EXPENSES = 'Totale spese'

export interface Data {
  today: string
  estimated_balance_today: number
  settings: Settings
  categories: Category[]
  fixed_costs: FixedCost[]
  budget: Budget
  months: Record<string, Month> // key "YYYY-MM"
  forecast: Forecast
  review: { start: string; checkpoints: Checkpoint[]; pending: Transaction[] }
}
