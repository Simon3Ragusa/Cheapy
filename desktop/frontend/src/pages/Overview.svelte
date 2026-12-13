<script lang="ts">
  import type { EChartsOption } from 'echarts'
  import { ArrowDownRight, ArrowUpRight, ChartPie, ChevronRight, Ellipsis, FileSpreadsheet, FolderOpen, List, Plus, Receipt, Search, Send, X } from '@lucide/svelte'
  import { app, notify, run, theme, ui } from '../lib/state.svelte'
  import { openStatementsDir, openExcel, applyFixedCosts, sendReport } from '../lib/api'
  import { categoryColor, categoryColors } from '../lib/categories'
  import { OTHER } from '../lib/theme'
  import { OUTCOME } from '../lib/outcome'
  import { categoryAxis, euroAxis, pieOptions, row, baseTooltip } from '../lib/charts'
  import { euro, euroSplit, dayMonthShort, monthShort, percent, decimalSep } from '../lib/format'
  import { i18n, t, tn } from '../lib/i18n.svelte'
  import { EXPENSE, INCOME, SOURCE_FIXED } from '../lib/types'
  import Chart from '../lib/components/Chart.svelte'
  import CategoryIcon from '../lib/components/CategoryIcon.svelte'
  import TransactionList from '../lib/components/TransactionList.svelte'
  import MonthPicker from '../lib/components/MonthPicker.svelte'
  import { accountIcon, history } from '../lib/accounts'

  const d = $derived(app.data!)
  const m = $derived(d.months[ui.month])
  const p = $derived(d.forecast)
  const colors = $derived(categoryColors(d.categories))
  const excluded = $derived(new Set(d.categories.filter((c) => c.exclude_from_chart).map((c) => c.name)))
  const current = $derived(ui.month === d.today.slice(0, 7))

  const savings = $derived(m.income - m.expenses)
  const savingsCents = $derived(Math.round(savings * 100)) // no colour for a float rest of a zero
  const accounts = $derived(d.settings.accounts ?? [])
  const delta = $derived(m.comparison && m.comparison.expenses ? (m.expenses - m.comparison.expenses) / m.comparison.expenses : null)

  // ---- cross filters: click on a bar (day/week) or on a category
  let dayFilter = $state<{ from: number; to: number; name: string } | null>(null)
  let catFilter = $state<string | null>(null)
  $effect(() => { ui.month; dayFilter = null; catFilter = null })   // month changed: start clean
  const inPeriod = (iso: string) => !dayFilter ||
    (Number(iso.slice(8, 10)) >= dayFilter.from && Number(iso.slice(8, 10)) <= dayFilter.to)
  const pickCat = (name: string) => (catFilter = catFilter === name ? null : name)

  // ---- expenses by category (without the categories excluded from the charts)
  const byCategory = $derived.by(() => {
    const tot = new Map<string, number>()
    for (const x of m.transactions) if (x.type === EXPENSE && !excluded.has(x.category) && inPeriod(x.date))
      tot.set(x.category, (tot.get(x.category) ?? 0) + x.amount)
    const total = [...tot.values()].reduce((a, b) => a + b, 0)
    return [...tot.entries()].sort((a, b) => b[1] - a[1])
      .map(([name, v]) => ({ name, v, share: total ? v / total : 0 }))
  })
  const maxCat = $derived(Math.max(1, ...byCategory.map((c) => c.v)))
  let catShape = $state<'list' | 'pie'>('list')
  const catOptions = $derived(pieOptions(theme(), byCategory.map((c) => ({ ...c, color: categoryColor(colors, c.name) })), catFilter))

  // ---- expenses day by day / week by week, stacked by category
  let view = $state<'days' | 'weeks'>('days')
  let withFixed = $state(false)

  const bars = $derived.by(() => {
    const [year, month] = ui.month.split('-').map(Number)
    const nDays = new Date(year, month, 0).getDate()
    const days = Array.from({ length: nDays }, (_, i) => i + 1)
    // Monday-Sunday weeks inside the month
    const weeks: { from: number; to: number }[] = []
    for (const g of days) {
      const monday = new Date(year, month - 1, g).getDay() === 1
      if (g === 1 || monday) weeks.push({ from: g, to: g })
      else weeks[weeks.length - 1].to = g
    }
    const groups = view === 'days' ? days.map((g) => ({ from: g, to: g })) : weeks
    const mName = monthShort(month)
    const labels = groups.map((x) => view === 'days' ? String(x.from)
      : x.from === x.to ? `${x.from} ${mName}` : `${x.from}–${x.to} ${mName}`)
    const other = t('ov.other')
    const values = new Map<string, number[]>([...colors.keys(), other].map((c) => [c, groups.map(() => 0)]))
    for (const x of m.transactions) {
      if (x.type !== EXPENSE || excluded.has(x.category) || (!withFixed && x.source === SOURCE_FIXED)) continue
      if (catFilter && x.category !== catFilter) continue
      const g = Number(x.date.slice(8, 10))
      const i = groups.findIndex((y) => g >= y.from && g <= y.to)
      const c = values.has(x.category) ? x.category : other
      values.get(c)![i] += x.amount
    }
    return { labels, values, mName, groups, other }
  })

  const barOptions = $derived.by((): EChartsOption => {
    const th = theme()
    const series = [...bars.values.entries()].filter(([, v]) => v.some((x) => x > 0))
    return {
      animationDuration: 450,
      grid: { left: 4, right: 4, top: 12, bottom: 0, containLabel: true },
      tooltip: {
        trigger: 'axis', axisPointer: { type: 'shadow', shadowStyle: { color: th.dark ? 'rgba(255,255,255,.04)' : 'rgba(0,0,0,.035)' } },
        ...baseTooltip(th),
        formatter: (ps: any) => {
          const rows = (ps as any[]).filter((x) => x.value > 0).sort((a, b) => b.value - a.value)
          if (!rows.length) return ''
          const tot = rows.reduce((s, x) => s + x.value, 0)
          const title = view === 'days' ? `${ps[0].axisValue} ${bars.mName}` : ps[0].axisValue
          return `<div style="font-weight:600;margin-bottom:4px">${title} · ${euro(tot)}</div>` +
            rows.map((x) => row(x.color, x.seriesName, euro(x.value))).join('') +
            `<div style="color:${th.muted};margin-top:6px;font-size:11px">${t('ov.click_to_see')}</div>`
        },
      },
      xAxis: categoryAxis(th, bars.labels, { interval: view === 'days' ? (i: number) => i === 0 || (i + 1) % 5 === 0 : 0 }),
      yAxis: euroAxis(th),
      series: series.map(([name, v], k) => ({
        name, type: 'bar', stack: 'expenses',
        data: v.map((y, i) => ({ value: y, itemStyle: dayFilter && bars.groups[i].from !== dayFilter.from ? { opacity: 0.3 } : undefined })),
        barMaxWidth: view === 'days' ? 16 : 36,
        itemStyle: {
          color: name === bars.other ? OTHER : categoryColor(colors, name),
          borderColor: th.surface, borderWidth: 1,
          borderRadius: k === series.length - 1 ? [3, 3, 0, 0] : 0,
        },
        emphasis: { focus: 'series' },
      })),
    }
  })

  // ---- transactions
  let search = $state('')
  let filter = $state<'all' | typeof EXPENSE | typeof INCOME>('all')
  const transactions = $derived(m.transactions.filter((x) =>
    (filter === 'all' || x.type === filter) && inPeriod(x.date) && (!catFilter || x.category === catFilter) &&
    (!search || `${x.note} ${x.category}`.toLowerCase().includes(search.toLowerCase()))))

  const periodDay = $derived(p.period_days - p.days_left + 1)

  function barClick(e: { dataIndex: number }) {
    const g = bars.groups[e.dataIndex]
    if (!g) return
    const name = view === 'days' ? `${g.from} ${bars.mName}` : bars.labels[e.dataIndex]
    dayFilter = dayFilter?.from === g.from && dayFilter?.to === g.to ? null : { ...g, name }
  }
  const hero = $derived(euroSplit(p.per_day))

  // ---- ⋯ menu
  let menu = $state(false)
  async function item(f: () => Promise<unknown>) {
    menu = false
    try { await f() } catch (e) { notify((e as Error).message, 'error') }
  }
  const fixed = () => { menu = false; run(() => applyFixedCosts(ui.month), (n) => n ? tn('ov.fixed_recorded', n) : t('ov.fixed_all_done')) }
  const report = () => item(async () => { await sendReport(ui.month); notify(t('ov.report_sent')) })
