<script lang="ts">
  import { inApp, saveSettings, type TelegramStatus } from '../../lib/api'
  import { settingsIn } from '../../lib/settings'
  import { app, run } from '../../lib/state.svelte'
  import { t } from '../../lib/i18n.svelte'
  import TelegramConnect from '../../lib/components/TelegramConnect.svelte'
  import Shortcut from './Shortcut.svelte'

  let status = $state<TelegramStatus | null>(null)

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
  <TelegramConnect bind:status />
  {#if status?.connected}
    <div class="mt-5 divide-y divide-line">
      {@render toggle('mark_exported', t('tg.mark'), t('tg.mark_hint'))}
      {@render toggle('log_in_chat', t('tg.log'), t('tg.log_hint'))}
      {@render toggle('chat_commands', t('tg.commands'), t('tg.commands_hint'))}
      {@render toggle('monthly_report', t('tg.report'), t('tg.report_hint'))}
    </div>
    {#key status}
      <Shortcut chat={status.chat} usableChat={status.chat_type === 'group' || status.chat_type === 'channel'} />
    {/key}
  {/if}
{/if}
