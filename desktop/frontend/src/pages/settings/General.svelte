<script lang="ts">
  import { saveSettings } from '../../lib/api'
  import { settingsIn } from '../../lib/settings'
  import { app, changeLanguage, run, setTheme, ui } from '../../lib/state.svelte'
  import { amountField, parseAmount } from '../../lib/format'
  import { i18n, LANGS, t } from '../../lib/i18n.svelte'
  import { INCOME } from '../../lib/types'
  import AccountsEditor from '../../lib/components/AccountsEditor.svelte'
  import { rowOf, summarize } from '../../lib/accounts'
  import { highlightsFor } from '../../lib/guide'
  import Version from './Version.svelte'
  import Report from './Report.svelte'
  import Safety from './Safety.svelte'

  const d = $derived(app.data!)
  const s = app.data!.settings
  const themes = [['sistema', 'gen.theme_system'], ['chiaro', 'nav.light'], ['scuro', 'nav.dark']] as const

  let balance = $state(amountField(s.initial_balance))
  // an account missing from the initial values was added later: excluded from the starting balance
  let rows = $state((s.accounts ?? []).map((a) => {
    const v = s.initial_accounts?.find((x) => x.id === a.id)
    return rowOf(a, v ? amountField(v.amount) : '', !v)
  }))
  const sum = $derived(summarize(rows))
  const split = $derived(rows.some((r) => !r.excluded))
  let balanceDate = $state(s.initial_balance_date.slice(0, 10))
  let balanceTime = $state(s.initial_balance_date.slice(11, 16) || '00:00')
  let payDay = $state(s.pay_day)
  let salaryCat = $state(s.salary_category)
  let goal = $state(amountField(s.savings_goal))
  let threshold = $state(amountField(s.extraordinary_threshold, true))
  let reminder = $state(s.review_reminder_days)
  let busy = $state(false)

  const incomes = $derived(d.categories.filter((c) => c.type === INCOME))
  const vBalance = $derived(split ? (sum.valid ? sum.total : NaN) : parseAmount(balance))
  const vGoal = $derived(goal.trim() ? parseAmount(goal) : 0)
  const vThreshold = $derived(threshold.trim() ? parseAmount(threshold) : 0)
  const valid = $derived(Number.isFinite(vBalance) && vGoal >= 0 && vThreshold >= 0 && payDay >= 0 && payDay <= 31 && /^\d{4}-\d{2}-\d{2}$/.test(balanceDate) && (!rows.length || sum.valid))

  async function save() {
    busy = true
    const res = await run(() => saveSettings(settingsIn(app.data!.settings, {
      initial_balance: vBalance, initial_balance_date: `${balanceDate}T${balanceTime || '00:00'}`, pay_day: Math.round(payDay),
      salary_category: salaryCat, savings_goal: vGoal, extraordinary_threshold: vThreshold,
      review_reminder_days: Math.max(0, Math.round(reminder)),
      accounts: rows.map((r) => ({ id: r.id, name: r.name.trim(), kind: r.kind })), initial_accounts: sum.values,
    })), () => t('gen.saved'))
    // saved: the new lines are accounts now
    if (res.ok) rows.forEach((r) => { r.isNew = false; r.auto = false })
    busy = false
  }
</script>

<h2 class="text-[15px] font-semibold">{t('st.general')}</h2>
<p class="mt-0.5 text-[13px] text-muted">{t('gen.subtitle')}</p>

