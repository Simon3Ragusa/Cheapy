<script lang="ts">
  import { ArrowLeft, ArrowRight, Check, LoaderCircle, Plus, Trash2, X } from '@lucide/svelte'
  import { EXPENSE, INCOME, type Category, type FixedCost, type TxType } from '../lib/types'
  import { completeSetup, inApp, type TelegramStatus } from '../lib/api'
  import { settingsIn } from '../lib/settings'
  import { app, changeLanguage, notify, reload, ui } from '../lib/state.svelte'
  import { nowISO, euro, parseAmount, decimalSep } from '../lib/format'
  import { i18n, LANGS, t, type Lang } from '../lib/i18n.svelte'
  import WizardHelp from '../lib/components/WizardHelp.svelte'
  import TelegramConnect from '../lib/components/TelegramConnect.svelte'
  import AccountsEditor from '../lib/components/AccountsEditor.svelte'
  import { summarize, type AccountRow } from '../lib/accounts'
  import Shortcut from './settings/Shortcut.svelte'
  import icon from '../assets/icon.png'

  // welcome, account, salary, categories, fixed costs, budget (saves), Telegram and iPhone (optional), done
  const STEPS = 9
  const SAVE = 5, TELEGRAM = 6, IPHONE = 7
  let step = $state(0)
  let busy = $state(false)
  let tg = $state<TelegramStatus | null>(null)
  let iphoneReady = $state(false)
  const usableChat = $derived(tg?.chat_type === 'group' || tg?.chat_type === 'channel')

  const now = nowISO()
  // account
  let balance = $state('')
  let balanceDate = $state(now.slice(0, 10))
  let rows = $state<AccountRow[]>([]) // none until the person adds one: a single balance, as always
  const sum = $derived(summarize(rows))
  const split = $derived(rows.some((r) => !r.excluded))
  // salary and goal
  let payDay = $state(27)
  let auto = $state(false)
  let goal = $state('100')
  // categories (the proposed ones follow the language)
  let categories = $state<Category[]>(structuredClone($state.snapshot(app.data?.categories ?? [])))
  let newCat = $state('')
  let newType = $state<TxType>(EXPENSE)
  // fixed costs
  let fixed = $state<{ description: string; category: string; amount: string; day: number }[]>([])
  // budget
  let budget = $state('')

  const expenses = $derived(categories.filter((c) => c.type === EXPENSE))
  const incomes = $derived(categories.filter((c) => c.type === INCOME))
  let salaryCat = $state(app.data?.settings.salary_category ?? '')

  const vBalance = $derived(split ? (sum.valid ? sum.total : NaN) : parseAmount(balance))
  const vGoal = $derived(goal.trim() ? parseAmount(goal) : 0)
  const vBudget = $derived(budget.trim() ? parseAmount(budget) : 0)
  const fixedValid = $derived(fixed.every((f) => f.description.trim() && f.category && parseAmount(f.amount) > 0 && f.day >= 1 && f.day <= 31))

  const canGoOn = $derived([
    true,
    Number.isFinite(vBalance) && /^\d{4}-\d{2}-\d{2}$/.test(balanceDate) && (!rows.length || sum.valid),
    vGoal >= 0 && (auto || (payDay >= 1 && payDay <= 31)) && incomes.length > 0,
    expenses.length > 0 && incomes.length > 0,
    fixedValid,
    vBudget >= 0,
    true, true, true,
  ][step])

  /** The language changes the texts and the proposed categories (loaded again by the backend). */
  async function chooseLang(lang: Lang) {
    await changeLanguage(lang)
    categories = structuredClone($state.snapshot(app.data?.categories ?? []))
    salaryCat = app.data?.settings.salary_category ?? ''
  }

  function addCat() {
    const n = newCat.trim()
    if (!n || categories.some((c) => c.name.toLowerCase() === n.toLowerCase())) return
    categories.push({ name: n, type: newType, aliases: [], exclude_from_chart: false })
    newCat = ''
  }

  async function complete() {
    busy = true
    if (!incomes.some((c) => c.name === salaryCat)) salaryCat = incomes[0]?.name ?? ''
    const thisMonth = now.slice(0, 7)
    const costs: FixedCost[] = fixed.map((f) => ({ id: '', description: f.description.trim(), category: f.category,
      amount: parseAmount(f.amount), day: Math.round(f.day), from: thisMonth, to: '', active: true }))
    try {
      if (inApp()) {
        await completeSetup({
          settings: settingsIn(app.data!.settings, {
            initial_balance: vBalance, initial_balance_date: balanceDate === now.slice(0, 10) ? now : `${balanceDate}T00:00`,
            pay_day: auto ? 0 : Math.round(payDay), salary_category: salaryCat, savings_goal: vGoal,
            accounts: rows.map((r) => ({ id: r.id, name: r.name.trim(), kind: r.kind })), initial_accounts: sum.values,
          }),
          categories: $state.snapshot(categories), fixed_costs: costs,
          budget: { total: vBudget, categories: {}, carry_over: false, alert_threshold: 80 },
        })
      }
      await reload()
      step = inApp() ? TELEGRAM : STEPS - 1 // Telegram only in the app
    } catch (e) {
      notify((e as Error).message, 'error')
    }
    busy = false
  }

  const setupHelp = ['welcome', 'balance', 'salary', 'categories', 'fixed', 'budget'] as const
  const finish = () => { ui.firstRun = false; ui.dialog = { kind: 'tour' } }
  const next = () => (step === SAVE ? complete() : step++)
  // optional steps: "Skip" until done; the money setup is already saved, so no way back to it
  const skipLabel = $derived((step === TELEGRAM && !tg?.has_chat) || (step === IPHONE && !iphoneReady))
  const zero = $derived(`0${decimalSep()}00`)
