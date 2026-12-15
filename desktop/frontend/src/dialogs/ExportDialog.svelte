<script lang="ts">
  import { onMount } from 'svelte'
  import { CircleAlert, LoaderCircle, RotateCcw, Send, TriangleAlert } from '@lucide/svelte'
  import { confirmExport, prepareExport, type ExportAction, type ExportPreview, type TelegramMessage } from '../lib/api'
  import { app, notify, run, ui } from '../lib/state.svelte'
  import { euro, dayMonthShort, time } from '../lib/format'
  import { t, tn } from '../lib/i18n.svelte'
  import { EXPENSE, INCOME, type Transaction } from '../lib/types'
  import Modal from '../lib/components/Modal.svelte'

  let { fromStart = false }: { fromStart?: boolean } = $props()
  const close = () => (ui.dialog = null)
  const d = app.data!

  type Tab = 'valid' | 'to_map' | 'invalid' | 'fixed' | 'ambiguous' | 'present'
  let preview = $state<ExportPreview | null>(null)
  let error = $state('')
  let busy = $state(true)
  let mapping = $state<Record<string, string>>({})
  let action = $state<Record<string, ExportAction>>({})
  let linkRef = $state<Record<string, string>>({})
  let tab = $state<Tab>('valid')
  let fMonth = $state('')
  let fCat = $state('')
  let fAmount = $state('')

  async function load(all: boolean) {
    busy = true; error = ''; preview = null
    try {
      const p = await prepareExport(all)
      // a category written almost right starts on the one it looks like: the person can still change it
      mapping = Object.fromEntries(p.to_map.map((m) => [String(m.id), m.suggestion]))
      // what was left for later, or may already be saved by an older version, stays as it is until chosen
      const first = (m: TelegramMessage, usual: ExportAction): [string, ExportAction] => [String(m.id), m.deferred ? 'later' : usual]
      action = Object.fromEntries([
        ...p.valid.map((m) => first(m, 'import')),
        ...p.to_map.map((m) => first(m, m.suggestion ? 'import' : 'discard')),
        ...p.invalid.map((m) => first(m, 'discard')),
        ...p.ambiguous.map((m) => first(m, 'later')),
      ])
      linkRef = {}
      fMonth = fCat = fAmount = ''
      tab = p.to_map.length ? 'to_map' : p.ambiguous.length ? 'ambiguous' : p.valid.length ? 'valid' : p.fixed_costs.length ? 'fixed' : 'invalid'
      preview = p
    } catch (e) {
      error = (e as Error).message
    }
    busy = false
  }
  onMount(() => load(fromStart))

  const typeOf = (name: string) => d.categories.find((c) => c.name === name)?.type ?? EXPENSE
  const catOf = (m: TelegramMessage) => m.category || mapping[String(m.id)] || ''
  const candidates = $derived(preview ? [...preview.valid, ...preview.to_map, ...preview.invalid, ...preview.ambiguous] : [])
  const count = (a: ExportAction) => candidates.filter((m) => action[String(m.id)] === a).length
  // what will really be done: an import without a category or a link without a row blocks the save
  const toImport = $derived(candidates.filter((m) => action[String(m.id)] === 'import').length)
  const toLink = $derived(count('link'))
  const toLater = $derived(count('later'))
  const rejected = $derived(count('discard'))
  const toSave = $derived(preview ? toImport + preview.fixed_costs.length : 0)
  const incomplete = $derived(candidates.some((m) => {
    const a = action[String(m.id)]
    return (a === 'import' && !catOf(m)) || (a === 'link' && !linkRef[String(m.id)])
  }))
  const empty = $derived(!!preview && !candidates.length && !preview.fixed_costs.length)

  // filters: month, category (also the one chosen or written), exact amount
  const months = $derived([...new Set([...candidates, ...(preview?.present ?? [])].map((m) => m.date.slice(0, 7)))].sort())
  const cats = $derived([...new Set([...candidates, ...(preview?.present ?? [])].map((m) => catOf(m) || m.written_category).filter(Boolean))].sort())
  const shown = (m: TelegramMessage) => {
    const amount = Number(fAmount.replace(',', '.'))
    return (!fMonth || m.date.startsWith(fMonth)) && (!fCat || (catOf(m) || m.written_category) === fCat) &&
      (!fAmount.trim() || (!Number.isNaN(amount) && Math.abs(m.amount - amount) < 0.005))
  }

  // the two newer cards only when they have something
  const cards = $derived(preview ? ([
    ['valid', t('ex.ready'), preview.valid.length, preview.valid.some((m) => m.warning) ? 'text-warn' : ''],
    ['to_map', t('ex.to_fix'), preview.to_map.length, preview.to_map.some((m) => !catOf(m)) ? 'text-warn' : ''],
    ['ambiguous', t('ex.to_check'), preview.ambiguous.length, 'text-warn'],
    ['fixed', t('ov.fixed_costs'), preview.fixed_costs.length, ''],
    ['invalid', t('ex.rejected'), preview.invalid.length, ''],
    ['present', t('ex.present'), preview.present.length, ''],
  ] as [Tab, string, number, string][]).filter(([id, , n]) => n || (id !== 'ambiguous' && id !== 'present')) : [])

  const rowText = (r: Transaction) =>
    `${dayMonthShort(r.date)} · ${r.category} · ${euro(r.type === EXPENSE ? -r.amount : r.amount, true)}${r.note ? ` · ${r.note}` : ''}`

  // rows a message may be linked to: the older version's row first, then its month; never another message's
  const otherMessage = (ref: string, id: number) => { const r = /^TG-(\d+)(@|$)/.exec(ref); return !!r && Number(r[1]) !== id }
  const unavailable = $derived(new Set(preview?.linked_refs ?? []))
  const targets = (m: TelegramMessage): Transaction[] => {
    const month = d.months[m.date.slice(0, 7)]?.transactions ?? []
    return [...m.matches, ...month.filter((r) => !m.matches.some((x) => x.ref === r.ref))]
      .filter((r) => !unavailable.has(r.ref) && !otherMessage(r.ref, m.id))
  }

  const normalizeNote = (note: string) => note.trim().replace(/\s+/g, ' ').toLowerCase()
  const autoLinks = $derived.by(() => {
    if (!fMonth || !preview) return []
    const taken = new Set([
      ...preview.present.flatMap((m) => m.matches.map((r) => r.ref)),
      ...Object.entries(linkRef).filter(([id]) => action[id] === 'link').map(([, ref]) => ref),
    ])
    const matches = candidates.filter((m) => m.date.startsWith(fMonth) && !m.error && catOf(m))
      .map((m) => ({ m, rows: targets(m).filter((r) => {
        const note = normalizeNote(m.note)
        const sameDate = note ? r.date.slice(0, 10) === m.date.slice(0, 10) : r.date === m.date
        return !!r.ref && !/^TG-\d+@/.test(r.ref) && sameDate && r.category === catOf(m) &&
          r.type === typeOf(catOf(m)) && Math.round(r.amount * 100) === Math.round(m.amount * 100) &&
          normalizeNote(r.note) === note
      }) }))
    const uses = new Map<string, number>()
    for (const { rows } of matches) {
      for (const { ref } of rows) uses.set(ref, (uses.get(ref) ?? 0) + 1)
    }
    return matches.flatMap(({ m, rows }) => {
      const id = String(m.id)
      const ref = rows[0]?.ref
      return rows.length === 1 && uses.get(ref) === 1 && !taken.has(ref) &&
        shown(m) && ['import', 'later'].includes(action[id]) ? [{ id, ref }] : []
    })
  })

  function applyAutoLinks() {
    for (const { id, ref } of autoLinks) {
      linkRef[id] = ref
      action[id] = 'link'
    }
  }

  async function confirm() {
    busy = true
    const choices = Object.fromEntries(candidates.map((m) => {
      const id = String(m.id)
      return [id, { action: action[id], ref: action[id] === 'link' ? linkRef[id] : '' }]
    }))
    const r = await run(() => confirmExport(mapping, choices), (res) =>
      res.added ? (res.months.length > 1 ? tn('ex.saved_months', res.added, res.months.length) : tn('ex.saved', res.added)) : t('ex.nothing_new'),
      (res) => res.months.at(-1))
    busy = false
    if (r.ok) {
      if (r.r.warning) notify(r.r.warning, 'error')
      close()
    }
  }

  const goToSettings = () => { ui.page = 'settings'; ui.settingsSection = 'telegram'; close() }