<div class="mt-5 flex flex-col gap-6">
  <fieldset>
    <legend class="mb-2 text-sm font-medium">{t('gen.language')}</legend>
    <div class="flex w-fit rounded-lg bg-surface-2 p-0.5 text-sm font-medium">
      {#each LANGS as l (l.id)}
        <button class="rounded-md px-4 py-1.5 transition {i18n.lang === l.id ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
          onclick={() => changeLanguage(l.id)}>{l.name}</button>
      {/each}
    </div>
    <p class="hint">{t('gen.language_hint')}</p>
  </fieldset>

  <fieldset>
    <legend class="mb-2 text-sm font-medium">{t('gen.theme')}</legend>
    <div class="flex w-fit flex-wrap rounded-lg bg-surface-2 p-0.5 text-sm font-medium">
      {#each themes as [value, label] (value)}
        <button type="button" aria-pressed={ui.themePreference === value}
          class="rounded-md px-4 py-1.5 transition {ui.themePreference === value ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
          onclick={() => setTheme(value)}>{t(label)}</button>
      {/each}
    </div>
  </fieldset>

  <fieldset>
    <legend class="mb-2 text-sm font-medium">{t('gen.starting_balance')}</legend>
    <div class="grid grid-cols-3 gap-3">
      {#if !split}
        <label><span class="label">{t('gen.account_balance')}</span>
          <div class="relative"><input class="field num pr-7" bind:value={balance} inputmode="decimal" />
            <span class="absolute top-1/2 right-3 -translate-y-1/2 text-sm text-muted">€</span></div></label>
      {/if}
      <label><span class="label">{t('gen.on_day')}</span><input type="date" class="field" bind:value={balanceDate} /></label>
      <label><span class="label">{t('gen.at_time')}</span><input type="time" class="field" bind:value={balanceTime} /></label>
    </div>
    <p class="hint">{t('gen.balance_hint')}</p>
    <div class="mt-3"><AccountsEditor bind:rows {sum} manage /></div>
  </fieldset>

  <fieldset>
    <legend class="mb-2 text-sm font-medium">{t('fc.salary_goal')}</legend>
    <div class="grid grid-cols-2 gap-3">
      <label><span class="label">{t('gen.pay_day')}</span>
        <select class="field" bind:value={payDay}>
          <option value={0}>{t('gen.pay_day_auto')}</option>
          {#each Array.from({ length: 31 }, (_, i) => i + 1) as g (g)}<option value={g}>{t('wz.day_of_month', g)}</option>{/each}
        </select></label>
      <label><span class="label">{t('gen.salary_cat')}</span>
        <select class="field" bind:value={salaryCat}>
          {#each incomes as c (c.name)}<option value={c.name}>{c.name}</option>{/each}
          {#if !incomes.some((c) => c.name === salaryCat)}<option value={salaryCat}>{salaryCat}</option>{/if}
        </select></label>
      <label><span class="label">{t('gen.goal')}</span>
        <div class="relative"><input class="field num pr-7" bind:value={goal} inputmode="decimal" />
          <span class="absolute top-1/2 right-3 -translate-y-1/2 text-sm text-muted">€</span></div></label>
      <label><span class="label">{t('gen.extraordinary')}</span>
        <div class="relative"><input class="field num pr-7" bind:value={threshold} placeholder={t('gen.none')} inputmode="decimal" />
          <span class="absolute top-1/2 right-3 -translate-y-1/2 text-sm text-muted">€</span></div></label>
    </div>
    <p class="hint">{t('gen.extraordinary_hint')}</p>
  </fieldset>

  <fieldset>
    <legend class="mb-2 text-sm font-medium">{t('gen.reminder')}</legend>
    <label class="flex items-center gap-3 text-sm">{t('gen.remind_every')}
      <input type="number" min="0" max="365" class="field num w-20! text-right" bind:value={reminder} /> {t('gen.days')}
    </label>
    <p class="hint">{t('gen.reminder_hint')}</p>
  </fieldset>

  <div class="flex justify-end border-t border-line pt-4">
    <button class="btn btn-primary" disabled={!valid || busy} onclick={save}>{t('common.save')}</button>
  </div>
  <div class="flex flex-wrap gap-2">
    <button class="btn btn-small" onclick={() => (ui.dialog = { kind: 'tour' })}>{t('guide.tour')}</button>
    {#if highlightsFor(app.version)}
      <button class="btn btn-small" onclick={() => (ui.dialog = { kind: 'whats-new' })}>{t('guide.news')}</button>
    {/if}
  </div>
  <Version />
  <Safety />
  <Report />
</div>
