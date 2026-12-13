<script lang="ts">
  import { CircleCheck, TriangleAlert } from '@lucide/svelte'
  import { createCheckpoint, balanceAt } from '../lib/api'
  import { app, run, ui } from '../lib/state.svelte'
  import { nowISO, shortDate, euro, parseAmount } from '../lib/format'
  import { t } from '../lib/i18n.svelte'
  import Modal from '../lib/components/Modal.svelte'
  import Toggle from '../lib/components/Toggle.svelte'
  import AccountsEditor from '../lib/components/AccountsEditor.svelte'
  import { history, rowOf, summarize } from '../lib/accounts'

  const close = () => (ui.dialog = null)
  const d = app.data!
  // every account starts blank: a value written now, or excluded by hand (never an older one added)
  let rows = $state((d.settings.accounts ?? []).map((a) => rowOf(a)))
  const sum = $derived(summarize(rows))
  const split = $derived(rows.some((r) => !r.excluded))
  const now = nowISO()
  const start = d.review.start

  let day = $state(now.slice(0, 10))
  let hour = $state(now.slice(11, 16))
  let actual = $state('')
  let note = $state('')
  let book = $state(true)
  let estimated = $state<number | null>(d.estimated_balance_today)
  let busy = $state(false)

  const when = $derived(`${day}T${hour || '00:00'}`)
  const inFuture = $derived(when > nowISO())
  const tooEarly = $derived(when <= start)

  // the estimated balance depends on the chosen instant: asked to the backend at every change (after a short pause)
  $effect(() => {
    const q = when
    const timer = setTimeout(async () => {
      try { estimated = await balanceAt(q) ?? (q.startsWith(now.slice(0, 10)) ? d.estimated_balance_today : null) } catch { estimated = null }
    }, 200)
    return () => clearTimeout(timer)
  })

  const value = $derived(split ? (sum.valid ? sum.total : NaN) : parseAmount(actual))
  const diff = $derived(Number.isFinite(value) && estimated !== null ? Math.round((value - estimated) * 100) / 100 : null)
  const valid = $derived(Number.isFinite(value) && !inFuture && !tooEarly && /^\d{4}-\d{2}-\d{2}$/.test(day) && (!rows.length || sum.valid))

  async function save() {
    if (!valid || busy) return
    busy = true
    const r = await run(() => createCheckpoint(when, value, book && !!diff, note, split ? sum.values : []),
      () => diff ? (book ? t('rd.saved_adjusted', euro(diff, true)) : t('rd.saved')) : t('rd.saved_ok'))
    busy = false
    if (r.ok) close()
  }
</script>

<Modal title={t('rv.new')} subtitle={t('rd.subtitle')} width={rows.length ? 620 : 520} onclose={close}>
  <form class="flex flex-col gap-4" onsubmit={(e) => { e.preventDefault(); save() }}>
    <div class="grid grid-cols-2 gap-3">
      <label>
        <span class="label">{t('rd.day')}</span>
        <input type="date" class="field" bind:value={day} max={now.slice(0, 10)} />
      </label>
      <label>
        <span class="label">{t('rd.time')}</span>
        <input type="time" class="field" bind:value={hour} />
      </label>
    </div>
    {#if inFuture}<p class="hint -mt-2 text-neg!">{t('rd.future')}</p>
    {:else if tooEarly}<p class="hint -mt-2 text-neg!">{t('rd.too_early', shortDate(start))}</p>{/if}

    {#if !split}
      <label>
        <span class="label">{t('rd.actual')}</span>
        <div class="relative">
          <!-- svelte-ignore a11y_autofocus -->
          <input class="field num pr-8 text-lg font-semibold" bind:value={actual} placeholder={t('rd.actual_hint')} inputmode="decimal" autofocus />
          <span class="absolute top-1/2 right-3 -translate-y-1/2 text-muted">€</span>
        </div>
      </label>
    {/if}
    <AccountsEditor bind:rows {sum} last={(id) => history(d, id)[0]} />

    <div class="grid grid-cols-2 gap-3 rounded-xl bg-surface-2 p-4">
      <div>
        <div class="text-xs text-muted">{t('rd.estimated')}</div>
        <div class="num mt-0.5 text-lg font-semibold">{estimated === null ? '—' : euro(estimated)}</div>
      </div>
      <div>
        <div class="text-xs text-muted">{t('rd.difference')}</div>
        <div class="num mt-0.5 text-lg font-semibold {diff ? (diff < 0 ? 'text-neg' : 'text-pos') : ''}">{diff === null ? '—' : euro(diff, true)}</div>
      </div>
    </div>

    {#if diff === 0}
      <div class="flex items-center gap-2 text-sm text-pos"><CircleCheck size={17} /> {t('rd.exact')}</div>
    {:else if diff !== null}
      <div class="flex gap-2.5 rounded-xl bg-warn-soft px-3.5 py-2.5 text-[13px] text-fg-2">
        <TriangleAlert size={17} class="mt-px shrink-0 text-warn" />
        <span>{diff < 0 ? t('rd.missing', euro(-diff)) : t('rd.extra', euro(diff))}</span>
      </div>
      <Toggle bind:on={book} label={t('rd.book')} description={t('rd.book_hint')} />
    {/if}

    <label>
      <span class="label">{t('rd.note')}</span>
      <input class="field" bind:value={note} placeholder={t('rd.optional')} />
    </label>
    <button type="submit" class="hidden" aria-hidden="true"></button>
  </form>

  {#snippet footer()}
    <button class="btn btn-text" onclick={close}>{t('common.cancel')}</button>
    <button class="btn btn-primary" disabled={!valid || busy} onclick={save}>{t('rd.save')}</button>
  {/snippet}
</Modal>
