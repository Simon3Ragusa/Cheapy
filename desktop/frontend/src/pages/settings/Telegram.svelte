<script lang="ts">
  import { onMount } from 'svelte'
  import { inApp, saveSettings, telegramStatus, type TelegramStatus } from '../../lib/api'
  import { settingsIn } from '../../lib/settings'
  import { app, run } from '../../lib/state.svelte'
  import { t } from '../../lib/i18n.svelte'
  import TelegramConnect from '../../lib/components/TelegramConnect.svelte'
  import Shortcut from './Shortcut.svelte'
  import Modal from '../../lib/components/Modal.svelte'

  let status = $state<TelegramStatus | null>(null)
  let wizard = $state<'telegram' | 'shortcut' | null>(null)
  const closeWizard = () => (wizard = null)
  const usableChat = $derived(status?.chat_type === 'group' || status?.chat_type === 'channel')
  onMount(async () => {
    if (!inApp()) return
    try { status = await telegramStatus() } catch (e) {
      status = { configured: false, connected: false, user: '', chat: '', error: (e as Error).message }
    }
  })

  // switches: saved at once
  type Flag = 'mark_exported' | 'log_in_chat' | 'chat_commands' | 'monthly_report'
  const s = $derived(app.data!.settings)
  function set(key: Flag, v: boolean) {
    run(() => saveSettings(settingsIn(app.data!.settings, { [key]: v })))
  }
</script>

{#snippet toggle(key: Flag, label: string, description: string)}
  <label class="flex cursor-pointer items-start justify-between gap-4 py-2.5">
    <span><span class="block text-sm">{label}</span><span class="hint block">{description}</span></span>
    <button type="button" role="switch" aria-checked={s[key]} aria-label={label} class="switch mt-0.5"
      onclick={() => set(key, !s[key])}></button>
  </label>
{/snippet}

<h2 class="text-[15px] font-semibold">Telegram</h2>
<p class="mt-0.5 text-[13px] text-muted">{t('tg.subtitle')}</p>

{#if !inApp()}
  <p class="mt-6 text-sm text-muted">{t('tg.app_only')}</p>
{:else}
  <div class="mt-5 space-y-3">
    <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-line p-4">
      <div>
        <p class="text-sm font-medium">{t(status?.connected ? 'tg.configure' : 'tg.connect')}</p>
        {#if status?.connected}
          <p class="text-xs text-muted">{t('tg.connected_as', status.user)}</p>
          <p class="text-xs text-muted">{status.chat ? t('tg.expenses_chat', status.chat) : t('tg.choose_chat_hint')}</p>
        {/if}
      </div>
      <button type="button" class="btn btn-small" onclick={() => (wizard = 'telegram')}>{t('tg.open_wizard')}</button>
    </div>
    <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-line p-4">
      <div>
        <p class="text-sm font-medium">{t('sc.title')}</p>
        {#if !usableChat}<p class="text-xs text-muted">{t('sc.use_chat_no')}</p>{/if}
      </div>
      <button type="button" class="btn btn-small" disabled={!status?.connected || !usableChat} onclick={() => (wizard = 'shortcut')}>{t('tg.open_wizard')}</button>
    </div>
  </div>
  {#if status?.connected}
    <div class="mt-5 divide-y divide-line">
      {@render toggle('mark_exported', t('tg.mark'), t('tg.mark_hint'))}
      {@render toggle('log_in_chat', t('tg.log'), t('tg.log_hint'))}
      {@render toggle('chat_commands', t('tg.commands'), t('tg.commands_hint'))}
      {@render toggle('monthly_report', t('tg.report'), t('tg.report_hint'))}
    </div>
  {/if}
{/if}

{#if wizard === 'telegram'}
  <Modal title={t('tg.configure')} width={640} onclose={closeWizard}>
    <TelegramConnect bind:status onFinish={closeWizard} />
  </Modal>
{:else if wizard === 'shortcut' && status?.connected}
  <Modal title={t('sc.title')} width={680} onclose={closeWizard}>
    <Shortcut chat={status.chat} {usableChat} onFinish={closeWizard} />
  </Modal>
{/if}
