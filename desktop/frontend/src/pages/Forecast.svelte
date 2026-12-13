<script lang="ts">
  import type { EChartsOption } from 'echarts'
  import { Info, SlidersHorizontal } from '@lucide/svelte'
  import { app, theme, ui } from '../lib/state.svelte'
  import { categoryColor, categoryColors } from '../lib/categories'
  import { OUTCOME } from '../lib/outcome'
  import { euro, euro0, euroSplit, dayMonth, dayMonthShort, date, decimalSep } from '../lib/format'
  import { i18n, t } from '../lib/i18n.svelte'
  import Chart from '../lib/components/Chart.svelte'
  import CategoryIcon from '../lib/components/CategoryIcon.svelte'

  const d = $derived(app.data!)
  const p = $derived(d.forecast)
  const colors = $derived(categoryColors(d.categories))
  const hero = $derived(euroSplit(p.per_day))
  const outcomeColor = $derived(theme()[OUTCOME[p.outcome].color])

  // path "if you spend as advised": the projection with per_day instead of the current pace
  // (per_day is never below 0: when nothing is left it simulates no discretionary spending, fixed flows unchanged)
  const ideal = $derived(p.projection.map(([g, v], i) => [g, +(v + (p.daily_average - p.per_day) * i).toFixed(2)]))

  const options = $derived.by((): EChartsOption => {
    const th = theme()
    const all = [...p.series, ...p.projection, ...ideal].map((x) => x[1] as number)
    const min = Math.min(0, p.target, ...all)
    const visibleEnd = new Date(date(p.end).getTime() - 864e5).toISOString().slice(0, 10)
    const tooltipRow = (col: string, name: string, v: number) =>
      `<div style="display:flex;justify-content:space-between;gap:16px"><span><span style="display:inline-block;width:8px;height:8px;border-radius:4px;background:${col};margin-right:6px"></span>${name}</span><span style="font-variant-numeric:tabular-nums">${euro(v)}</span></div>`
    return {
      animationDuration: 500,
      grid: { left: 4, right: 112, top: 20, bottom: 0, containLabel: true },
      tooltip: {
        trigger: 'axis', backgroundColor: th.surface, borderColor: th.line, padding: [8, 12],
        textStyle: { color: th.fg, fontSize: 12, fontFamily: 'Inter Variable' },
        extraCssText: 'box-shadow:0 6px 24px rgba(0,0,0,.12);border-radius:10px;',
        axisPointer: { type: 'line', lineStyle: { color: th.lineStrong } },
        formatter: (ps: any) => {
          const g = (ps as any[])[0]?.value?.[0]
          if (!g) return ''
          const rows = (ps as any[]).map((x) => tooltipRow(x.color, x.seriesName, x.value[1]))
          return `<div style="font-weight:600;margin-bottom:4px">${dayMonth(g)}</div>${rows.join('')}`
        },
      },
      xAxis: {
        type: 'time', min: p.start, max: visibleEnd,
        axisLine: { lineStyle: { color: th.lineStrong } }, axisTick: { show: false }, splitLine: { show: false },
        axisLabel: { color: th.muted, fontSize: 11, formatter: (v: number) => dayMonthShort(new Date(v).toISOString()), hideOverlap: true },
      },
      yAxis: {
        type: 'value', min: Math.floor(min / 100) * 100, splitNumber: 4,
        splitLine: { lineStyle: { color: th.line } },
        axisLabel: { color: th.muted, fontSize: 11, formatter: (v: number) => euro0(v) },
      },
      series: [
        {
          name: t('fc.recorded_balance'), type: 'line', data: p.series, showSymbol: false, smooth: 0.25,
          lineStyle: { width: 2.5, color: th.accent }, itemStyle: { color: th.accent },
          areaStyle: {
            color: { type: 'linear', x: 0, y: 0, x2: 0, y2: 1, colorStops: [
              { offset: 0, color: th.accent + '33' }, { offset: 1, color: th.accent + '00' }] },
          },
          markLine: {
            symbol: 'none', silent: true,
            label: { color: th.muted, fontSize: 11 },
            data: [
              { xAxis: p.updated_to, lineStyle: { color: th.lineStrong, type: 'solid' }, label: { formatter: t('fc.today'), position: 'end' } },
              { yAxis: p.target, lineStyle: { color: th.fg2, type: [4, 4], width: 1 },
                label: { formatter: t('fc.goal_line', euro0(p.target)), position: 'end', color: th.fg2, fontWeight: 500 } },
              ...(min < 0 ? [{ yAxis: 0, lineStyle: { color: th.neg, type: 'solid' as const, width: 1 }, label: { formatter: euro0(0), position: 'end' as const, color: th.neg } }] : []),
            ],
          },
        },
        {
          name: t('fc.at_this_pace'), type: 'line', data: p.projection, showSymbol: false,
          lineStyle: { width: 2.5, type: [6, 5], color: outcomeColor }, itemStyle: { color: outcomeColor },
          endLabel: { show: true, formatter: (x: any) => euro0(x.value[1]), color: outcomeColor, fontWeight: 600, fontSize: 12 },
        },
        {
          name: t('fc.spending', euro(p.per_day)), type: 'line', data: ideal, showSymbol: false,
          lineStyle: { width: 1.5, type: [2, 4], color: th.pos }, itemStyle: { color: th.pos },
        },
      ],
    }
  })

  const steps = $derived([
    { name: t('fc.balance_today'), v: p.balance_today, sign: '' },
    { name: t('fc.upcoming_fixed'), v: p.fixed_net, sign: '−' },
    { name: t('fc.goal_at_salary'), v: p.target, sign: '−' },
    { name: t('fc.can_still_spend'), v: p.available, sign: '=' },
  ])
