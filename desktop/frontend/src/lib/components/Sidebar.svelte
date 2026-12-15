<script lang="ts">
  import { ArrowDownToLine, ChartNoAxesColumn, ChartSpline, Landmark, ListChecks, Moon, PiggyBank, Send, Settings, Sun, TrendingUp } from '@lucide/svelte'
  import { app, setTheme, ui, type Page } from '../state.svelte'
  import { euro, dayMonth } from '../format'
  import { t, type Key } from '../i18n.svelte'
  import icon from '../../assets/icon.png'

  const items: { id: Page; name: Key; icon: typeof Send }[] = [
    { id: 'overview', name: 'nav.overview', icon: ChartNoAxesColumn },
    { id: 'analysis', name: 'nav.analysis', icon: ChartSpline },
    { id: 'forecast', name: 'nav.forecast', icon: TrendingUp },
    { id: 'budget', name: 'nav.budget', icon: PiggyBank },
    { id: 'review', name: 'nav.review', icon: ListChecks },
  ]

  const d = $derived(app.data)
  const toReview = $derived(d?.review.pending.length ?? 0)
  const auto = $derived(app.automations)
  let { bank }: { bank: boolean } = $props()
</script>

<aside class="flex w-60 shrink-0 flex-col border-r border-line bg-surface px-3 py-4">
  <div class="flex items-center gap-2.5 px-2 pb-6">
    <img src={icon} alt="" class="size-8" />
    <div>
      <div class="text-[15px] font-semibold tracking-tight">FinanceTracker</div>
      {#if d}<div class="text-xs text-muted">{t('nav.updated_to', dayMonth(d.forecast.updated_to))}</div>{/if}
    </div>
  </div>

  <button class="mb-5 flex items-center justify-center gap-2 rounded-xl bg-fg px-3 py-2.5 text-sm font-medium text-bg shadow-card transition hover:opacity-90"
    onclick={() => (ui.dialog = { kind: 'export' })}>
    <Send size={16} /> {t('nav.export')}
  </button>

  <nav class="flex flex-col gap-0.5">
    {#each items as v (v.id)}
      {@const Icon = v.icon}
      <button
        class="flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition
          {ui.page === v.id ? 'bg-surface-2 font-medium text-fg' : 'text-fg-2 hover:bg-surface-2/60 hover:text-fg'}"
        onclick={() => (ui.page = v.id)}
      >
        <Icon size={18} strokeWidth={ui.page === v.id ? 2.2 : 1.8} />
        <span class="flex-1 text-left">{t(v.name)}</span>
        {#if v.id === 'review' && toReview}
          <span class="num rounded-full bg-warn-soft px-2 py-px text-[11px] font-medium text-warn">{toReview}</span>
        {/if}
      </button>
    {/each}
  </nav>

  {#if bank}
    <button class="mt-0.5 flex items-center gap-3 rounded-lg px-3 py-2 text-sm text-fg-2 transition hover:bg-surface-2/60 hover:text-fg"
      onclick={() => (ui.dialog = { kind: 'bank' })}>
      <Landmark size={18} strokeWidth={1.8} /> {t('nav.bank')}
    </button>
  {/if}

  <div class="mt-auto flex flex-col gap-0.5">
    {#if app.update?.available}
      <button class="mb-2 flex items-center gap-2.5 rounded-xl bg-accent-soft px-3 py-2.5 text-left text-xs text-accent transition hover:opacity-85"
        onclick={() => (ui.dialog = { kind: 'update' })}>
        <ArrowDownToLine size={16} class="shrink-0" />
        <span><span class="block font-medium">{t('nav.update_available', app.update.latest)}</span>{t('nav.update_click')}</span>
      </button>
    {/if}
    {#if auto?.error}
      <div class="mb-2 rounded-xl bg-neg-soft px-3 py-2 text-xs text-neg" title={auto.error}>
        {t('nav.chat_failed', auto.error.length > 70 ? auto.error.slice(0, 70) + '…' : auto.error)}
      </div>
    {/if}
    {#if d}
      <div class="mb-3 rounded-xl border border-line px-3 py-2.5">
        <div class="text-xs text-muted">{t('nav.estimated_balance')}</div>
        <div class="num text-base font-semibold">{euro(d.estimated_balance_today)}</div>
      </div>
    {/if}
    <button
      class="flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition
        {ui.page === 'settings' ? 'bg-surface-2 font-medium' : 'text-fg-2 hover:bg-surface-2/60 hover:text-fg'}"
      onclick={() => (ui.page = 'settings')}
    ><Settings size={18} strokeWidth={1.8} /> {t('nav.settings')}</button>
    <button
      class="flex items-center gap-3 rounded-lg px-3 py-2 text-sm text-fg-2 transition hover:bg-surface-2/60 hover:text-fg"
      onclick={() => setTheme(ui.dark ? 'chiaro' : 'scuro')}
    >
      {#if ui.dark}<Sun size={18} strokeWidth={1.8} /> {t('nav.light')}{:else}<Moon size={18} strokeWidth={1.8} /> {t('nav.dark')}{/if}
    </button>
  </div>
</aside>
