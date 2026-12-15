<script lang="ts">
  import { onMount } from 'svelte'
  import { categoryColor, categoryColors } from '../lib/categories'
  import { budgetAverages, saveBudget } from '../lib/api'
  import { app, run, ui } from '../lib/state.svelte'
  import { euro, amountField, parseAmount } from '../lib/format'
  import { t, tn } from '../lib/i18n.svelte'
  import { EXPENSE, TOTAL_EXPENSES } from '../lib/types'
  import Modal from '../lib/components/Modal.svelte'
  import Toggle from '../lib/components/Toggle.svelte'
  import CategoryIcon from '../lib/components/CategoryIcon.svelte'

  const close = () => (ui.dialog = null)
  const d = app.data!
  const b = d.budget
  const colors = categoryColors(d.categories)
  const expenses = d.categories.filter((c) => c.type === EXPENSE)

  let total = $state(amountField(b.total, true))
  let lines = $state<Record<string, string>>(Object.fromEntries(expenses.map((c) => [c.name, amountField(b.categories[c.name], true)])))
  let carry = $state(b.carry_over)
  let threshold = $state(b.alert_threshold || 80)
  let averages = $state<Record<string, number>>({})
  let nMonths = $state(0)
  let busy = $state(false)

  onMount(async () => {
    try { const r = await budgetAverages(); averages = r.averages; nMonths = r.months } catch { /* only a suggestion */ }
  })

  const num = (s: string) => (s.trim() ? parseAmount(s) : 0)
  const wrong = $derived([total, ...Object.values(lines)].some((s) => s.trim() && !(parseAmount(s) >= 0)))
  const linesSum = $derived(Object.values(lines).reduce((s, v) => s + (num(v) || 0), 0))

  async function save() {
    if (wrong || busy) return
    busy = true
    const categories: Record<string, number> = {}
    for (const c of expenses) if (num(lines[c.name]) > 0) categories[c.name] = num(lines[c.name])
    const r = await run(() => saveBudget({ total: num(total), categories, carry_over: carry, alert_threshold: Math.min(100, Math.max(1, Math.round(threshold))) }),
      () => t('bd.saved'))
    busy = false
    if (r.ok) close()
  }

  const useAverages = () => {
    for (const c of expenses) if (averages[c.name]) lines[c.name] = amountField(Math.ceil(averages[c.name] / 5) * 5)
    if (averages[TOTAL_EXPENSES]) total = amountField(Math.ceil(averages[TOTAL_EXPENSES] / 10) * 10)
  }
</script>

<Modal title={t('bd.title')} subtitle={t('bd.subtitle')} width={580} onclose={close}>
  <div class="flex flex-col gap-5">
    <label>
      <span class="label">{t('bd.total')}</span>
      <div class="relative w-56">
        <input class="field num pr-8! text-lg font-semibold" bind:value={total} placeholder={t('wz.none')} inputmode="decimal" />
        <span class="absolute top-1/2 right-3 -translate-y-1/2 text-muted">€</span>
      </div>
      {#if averages[TOTAL_EXPENSES]}<p class="hint">{tn('bd.average_total', nMonths, euro(averages[TOTAL_EXPENSES]))}</p>{/if}
    </label>

    <div>
      <div class="mb-2 flex items-baseline justify-between">
        <span class="label mb-0">{t('bd.per_category')}</span>
        {#if nMonths}<button class="text-xs font-medium text-accent hover:underline" onclick={useAverages}>{tn('bd.use_averages', nMonths)}</button>{/if}
      </div>
      <div class="flex flex-col divide-y divide-line rounded-xl border border-line">
        {#each expenses as c (c.name)}
          <div class="flex items-center gap-3 px-3 py-2">
            <CategoryIcon name={c.name} color={categoryColor(colors, c.name)} size={28} />
            <div class="min-w-0 flex-1">
              <div class="truncate text-sm">{c.name}</div>
              {#if averages[c.name]}<div class="num text-[11px] text-muted">{t('an.average_of', euro(averages[c.name]))}</div>{/if}
            </div>
            <div class="relative w-32">
              <input class="field num py-1.5 pr-7! text-right" bind:value={lines[c.name]} placeholder="—" inputmode="decimal" />
              <span class="absolute top-1/2 right-2.5 -translate-y-1/2 text-sm text-muted">€</span>
            </div>
          </div>
        {/each}
      </div>
      {#if num(total) > 0 && linesSum > num(total)}
        <p class="hint text-warn!">{t('bd.over_total', euro(linesSum))}</p>
      {/if}
      {#if wrong}<p class="hint text-neg!">{t('bd.invalid')}</p>{/if}
    </div>

    <div class="border-t border-line pt-3">
      <Toggle bind:on={carry} label={t('bd.carry')} description={t('bd.carry_hint')} />
      <label class="flex items-center justify-between gap-4 py-2">
        <span>
          <span class="block text-sm">{t('bd.alert')}</span>
          <span class="hint block">{t('bd.alert_hint')}</span>
        </span>
        <div class="relative w-24">
          <input type="number" min="1" max="100" class="field num pr-7 text-right" bind:value={threshold} />
          <span class="absolute top-1/2 right-2.5 -translate-y-1/2 text-sm text-muted">%</span>
        </div>
      </label>
    </div>
  </div>

  {#snippet footer()}
    <button class="btn btn-text" onclick={close}>{t('common.cancel')}</button>
    <button class="btn btn-primary" disabled={wrong || busy} onclick={save}>{t('bd.save')}</button>
  {/snippet}
</Modal>