</script>

<div class="mx-auto flex max-w-[1240px] flex-col gap-5 px-8 py-6">
  <header class="flex items-center justify-between">
    <MonthPicker />
    <div class="flex items-center gap-2">
      <button class="flex items-center gap-2 rounded-xl border border-line bg-surface px-3.5 py-2 text-sm font-medium shadow-card transition hover:bg-surface-2"
        onclick={() => (ui.dialog = { kind: 'transaction', month: ui.month })}>
        <Plus size={16} /> {t('ov.add')}
      </button>
      <div class="relative">
        <button class="rounded-xl border border-line bg-surface p-2 shadow-card transition hover:bg-surface-2" aria-label={t('ov.more')}
          onclick={() => (menu = !menu)}><Ellipsis size={18} /></button>
        {#if menu}
          <button class="fixed inset-0 z-10 cursor-default" aria-label={t('ov.close_menu')} onclick={() => (menu = false)}></button>
          <div class="absolute right-0 z-20 mt-1.5 w-64 rounded-xl border border-line bg-surface p-1 text-sm shadow-xl" style="animation: enter .12s ease-out">
            <button class="flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-left hover:bg-surface-2" onclick={fixed}><Receipt size={16} class="text-muted" /> {t('ov.menu_fixed')}</button>
            <button class="flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-left hover:bg-surface-2" onclick={report}><Send size={16} class="text-muted" /> {t('ov.menu_report')}</button>
            <div class="my-1 border-t border-line"></div>
            <button class="flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-left hover:bg-surface-2" onclick={() => item(() => openExcel(ui.month))}><FileSpreadsheet size={16} class="text-muted" /> {t('ov.menu_excel')}</button>
            <button class="flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-left hover:bg-surface-2" onclick={() => item(openStatementsDir)}><FolderOpen size={16} class="text-muted" /> {t('ov.menu_folder')}</button>
          </div>
        {/if}
      </div>
    </div>
  </header>

  <!-- row 1: forecast + numbers of the month -->
  <section class="grid grid-cols-12 gap-4">
    <button
      class="col-span-5 flex flex-col rounded-2xl border border-line bg-surface p-5 text-left shadow-card transition hover:border-line-strong"
      onclick={() => (ui.page = 'forecast')}
    >
      <div class="flex items-center justify-between">
        <span class="text-sm text-fg-2">{p.ready ? t('ov.today_spend') : t('nav.forecast')}</span>
        {#if p.ready}<span class="rounded-full px-2.5 py-0.5 text-xs font-medium {OUTCOME[p.outcome].cls}">{t(OUTCOME[p.outcome].text)}</span>{/if}
      </div>
      {#if p.ready}
        <div class="mt-2 flex items-baseline gap-1">
          <span class="num text-[44px] leading-none font-semibold tracking-tight">{i18n.lang === 'en' ? '€' : ''}{hero.whole}</span>
          <span class="num text-2xl font-semibold text-fg-2">{decimalSep()}{hero.decimals}{i18n.lang === 'it' ? ' €' : ''}</span>
          <span class="ml-1 text-sm text-muted">{t('ov.per_day')}</span>
        </div>
        <p class="mt-3 text-[13px] leading-relaxed text-fg-2">{p.outcome_text}</p>
      {:else}
        <div class="mt-2 text-lg font-semibold">{t('fc.waiting_title')}</div>
        <p class="mt-2 text-[13px] leading-relaxed text-fg-2">{t('fc.waiting', dayMonthShort(p.end))}</p>
      {/if}
      <div class="mt-auto pt-5">
        <div class="mb-1.5 flex justify-between text-xs text-muted">
          <span>{t('ov.salary', dayMonthShort(p.start))}</span>
          <span>{t('ov.day_of', periodDay, p.period_days)}</span>
          <span>{dayMonthShort(p.end)}</span>
        </div>
        <div class="h-1.5 overflow-hidden rounded-full bg-surface-2">
          <div class="h-full rounded-full bg-accent" style="width:{(periodDay / p.period_days) * 100}%"></div>
        </div>
        <div class="mt-3 flex items-center gap-1 text-xs font-medium text-accent">{t('ov.open_forecast')} <ChevronRight size={14} /></div>
      </div>
    </button>

    <div class="col-span-7 grid grid-cols-2 gap-4">
      <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
        <div class="text-sm text-fg-2">{t('ov.expenses')}</div>
        <div class="num mt-1 text-[28px] font-semibold tracking-tight text-neg">{euro(m.expenses)}</div>
        {#if m.comparison && delta !== null}
          <div class="mt-2 flex items-center gap-1 text-xs">
            <span class="flex items-center font-medium {delta > 0 ? 'text-neg' : 'text-pos'}">
              {#if delta > 0}<ArrowUpRight size={14} />{:else}<ArrowDownRight size={14} />{/if}{percent(Math.abs(delta))}
            </span>
            <span class="text-muted">{t('ov.compared_to', m.comparison.label)}</span>
          </div>
        {/if}
      </div>
      <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
        <div class="text-sm text-fg-2">{t('ov.income')}</div>
        <div class="num mt-1 text-[28px] font-semibold tracking-tight text-pos">{euro(m.income)}</div>
        {#if m.comparison}
          <div class="mt-2 text-xs text-muted">{t('ov.income_in', euro(m.comparison.income), m.comparison.label)}</div>
        {/if}
      </div>
      <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
        <div class="text-sm text-fg-2">{current ? t('ov.savings_so_far') : t('ov.savings_month')}</div>
        <div class="num mt-1 text-[28px] font-semibold tracking-tight {savingsCents < 0 ? 'text-neg' : savingsCents > 0 ? 'text-pos' : ''}">{euro(savings, true)}</div>
        <div class="mt-2 text-xs text-muted">{t('ov.savings_hint')}</div>
      </div>
      <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
        <div class="text-sm text-fg-2">{t('ov.balance')}</div>
        <div class="num mt-1 text-[28px] font-semibold tracking-tight">{euro(d.estimated_balance_today)}</div>
        <div class="mt-2 text-xs text-muted">{t('ov.balance_hint')}</div>
        {#if accounts.length}
          <div class="mt-3 flex flex-wrap gap-1.5">
            {#each accounts as a (a.id)}
              {@const Icon = accountIcon(a.kind)}
              {@const last = history(d, a.id)[0]}
              <button class="flex max-w-full min-w-0 items-center gap-2 rounded-lg border border-line px-2 py-1 text-left transition hover:border-line-strong hover:bg-surface-2"
                onclick={() => (ui.dialog = { kind: 'account', id: a.id })} title={t('ac.open', a.name)}>
                <Icon size={14} class="shrink-0 text-muted" />
                <span class="min-w-0">
                  <span class="block truncate text-xs font-medium">{a.name}</span>
                  <span class="num block truncate text-[11px] text-muted">{last ? `${euro(last.amount)} · ${dayMonthShort(last.date)}` : '—'}</span>
                </span>
              </button>
            {/each}
          </div>
        {/if}
      </div>
    </div>
  </section>

  <!-- row 2: charts -->
  <section class="grid grid-cols-12 gap-4">
    <div class="col-span-8 rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="mb-3 flex items-center justify-between">
        <div>
          <h2 class="text-[15px] font-semibold">{t('ov.month_expenses')}</h2>
          <p class="text-xs text-muted">{withFixed ? t('ov.all_expenses') : t('ov.variable_expenses')}</p>
        </div>
        <div class="flex items-center gap-3">
        <label class="flex cursor-pointer items-center gap-2 text-xs whitespace-nowrap text-fg-2">
          <input type="checkbox" bind:checked={withFixed} class="size-3.5 accent-[var(--accent)]" /> {t('ov.fixed_costs')}
        </label>
        <div class="flex rounded-lg bg-surface-2 p-0.5 text-xs font-medium">
          {#each ['days', 'weeks'] as v (v)}
            <button
              class="rounded-md px-3 py-1 transition {view === v ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
              onclick={() => (view = v as typeof view)}
            >{v === 'days' ? t('ov.days') : t('ov.weeks')}</button>
          {/each}
        </div>
        </div>
      </div>
      <Chart options={barOptions} height={250} onclick={barClick} />
    </div>

    <div class="col-span-4 rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="flex items-start justify-between">
        <div>
          <h2 class="text-[15px] font-semibold">{t('ov.where_money')}</h2>
          <p class="mb-4 text-xs text-muted">{dayFilter ? dayFilter.name : t('ov.whole_month')} · {t('ov.click_filter')}</p>
        </div>
        <div class="flex rounded-lg bg-surface-2 p-0.5">
          <button class="rounded-md p-1.5 transition {catShape === 'list' ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
            onclick={() => (catShape = 'list')} aria-label={t('ov.list')}><List size={14} /></button>
          <button class="rounded-md p-1.5 transition {catShape === 'pie' ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
            onclick={() => (catShape = 'pie')} aria-label={t('ov.pie')}><ChartPie size={14} /></button>
        </div>
      </div>
      {#if byCategory.length === 0}
        <p class="py-8 text-center text-sm text-muted">{dayFilter ? t('ov.no_expenses_period') : t('ov.no_expenses_month')}</p>
      {:else if catShape === 'pie'}
        <Chart options={catOptions} height={220} onclick={(e) => e.name && pickCat(e.name)} />
        <div class="mt-3 flex flex-wrap gap-x-3 gap-y-1.5">
          {#each byCategory as c (c.name)}
            <button class="flex items-center gap-1.5 text-xs transition {catFilter && catFilter !== c.name ? 'opacity-40' : ''}"
              onclick={() => pickCat(c.name)}>
              <span class="size-2 rounded-sm" style="background:{categoryColor(colors, c.name)}"></span>
              {c.name} <span class="num text-muted">{percent(c.share)}</span>
            </button>
          {/each}
        </div>
      {:else}
        <div class="-mx-2 flex flex-col gap-1">
          {#each byCategory as c (c.name)}
            {@const col = categoryColor(colors, c.name)}
            <button
              class="flex items-center gap-3 rounded-xl px-2 py-1.5 text-left transition hover:bg-surface-2
                {catFilter === c.name ? 'bg-surface-2' : ''} {catFilter && catFilter !== c.name ? 'opacity-45' : ''}"
              onclick={() => pickCat(c.name)}
            >
              <CategoryIcon name={c.name} color={col} size={32} />
              <div class="min-w-0 flex-1">
                <div class="flex items-baseline justify-between gap-2 text-sm">
                  <span class="truncate">{c.name}</span>
                  <span class="num font-medium">{euro(c.v)}</span>
                </div>
                <div class="mt-1.5 flex items-center gap-2">
                  <div class="h-1.5 flex-1 overflow-hidden rounded-full bg-surface-2">
                    <div class="h-full rounded-full" style="width:{(c.v / maxCat) * 100}%;background:{col}"></div>
                  </div>
                  <span class="num w-8 text-right text-[11px] text-muted">{percent(c.share)}</span>
                </div>
              </div>
            </button>
          {/each}
        </div>
      {/if}
    </div>
  </section>

  <!-- row 3: transactions -->
  <section class="rounded-2xl border border-line bg-surface p-5 shadow-card">
    <div class="flex items-center justify-between gap-4">
      <div>
        <h2 class="text-[15px] font-semibold">{t('ov.transactions')}</h2>
        <p class="text-xs text-muted">{t('ov.in_month', m.transactions.length)}</p>
      </div>
      <div class="flex items-center gap-2">
        <div class="flex rounded-lg bg-surface-2 p-0.5 text-xs font-medium">
          {#each [['all', t('ov.all')], [EXPENSE, t('ov.expenses')], [INCOME, t('ov.income')]] as [v, name] (v)}
            <button
              class="rounded-md px-3 py-1 transition {filter === v ? 'bg-surface text-fg shadow-card' : 'text-muted hover:text-fg'}"
              onclick={() => (filter = v as typeof filter)}
            >{name}</button>
          {/each}
        </div>
        <label class="flex items-center gap-2 rounded-lg border border-line px-2.5 py-1.5 text-sm focus-within:border-accent">
          <Search size={15} class="text-muted" />
          <input bind:value={search} placeholder={t('ov.search')} class="w-40 bg-transparent outline-none placeholder:text-muted" />
        </label>
      </div>
    </div>
    {#if dayFilter || catFilter}
      <div class="mt-3 flex flex-wrap items-center gap-2">
        {#if dayFilter}
          <button class="flex items-center gap-1.5 rounded-full bg-accent-soft py-1 pr-2 pl-3 text-xs font-medium text-accent" onclick={() => (dayFilter = null)}>
            {dayFilter.name} <X size={13} />
          </button>
        {/if}
        {#if catFilter}
          <button class="flex items-center gap-1.5 rounded-full bg-accent-soft py-1 pr-2 pl-3 text-xs font-medium text-accent" onclick={() => (catFilter = null)}>
            {catFilter} <X size={13} />
          </button>
        {/if}
        <span class="num text-xs text-muted">{tn('ov.n_transactions', transactions.length)} · {euro(transactions.reduce((s, x) => s + (x.type === EXPENSE ? -x.amount : x.amount), 0), true)}</span>
        <button class="text-xs text-muted underline-offset-2 hover:underline" onclick={() => { dayFilter = null; catFilter = null }}>{t('ov.clear_filters')}</button>
      </div>
    {/if}
    <div class="max-h-[560px] overflow-y-auto pr-1">
      <TransactionList {transactions} {colors} empty={search ? t('ov.none_found') : t('ov.none_month')}
        onpick={(x) => (ui.dialog = { kind: 'transaction', tx: x, month: ui.month })} />
    </div>
  </section>
</div>
