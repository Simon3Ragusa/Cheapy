<script lang="ts">
  import { app, ui } from '../lib/state.svelte'
  import { accountIcon, history } from '../lib/accounts'
  import { euro, shortDate, time } from '../lib/format'
  import { t } from '../lib/i18n.svelte'
  import Modal from '../lib/components/Modal.svelte'

  let { id }: { id: string } = $props()
  const close = () => (ui.dialog = null)
  const d = $derived(app.data!)
  const account = $derived(d.settings.accounts?.find((a) => a.id === id))
  const list = $derived(history(d, id))
  const Icon = $derived(accountIcon(account?.kind ?? ''))
</script>

<Modal title={account?.name ?? list[0]?.name ?? ''} subtitle={t('ac.history_hint')} width={460} onclose={close}>
  {#if !list.length}
    <p class="py-6 text-center text-sm text-muted">{t('ac.none')}</p>
  {:else}
    <ul class="-mx-2 flex flex-col">
      {#each list as o, i (o.date + i)}
        <li class="flex items-center gap-3 rounded-xl px-2 py-2 {i === 0 ? 'bg-surface-2' : ''}">
          <span class="inline-flex size-8 shrink-0 items-center justify-center rounded-lg bg-surface-2 text-fg-2"><Icon size={16} /></span>
          <div class="min-w-0 flex-1">
            <div class="text-sm">{o.review ? t('ac.review') : t('ac.initial')}
              {#if account && o.name !== account.name}<span class="text-xs text-muted">· {t('ac.was', o.name)}</span>{/if}</div>
            <div class="num text-xs text-muted">{shortDate(o.date)} {time(o.date)}</div>
          </div>
          <span class="num text-sm font-medium {o.amount < 0 ? 'text-neg' : ''}">{euro(o.amount)}</span>
        </li>
      {/each}
    </ul>
  {/if}
</Modal>
