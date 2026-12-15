<script lang="ts">
  import { Plus, Trash2 } from '@lucide/svelte'
  import { KINDS, accountIcon, groupOf, newRow, suggestKind, type AccountRow, type Observation, type Summary } from '../accounts'
  import { euro, decimalSep, parseAmount, shortDate } from '../format'
  import { t, type Key } from '../i18n.svelte'

  // `manage`: existing accounts can be renamed, retyped and removed (settings); otherwise only the new ones.
  let { rows = $bindable(), sum, last, manage = false }: {
    rows: AccountRow[]; sum: Summary; last?: (id: string) => Observation | undefined; manage?: boolean
  } = $props()

  const zero = $derived(`0${decimalSep()}00`)
  const others = $derived(rows.some((r) => !r.excluded && groupOf(r.kind) !== 'spendable'))
  const owed = $derived(rows.some((r) => !r.excluded && (r.kind === 'receivable' || parseAmount(r.amount) < 0)))
</script>

<div class="flex flex-col gap-2">
  {#each rows as r, i (r.id)}
    {@const Icon = accountIcon(r.kind)}
    {@const editable = r.isNew || manage}
    {@const prev = last?.(r.id)}
    {@const v = parseAmount(r.amount)}
    <div class="rounded-xl border border-line px-2.5 py-2 transition {r.excluded ? 'bg-surface-2/50' : ''}">
      <div class="flex flex-wrap items-center gap-2">
        <span class="inline-flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-fg-2 {r.excluded ? 'opacity-50' : ''}"><Icon size={16} /></span>
        <input class="field min-w-32 flex-1 py-1.5" bind:value={r.name} readonly={!editable} placeholder={t('ac.name_hint')}
          aria-label={t('ac.name')} oninput={() => { if (r.auto) r.kind = suggestKind(r.name) }} />
        {#if editable}
          <select class="field w-40! py-1.5 text-[13px]" bind:value={r.kind} onchange={() => (r.auto = false)} aria-label={t('ac.kind')}>
            <option value="">{t('ac.kind.other')}</option>
            {#each KINDS as k (k)}<option value={k}>{t(`ac.kind.${k}` as Key)}</option>{/each}
          </select>
        {/if}
        <div class="relative w-32">
          <input class="field num py-1.5 pr-7! text-right" bind:value={r.amount} disabled={r.excluded} placeholder={r.excluded ? '—' : zero}
            inputmode="decimal" aria-label={t('ac.amount', r.name)} />
          <span class="absolute top-1/2 right-2 -translate-y-1/2 text-sm text-muted">€</span>
        </div>
        {#if !r.isNew}
          <button type="button" class="btn btn-text px-2! py-1! text-xs" onclick={() => (r.excluded = !r.excluded)}>{r.excluded ? t('ac.include') : t('ac.exclude')}</button>
        {/if}
        {#if editable}
          <button type="button" class="p-1 text-muted hover:text-neg" onclick={() => rows.splice(i, 1)} aria-label={t('ac.remove', r.name)}><Trash2 size={15} /></button>
        {/if}
      </div>
      {#if r.excluded}
        <p class="mt-1 pl-10 text-xs text-muted">{t('ac.excluded')}</p>
      {:else if r.amount.trim() && !Number.isFinite(v)}
        <p class="mt-1 pl-10 text-xs text-neg">{t('ac.bad')}</p>
      {:else if !r.amount.trim()}
        <p class="mt-1 pl-10 text-xs text-muted">{t('ac.blank')}</p>
      {/if}
      {#if prev}<p class="mt-0.5 pl-10 text-xs text-muted">{t('ac.last', euro(prev.amount), shortDate(prev.date))}</p>{/if}
    </div>
  {/each}
  <button type="button" class="btn self-start" onclick={() => rows.push(newRow())}><Plus size={15} /> {rows.length ? t('ac.add') : t('ac.split')}</button>

  {#if sum.values.length}
    <div class="mt-1 rounded-xl bg-surface-2 p-4" aria-live="polite">
      <div class="flex items-baseline justify-between gap-3">
        <span class="text-xs text-muted">{t('ac.total')}</span>
        <span class="num text-lg font-semibold">{euro(sum.total)}</span>
      </div>
      {#if others}
        <div class="num mt-1.5 flex flex-wrap justify-end gap-x-3 text-xs text-fg-2">
          <span>{t('ac.spendable')} {euro(sum.sub.spendable)}</span>
          {#if sum.sub.restricted}<span>{t('ac.restricted')} {euro(sum.sub.restricted)}</span>{/if}
          {#if sum.sub.receivable}<span>{t('ac.receivable')} {euro(sum.sub.receivable)}</span>{/if}
        </div>
      {/if}
    </div>
    {#if owed}<p class="hint">{t('ac.semantics')}</p>{/if}
  {/if}
</div>