</script>

<div class="mx-auto flex max-w-[1240px] flex-col gap-5 px-8 py-6">
  <header class="flex items-end justify-between">
    <div>
      <h1 class="text-[22px] font-semibold tracking-tight">{t('nav.forecast')}</h1>
      <p class="text-sm text-muted">
        {t('fc.subtitle', dayMonth(p.start), dayMonth(p.end), p.pay_day)}{p.pay_day_auto ? ` ${t('fc.from_last')}` : ''}
      </p>
    </div>
    <button class="flex items-center gap-2 rounded-xl border border-line bg-surface px-3.5 py-2 text-sm font-medium shadow-card transition hover:bg-surface-2"
      onclick={() => { ui.settingsSection = 'general'; ui.page = 'settings' }}>
      <SlidersHorizontal size={16} /> {t('fc.salary_goal')}
    </button>
  </header>

  {#if !p.ready}
    <section class="rounded-2xl border border-line bg-surface p-6 shadow-card">
      <div class="flex items-center gap-2 text-[15px] font-semibold"><Info size={18} class="text-accent" /> {t('fc.waiting_title')}</div>
      <p class="mt-2 max-w-2xl text-sm leading-relaxed text-fg-2">{t('fc.waiting', dayMonth(p.end))}</p>
    </section>
  {:else}
  {#if p.days_behind > 0}
    <div class="flex items-center gap-2 rounded-xl border border-warn/30 bg-warn-soft px-4 py-2.5 text-sm text-warn">
      <Info size={16} /> {t('fc.behind', dayMonth(p.updated_to))}
    </div>
  {/if}

  <section class="grid grid-cols-12 gap-4">
    <div class="col-span-7 flex flex-col rounded-2xl border border-line bg-surface p-6 shadow-card">
      <div class="flex items-center justify-between">
        <span class="text-sm text-fg-2">{t('ov.today_spend')}</span>
        <span class="rounded-full px-2.5 py-0.5 text-xs font-medium {OUTCOME[p.outcome].cls}">{t(OUTCOME[p.outcome].text)}</span>
      </div>
      <div class="mt-2 flex items-baseline gap-1">
        <span class="num text-[64px] leading-none font-semibold tracking-tighter">{i18n.lang === 'en' ? '€' : ''}{hero.whole}</span>
        <span class="num text-3xl font-semibold text-fg-2">{decimalSep()}{hero.decimals}{i18n.lang === 'it' ? ' €' : ''}</span>
        <span class="ml-2 text-base text-muted">{t('ov.per_day')}</span>
      </div>
      <p class="mt-4 max-w-xl text-sm leading-relaxed text-fg-2">{p.outcome_text}</p>
      <p class="mt-auto pt-5 text-xs text-muted">
        {t('fc.to_save', euro(p.savings_goal), dayMonth(p.end))}
        {t('fc.only_not_red', euro(p.per_day_limit))}
      </p>
    </div>

    <div class="col-span-5 flex flex-col divide-y divide-line rounded-2xl border border-line bg-surface shadow-card">
      <div class="p-5">
        <div class="text-sm text-fg-2">{t('fc.current_pace')}</div>
        <div class="mt-1 flex items-baseline gap-2">
          <span class="num text-2xl font-semibold">{euro(p.daily_average)}</span><span class="text-sm text-muted">{t('ov.per_day')}</span>
        </div>
        <div class="mt-3 h-1.5 overflow-hidden rounded-full bg-surface-2">
          <div class="h-full rounded-full {p.daily_average > p.per_day ? 'bg-neg' : 'bg-pos'}"
            style="width:{Math.min(100, (p.daily_average / (Math.max(p.per_day, p.daily_average) || 1)) * 100)}%"></div>
        </div>
        <div class="mt-1.5 text-xs text-muted">
          {t('fc.pace_hint', p.days_with_data)} · {p.daily_average <= p.per_day ? t('fc.below_advised') : t('fc.above_advised')}
        </div>
      </div>
      <div class="p-5">
        <div class="text-sm text-fg-2">{t('fc.at_salary')}</div>
        <div class="num mt-1 text-2xl font-semibold" style="color:{outcomeColor}">{euro(p.expected_balance)}</div>
        <div class="mt-1 text-xs text-muted">
          {#if p.expected_savings !== null}{t(p.expected_savings >= 0 ? 'fc.grows' : 'fc.shrinks', euro(Math.abs(p.expected_savings)))}{/if}
        </div>
      </div>
      <div class="p-5">
        <div class="text-sm text-fg-2">{t('fc.goal_at_salary')}</div>
        <div class="num mt-1 text-2xl font-semibold">{euro(p.target)}</div>
        <div class="mt-1 text-xs text-muted">
          {#if p.balance_before_salary !== null}{t('fc.goal_hint', euro(p.balance_before_salary), euro(p.savings_goal))}{/if}
        </div>
      </div>
    </div>
  </section>

  <section class="rounded-2xl border border-line bg-surface p-5 shadow-card">
    <div class="mb-2 flex items-start justify-between">
      <div>
        <h2 class="text-[15px] font-semibold">{t('fc.chart_title')}</h2>
        <p class="text-xs text-muted">{t('fc.chart_hint')}</p>
      </div>
      <div class="flex gap-4 text-xs text-fg-2">
        <span class="flex items-center gap-1.5"><span class="h-0.5 w-4 rounded bg-accent"></span>{t('fc.recorded')}</span>
        <span class="flex items-center gap-1.5"><span class="h-0 w-4 border-t-2 border-dashed" style="border-color:{outcomeColor}"></span>{t('fc.at_this_pace')}</span>
        <span class="flex items-center gap-1.5"><span class="h-0 w-4 border-t-2 border-dotted border-pos"></span>{t('fc.spending', euro(p.per_day))}</span>
      </div>
    </div>
    <Chart {options} height={300} />
  </section>

  <section class="rounded-2xl border border-line bg-surface p-5 shadow-card">
    <h2 class="text-[15px] font-semibold">{t('fc.how')}</h2>
    <div class="mt-4 flex items-stretch gap-2">
      {#each steps as x, i (x.name)}
        {#if i > 0}<div class="grid w-6 place-items-center text-lg text-muted">{x.sign}</div>{/if}
        <div class="flex-1 rounded-xl px-4 py-3 {i === steps.length - 1 ? 'bg-accent-soft' : 'bg-surface-2'}">
          <div class="text-xs text-muted">{x.name}</div>
          <div class="num mt-0.5 text-lg font-semibold {i === steps.length - 1 ? 'text-accent' : ''}">{euro(x.v)}</div>
        </div>
      {/each}
      <div class="grid w-6 place-items-center text-lg text-muted">÷</div>
      <div class="flex-1 rounded-xl bg-surface-2 px-4 py-3">
        <div class="text-xs text-muted">{t('fc.days_to_salary')}</div>
        <div class="num mt-0.5 text-lg font-semibold">{p.days_left}</div>
      </div>
    </div>
    <p class="mt-3 text-xs text-muted">{t('fc.how_hint', euro(d.settings.extraordinary_threshold))}</p>
  </section>

  <section class="grid grid-cols-2 gap-4">
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="text-[15px] font-semibold">{t('fc.upcoming_fixed')}</h2>
      <p class="mb-3 text-xs text-muted">{t('fc.upcoming_hint', euro(p.fixed_net))}</p>
      {#each p.upcoming_fixed as m (m.ref)}
        <div class="flex items-center gap-3 py-2">
          <CategoryIcon name={m.category} color={categoryColor(colors, m.category)} size={32} />
          <div class="flex-1"><div class="text-sm">{m.note || m.category}</div><div class="text-xs text-muted">{dayMonth(m.date)}</div></div>
          <span class="num text-sm font-medium">{euro(-m.amount)}</span>
        </div>
      {:else}
        <p class="py-6 text-center text-sm text-muted">{t('fc.no_fixed')}</p>
      {/each}
    </div>
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="text-[15px] font-semibold">{t('fc.extraordinary')}</h2>
      <p class="mb-3 text-xs text-muted">{t('fc.extraordinary_hint')}</p>
      {#each p.extraordinary as m (m.ref)}
        <div class="flex items-center gap-3 py-2">
          <CategoryIcon name={m.category} color={categoryColor(colors, m.category)} size={32} />
          <div class="flex-1"><div class="text-sm">{m.note || m.category}</div><div class="text-xs text-muted">{dayMonth(m.date)}</div></div>
          <span class="num text-sm font-medium">{euro(-m.amount)}</span>
        </div>
      {:else}
        <p class="py-6 text-center text-sm text-muted">{t('fc.no_extraordinary')}</p>
      {/each}
    </div>
  </section>
  {/if}
</div>
