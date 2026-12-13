import type { SettingsIn } from './api'
import type { Settings } from './types'

/** The current settings in the shape the backend accepts for saving, with optional changes. */
export function settingsIn(s: Settings, changes: Partial<SettingsIn> = {}): SettingsIn {
  return {
    initial_balance: s.initial_balance, initial_balance_date: s.initial_balance_date, output_dir: String(s.output_dir ?? ''),
    mark_exported: s.mark_exported, log_in_chat: s.log_in_chat, chat_commands: s.chat_commands, monthly_report: s.monthly_report,
    review_reminder_days: s.review_reminder_days, pay_day: s.pay_day,
    salary_category: s.salary_category, savings_goal: s.savings_goal, extraordinary_threshold: s.extraordinary_threshold,
    accounts: s.accounts ?? [], initial_accounts: s.initial_accounts ?? [],
    ...changes,
  }
}