</script>

{#snippet line(m: TelegramMessage, cat: string)}
  <div class="flex min-w-0 flex-1 items-center gap-3">
    <span class="num w-[70px] shrink-0 text-xs text-muted">{dayMonthShort(m.date)} · {time(m.date)}</span>
    <div class="min-w-0 flex-1">
      <div class="truncate text-sm">{m.note || cat || m.text}</div>
      <div class="truncate text-xs text-muted">{cat || m.error}{m.deferred ? ` · ${t('ex.deferred')}` : ''}</div>
    </div>
    {#if !m.error}
      <span class="num text-sm font-medium {typeOf(cat) === INCOME ? 'text-pos' : ''} {m.warning ? 'text-warn!' : ''}">{euro(typeOf(cat) === EXPENSE ? -m.amount : m.amount, true)}</span>
    {/if}
  </div>
{/snippet}

{#snippet decide(m: TelegramMessage, canImport: boolean)}
  {@const id = String(m.id)}
  <div class="flex shrink-0 flex-col items-end gap-1">
    <select class="field w-36! py-1.5 text-[13px]" bind:value={action[id]}>
      {#if canImport}<option value="import">{t('ex.import')}</option>{/if}
      <option value="link">{t('ex.link')}</option>
      <option value="later">{t('ex.later')}</option>
      <option value="discard">{t('ex.discard')}</option>
    </select>
    {#if action[id] === 'import' && !m.category}
      <select class="field w-44! py-1.5 text-[13px]" bind:value={mapping[id]}>
        <option value="">{t('ex.pick_category')}</option>
        {#each d.categories as c (c.name)}<option value={c.name}>{c.name}{c.type === INCOME ? ` (${t('ex.income_short')})` : ''}</option>{/each}
      </select>
    {:else if action[id] === 'link'}
      <select class="field w-56! py-1.5 text-[13px]" bind:value={linkRef[id]}>
        <option value="">{t('ex.pick_row')}</option>
        {#each targets(m) as r (r.ref)}<option value={r.ref}>{rowText(r)}</option>{/each}
      </select>
    {/if}
  </div>
{/snippet}

<Modal title={preview?.from_start || fromStart ? t('ex.reread') : t('nav.export')}
  subtitle={t('ex.subtitle')} width={720} onclose={close}>
  {#if busy && !preview}
    <div class="flex flex-col items-center gap-3 py-12 text-sm text-muted">
      <LoaderCircle size={24} class="spin" /> {t('ex.reading')}
    </div>
  {:else if error}
    <div class="flex flex-col items-center gap-3 py-8 text-center">
      <CircleAlert size={28} class="text-neg" />
      <p class="max-w-sm text-sm text-fg-2">{error}</p>
      <div class="mt-2 flex gap-2">
        <button class="btn" onclick={goToSettings}>{t('ex.open_settings')}</button>
        <button class="btn" onclick={() => load(fromStart)}><RotateCcw size={15} /> {t('ex.retry')}</button>
      </div>
    </div>
  {:else if preview && empty}
    <div class="flex flex-col items-center gap-2 py-10 text-center">
      <Send size={26} class="text-muted" />
      <p class="text-sm font-medium">{t('ex.no_new')}</p>
      <p class="max-w-sm text-[13px] text-muted">
        {preview.already_present ? tn('ex.already', preview.already_present) : t('ex.all_done')}
      </p>
    </div>
  {:else if preview}
    {#if preview.anomalies}
      <div class="mb-3 flex items-start gap-2 rounded-xl border border-warn/30 bg-warn-soft px-3.5 py-2.5 text-[13px] text-warn">
        <TriangleAlert size={16} class="mt-px shrink-0" />
        <span>{tn('ex.anomalies', preview.anomalies)}{d.settings.log_in_chat ? ` ${t('ex.anomalies_chat')}` : ''}</span>
      </div>
    {/if}
    <div class="mb-3 grid gap-2" style="grid-template-columns: repeat({cards.length}, minmax(0, 1fr))">
      {#each cards as [id, name, n, cls] (id)}
        <button class="rounded-xl border px-3 py-2 text-left transition {tab === id ? 'border-accent bg-accent-soft/50' : 'border-line hover:bg-surface-2'}"
          onclick={() => (tab = id)} disabled={!n}>
          <div class="truncate text-xs text-muted">{name}</div>
          <div class="num text-lg font-semibold {cls}">{n}</div>
        </button>
      {/each}
    </div>

    {#if tab !== 'fixed'}
      <div class="mb-2 flex flex-wrap gap-2">
        <select class="field py-1.5 text-[13px]" aria-label={t('ex.all_months')} bind:value={fMonth}>
          <option value="">{t('ex.all_months')}</option>
          {#each months as k (k)}<option value={k}>{d.months[k]?.name ?? k}</option>{/each}
        </select>
        <select class="field py-1.5 text-[13px]" aria-label={t('ex.all_categories')} bind:value={fCat}>
          <option value="">{t('ex.all_categories')}</option>
          {#each cats as c (c)}<option value={c}>{c}</option>{/each}
        </select>
        <input class="field num w-28! py-1.5 text-[13px]" inputmode="decimal" aria-label={t('ex.amount_filter')} placeholder={t('ex.amount_filter')} bind:value={fAmount} />
      </div>
      {#if fMonth}
        <div class="mb-3 flex flex-wrap items-center gap-2">
          <button type="button" class="btn btn-small" disabled={busy || !autoLinks.length} onclick={applyAutoLinks}>{t('ex.auto_link', autoLinks.length)}</button>
          <span class="text-xs text-muted">{t('ex.auto_link_hint')}</span>
        </div>
      {/if}
    {/if}

    <div class="divide-y divide-line">
      {#if tab === 'valid'}
        {#each preview.valid.filter(shown) as m (m.id)}
          <div class="flex items-center gap-3 py-2">{@render line(m, m.category)}{@render decide(m, true)}</div>
          {#if m.warning}
            <div class="-mt-1 flex items-center gap-1.5 pb-2 pl-[82px] text-xs text-warn"><TriangleAlert size={13} /> {m.warning} · «{m.text}»</div>
          {/if}
        {/each}
      {:else if tab === 'to_map'}
        <p class="pb-2 text-[13px] text-fg-2">{t('ex.to_map_hint')}</p>
        {#each preview.to_map.filter(shown) as m (m.id)}
          <div class="flex items-center gap-3 py-2">
            <div class="min-w-0 flex-1">
              <div class="truncate text-sm"><span class="rounded bg-warn-soft px-1.5 py-px font-medium text-warn">{m.written_category}</span> {m.note}</div>
              <div class="num text-xs text-muted">{dayMonthShort(m.date)} · {time(m.date)} · {euro(m.amount)}{m.suggestion ? ` · ${t('ex.maybe', m.suggestion)}` : ''}{m.deferred ? ` · ${t('ex.deferred')}` : ''}</div>
            </div>
            {@render decide(m, true)}
          </div>
        {/each}
      {:else if tab === 'ambiguous'}
        <p class="pb-2 text-[13px] text-fg-2">{t('ex.ambiguous_hint')}</p>
        {#each preview.ambiguous.filter(shown) as m (m.id)}
          <div class="flex items-start gap-3 py-2">
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-3">{@render line(m, catOf(m) || m.written_category)}</div>
              {#each m.matches as r (r.ref)}<div class="truncate pl-[82px] text-xs text-muted">≈ {rowText(r)}</div>{/each}
            </div>
            {@render decide(m, true)}
          </div>
        {/each}
      {:else if tab === 'fixed'}
        <p class="pb-2 text-[13px] text-fg-2">{t('ex.fixed_hint')}</p>
        {#each preview.fixed_costs as m (m.ref)}
          <div class="flex items-center gap-3 py-2">
            <span class="num w-[70px] shrink-0 text-xs text-muted">{dayMonthShort(m.date)}</span>
            <div class="min-w-0 flex-1 truncate text-sm">{m.note || m.category} <span class="text-xs text-muted">· {m.category}</span></div>
            <span class="num text-sm font-medium">{euro(-m.amount, true)}</span>
          </div>
        {/each}
      {:else if tab === 'present'}
        <p class="pb-2 text-[13px] text-fg-2">{t('ex.present_hint')}</p>
        {#each preview.present.filter(shown) as m (m.id)}
          <div class="flex items-center gap-3 py-2">
            {@render line(m, m.matches[0]?.category || catOf(m))}
            <span class="rounded bg-surface-2 px-1.5 py-px text-xs text-muted">{m.linked ? t('ex.linked') : t('ex.imported')}</span>
          </div>
        {/each}
      {:else}
        <p class="pb-2 text-[13px] text-fg-2">{t('ex.invalid_hint')}{d.settings.mark_exported ? t('ex.invalid_marked') : ''}.</p>
        {#each preview.invalid.filter(shown) as m (m.id)}
          <div class="flex items-center gap-3 py-2">
            <div class="min-w-0 flex-1">
              <div class="truncate text-sm">{m.text}</div>
              <div class="text-xs text-muted">{dayMonthShort(m.date)} · {m.error}{m.deferred ? ` · ${t('ex.deferred')}` : ''}</div>
            </div>
            {@render decide(m, false)}
          </div>
        {/each}
      {/if}
    </div>
    {#if preview.already_present}
      <p class="hint mt-3">{tn('ex.skipped', preview.already_present)}</p>
    {/if}
  {/if}

  {#snippet footer()}
    {#if !error && !fromStart && preview && !preview.from_start}
      <button class="btn btn-text mr-auto -ml-2 text-[13px]" disabled={busy} onclick={() => load(true)}
        title={t('ex.reread_hint')}>
        <RotateCcw size={14} /> {t('ex.reread')}
      </button>
    {/if}
    <button class="btn btn-text" onclick={close}>{empty || error ? t('common.close') : t('common.cancel')}</button>
    {#if preview && !empty}
      <button class="btn btn-primary" disabled={busy || incomplete} onclick={confirm}>
        {#if busy}<LoaderCircle size={15} class="spin" />{/if}
        {tn('ex.save_n', toSave)}{toLink ? ` · ${t('ex.link_n', toLink)}` : ''}{toLater ? ` · ${t('ex.later_n', toLater)}` : ''}{rejected ? ` · ${t('ex.discard_n', rejected)}` : ''}
      </button>
    {/if}
  {/snippet}
</Modal>