</script>

{#snippet group(type: TxType, title: string, list: Category[])}
  <div class="mt-5">
    <div class="label">{title}</div>
    <div class="flex flex-wrap gap-1.5">
      {#each list as c (c.name)}
        <span class="flex items-center gap-1 rounded-full py-1 pr-1.5 pl-3 text-sm {type === EXPENSE ? 'bg-surface-2' : 'bg-pos-soft'}">
          {c.name}
          <button class="rounded-full p-0.5 text-muted hover:bg-surface hover:text-neg" aria-label={t('wz.remove_cat', c.name)}
            onclick={() => (categories = categories.filter((x) => x.name !== c.name))}><X size={13} /></button>
        </span>
      {/each}
    </div>
  </div>
{/snippet}

<div class="flex h-full overflow-y-auto bg-bg p-8">
  <div class="m-auto w-full max-w-[600px]">
    {#if step > 0 && step < STEPS - 1}
      <div class="mb-5 flex items-center gap-1.5">
        {#each Array.from({ length: STEPS - 2 }, (_, i) => i) as i (i)}
          <div class="h-1 flex-1 rounded-full transition {i < step ? 'bg-accent' : 'bg-line-strong'}"></div>
        {/each}
      </div>
    {/if}

    <div class="rounded-2xl border border-line bg-surface p-8 shadow-card" style="animation: enter .2s ease-out">
      {#key step}
        <div style="animation: fade .2s ease-out">
          {#if step === 0}
            <div class="flex items-start justify-between">
              <img src={icon} alt="" class="size-14" />
              <div class="flex rounded-lg bg-surface-2 p-0.5 text-xs font-medium" role="group" aria-label={t('wz.language')}>
                {#each LANGS as l (l.id)}
                  <button class="rounded-md px-3 py-1.5 transition {i18n.lang === l.id ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
                    onclick={() => chooseLang(l.id)}>{l.name}</button>
                {/each}
              </div>
            </div>
            <h1 class="mt-5 text-[26px] font-semibold tracking-tight">{t('wz.welcome')}</h1>
            <p class="mt-3 text-[15px] leading-relaxed text-fg-2">{t('wz.intro')}</p>
            <p class="mt-3 text-[15px] leading-relaxed text-fg-2">{t('wz.intro2')}</p>
          {:else if step === 1}
            <h2 class="text-xl font-semibold tracking-tight">{t('wz.account')}</h2>
            <p class="mt-1 text-sm text-muted">{t('wz.account_hint')}</p>
            <div class="mt-6 grid grid-cols-2 gap-3">
              {#if !split}
                <label><span class="label">{t('wz.balance')}</span>
                  <div class="relative">
                    <!-- svelte-ignore a11y_autofocus -->
                    <input class="field num pr-8! text-lg font-semibold" bind:value={balance} placeholder={zero} inputmode="decimal" autofocus />
                    <span class="absolute top-1/2 right-3 -translate-y-1/2 text-muted">€</span></div></label>
              {/if}
              <label><span class="label">{t('wz.on_day')}</span><input type="date" class="field py-[9px]" bind:value={balanceDate} max={now.slice(0, 10)} /></label>
            </div>
            {#if !split && balance && !Number.isFinite(vBalance)}<p class="hint text-neg!">{t('wz.write_number')}</p>{/if}
            <div class="mt-4"><AccountsEditor bind:rows {sum} /></div>
          {:else if step === 2}
            <h2 class="text-xl font-semibold tracking-tight">{t('wz.salary')}</h2>
            <p class="mt-1 text-sm text-muted">{t('wz.salary_hint')}</p>
            <div class="mt-6 flex flex-col gap-4">
              <div>
                <span class="label">{t('wz.when_salary')}</span>
                <div class="flex items-center gap-3">
                  <select class="field w-48!" bind:value={payDay} disabled={auto}>
                    {#each Array.from({ length: 31 }, (_, i) => i + 1) as g (g)}<option value={g}>{t('wz.day_of_month', g)}</option>{/each}
                  </select>
                  <label class="flex items-center gap-2 text-sm text-fg-2"><input type="checkbox" bind:checked={auto} class="accent-[var(--accent)]" /> {t('wz.varies')}</label>
                </div>
              </div>
              <label><span class="label">{t('wz.salary_cat')}</span>
                <select class="field w-48!" bind:value={salaryCat}>
                  {#each incomes as c (c.name)}<option value={c.name}>{c.name}</option>{/each}
                </select></label>
              <label><span class="label">{t('wz.put_aside')}</span>
                <div class="relative w-48"><input class="field num pr-8" bind:value={goal} inputmode="decimal" />
                  <span class="absolute top-1/2 right-3 -translate-y-1/2 text-muted">€</span></div></label>
            </div>
          {:else if step === 3}
            <h2 class="text-xl font-semibold tracking-tight">{t('wz.categories')}</h2>
            <p class="mt-1 text-sm text-muted">{t('wz.categories_hint')}</p>
            {@render group(EXPENSE, t('ov.expenses'), expenses)}
            {@render group(INCOME, t('ov.income'), incomes)}
            <form class="mt-5 flex gap-2" onsubmit={(e) => { e.preventDefault(); addCat() }}>
              <input class="field flex-1" bind:value={newCat} placeholder={t('wz.new_category')} />
              <select class="field w-32!" bind:value={newType}><option value={EXPENSE}>{t('type.expense')}</option><option value={INCOME}>{t('type.income')}</option></select>
              <button class="btn" disabled={!newCat.trim()}><Plus size={15} /> {t('wz.add')}</button>
            </form>
            {#if !expenses.length || !incomes.length}<p class="hint text-neg!">{t('wz.need_both')}</p>{/if}
          {:else if step === 4}
            <h2 class="text-xl font-semibold tracking-tight">{t('wz.fixed')}</h2>
            <p class="mt-1 text-sm text-muted">{t('wz.fixed_hint')}</p>
            <div class="mt-5 flex flex-col gap-2">
              {#each fixed as f, i (i)}
                <div class="flex items-center gap-2">
                  <input class="field flex-1 py-1.5" bind:value={f.description} placeholder={t('wz.fixed_example')} />
                  <select class="field w-36! py-1.5 text-[13px]" bind:value={f.category}>
                    {#each expenses as c (c.name)}<option value={c.name}>{c.name}</option>{/each}
                  </select>
                  <div class="relative w-24"><input class="field num py-1.5 pr-7! text-right" bind:value={f.amount} placeholder={zero} inputmode="decimal" />
                    <span class="absolute top-1/2 right-2 -translate-y-1/2 text-sm text-muted">€</span></div>
                  <label class="flex items-center gap-1 text-xs text-muted">{t('wz.on_the')} <input type="number" min="1" max="31" class="field num w-14! py-1.5 text-right" bind:value={f.day} /></label>
                  <button class="p-1 text-muted hover:text-neg" onclick={() => fixed.splice(i, 1)} aria-label={t('wz.remove')}><Trash2 size={15} /></button>
                </div>
              {/each}
              <button class="btn self-start" onclick={() => fixed.push({ description: '', category: expenses[0]?.name ?? '', amount: '', day: 1 })}>
                <Plus size={15} /> {t('wz.add_fixed')}
              </button>
            </div>
          {:else if step === 5}
            <h2 class="text-xl font-semibold tracking-tight">{t('wz.budget')}</h2>
            <p class="mt-1 text-sm text-muted">{t('wz.budget_hint')}</p>
            <label class="mt-6 block"><span class="label">{t('wz.monthly_budget')}</span>
              <div class="relative w-48"><input class="field num pr-8! text-lg font-semibold" bind:value={budget} placeholder={t('wz.none')} inputmode="decimal" />
                <span class="absolute top-1/2 right-3 -translate-y-1/2 text-muted">€</span></div></label>
            {#if fixed.length && fixedValid}
              <p class="hint">{t('wz.fixed_already', euro(fixed.reduce((s, f) => s + parseAmount(f.amount), 0)))}</p>
            {/if}
          {:else if step === TELEGRAM}
            <h2 class="text-xl font-semibold tracking-tight">{t('wz.tg_title')}</h2>
            <p class="mt-1 text-sm text-muted">{t('wz.tg_hint')}</p>
            <p class="mt-2 text-xs text-muted">{t('wz.resume')}</p>
            <TelegramConnect bind:status={tg} />
          {:else if step === IPHONE}
            <h2 class="text-xl font-semibold tracking-tight">{t('wz.ip_title')}</h2>
            <p class="mt-1 text-sm text-muted">{t('wz.ip_hint')}</p>
            <p class="mt-2 text-xs text-muted">{t('wz.resume')}</p>
            {#if tg?.connected}
              <Shortcut chat={tg.chat} {usableChat} bind:ready={iphoneReady} />
            {:else}
              <p class="mt-5 rounded-xl bg-surface-2 px-3.5 py-2.5 text-[13px] text-fg-2">{t('wz.ip_need_tg')}</p>
            {/if}
          {:else}
            <div class="flex size-12 items-center justify-center rounded-full bg-pos-soft text-pos"><Check size={26} /></div>
            <h2 class="mt-5 text-xl font-semibold tracking-tight">{t('wz.ready')}</h2>
            <p class="mt-2 text-[15px] leading-relaxed text-fg-2">{t('wz.ready_hint')}</p>
          {/if}
        </div>
      {/key}

      {#if setupHelp[step]}<WizardHelp topic={setupHelp[step]} />{/if}
      {#if step === IPHONE && !tg?.connected}<WizardHelp topic="chat" />{/if}
      <div class="mt-8 flex items-center justify-between">
        {#if step === STEPS - 1}
          <span></span>
          <button class="btn btn-primary" onclick={finish}>{t('wz.open_app')} <ArrowRight size={15} /></button>
        {:else}
          {#if step > 0 && step !== TELEGRAM}
            <button class="btn btn-text -ml-2" onclick={() => step--}><ArrowLeft size={15} /> {t('wz.back')}</button>
          {:else}<span></span>{/if}
          <button class="btn {skipLabel ? '' : 'btn-primary'}" disabled={!canGoOn || busy} onclick={next}>
            {#if busy}<LoaderCircle size={15} class="spin" />{/if}
            {step === 0 ? t('wz.start') : (step === 4 && !fixed.length) || skipLabel ? t('wz.skip') : t('wz.next')}
            <ArrowRight size={15} />
          </button>
        {/if}
      </div>
    </div>
    {#if step === 1 && (balance || split) && Number.isFinite(vBalance)}
      <p class="mt-3 text-center text-xs text-muted">{t('wz.starting_balance', euro(vBalance))}</p>
    {/if}
  </div>
</div>
