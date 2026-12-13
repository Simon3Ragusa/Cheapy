<script lang="ts">
  // iPhone widget: step-by-step guide shared by Settings → Telegram and the setup wizard. The desktop only
  // ever sees the bot's public @username; the token goes from BotFather straight into the shortcut on the iPhone.
  import { onMount } from 'svelte'
  import { Check, Copy, LoaderCircle, Monitor, Send, ShieldAlert, Smartphone, Unlink } from '@lucide/svelte'
  import { openLink, mode, shortcut, configureShortcut, disconnectShortcut, iPhoneProfile, sendShortcutCode, type Shortcut } from '../../lib/api'
  import { notify } from '../../lib/state.svelte'
  import { t, type Key } from '../../lib/i18n.svelte'
  import { ClipboardSetText } from '../../../wailsjs/runtime/runtime'

  // ready: the setup code is up to date (the wizard then shows "Next" instead of "Skip")
  let { chat, usableChat, ready = $bindable(false) }: { chat: string; usableChat: boolean; ready?: boolean } = $props()

  let sc = $state<Shortcut | null>(null)
  $effect(() => { ready = !!sc?.sent && !sc.stale })
  let username = $state('')
  let changeBot = $state(false)
  let busy = $state(false) // one action at a time: a second tap does nothing
  let error = $state('')
  let warnings = $state<string[]>([])

  onMount(async () => { try { sc = await shortcut() } catch (e) { error = (e as Error).message } })

  async function action(f: () => Promise<void>) {
    if (busy) return
    busy = true
    error = ''
    try { await f() } catch (e) { error = (e as Error).message }
    busy = false
  }
  const addBot = () => action(async () => {
    sc = await configureShortcut(username)
    username = ''; changeBot = false
    notify(t('sc.bot_added', sc.bot, chat))
  })
  const sendCode = () => action(async () => {
    warnings = (await sendShortcutCode()).warnings ?? []
    sc = await shortcut()
    notify(t('sc.code_sent'))
  })
  const copyCode = () => action(async () => {
    const p = await iPhoneProfile()
    warnings = p.warnings ?? []
    if (!await ClipboardSetText(p.code)) throw new Error(t('sc.copy_error'))
    sc = await shortcut()
    notify(t('sc.code_copied'))
  })
  const forget = () => action(async () => { await disconnectShortcut(); sc = await shortcut() })
</script>

{#snippet where(phone: boolean, label: Key)}
  <span class="mr-1.5 inline-flex items-center gap-1 rounded-full bg-surface-2 px-2 py-0.5 align-middle text-[11px] font-medium text-fg-2">
    {#if phone}<Smartphone size={11} />{:else}<Monitor size={11} />{/if} {t(label)}
  </span>
{/snippet}

{#snippet stepTitle(n: number, done: boolean, title: string)}
  <div class="flex items-center gap-2 text-sm font-medium">
    <span class="flex size-5 shrink-0 items-center justify-center rounded-full text-[11px] {done ? 'bg-pos-soft text-pos' : 'bg-surface-2 text-fg-2'}">
      {#if done}<Check size={12} />{:else}{n}{/if}
    </span>
    {title}
  </div>
{/snippet}

<div class="mt-6 rounded-xl border border-line p-4">
  <div class="flex items-center gap-2 text-sm font-medium"><Smartphone size={16} /> {t('sc.title')}</div>
  <p class="mt-1 text-[13px] text-fg-2">{t('sc.subtitle')}</p>

  {#if !sc}
    {#if error}<p class="mt-3 text-sm text-warn" role="alert">{error}</p>
    {:else}<div class="mt-3 flex items-center gap-2 text-sm text-muted"><LoaderCircle size={15} class="spin" /> …</div>{/if}
  {:else if mode() !== 'window'}
    <p class="mt-3 text-[13px] text-fg-2">{t('tg.app_only')}</p>
  {:else if !usableChat}
    <p class="mt-3 text-[13px] text-fg-2">{t('sc.use_chat_no')}</p>
  {:else}
    <ol class="mt-4 space-y-5">
      <!-- 1. the bot, created by the user with BotFather -->
      <li>
        {@render stepTitle(1, sc.configured, t('sc.s1_title'))}
        <p class="mt-1.5 pl-7 text-[13px] text-fg-2">
          {@render where(true, 'sc.on_any')}
          {t('sc.s1_a')} <button type="button" class="font-medium text-accent hover:underline" onclick={() => openLink('https://t.me/BotFather')}>@BotFather</button>
          {t('sc.s1_b')} <span class="font-mono">/newbot</span>{t('sc.s1_c')}
        </p>
        <p class="mt-1 pl-7 text-xs text-muted">{t('sc.s1_next')}</p>
        <p class="mt-1 flex items-start gap-1.5 pl-7 text-xs text-warn"><ShieldAlert size={14} class="mt-px shrink-0" /> {t('sc.s1_no_token')}</p>
      </li>

      <!-- 2. the bot added to the expenses chat by its public username -->
      <li>
        {@render stepTitle(2, sc.configured && !changeBot, t('sc.s2_title', chat))}
        <div class="pl-7">
          {#if sc.configured && !changeBot}
            <p class="mt-1.5 text-[13px] text-fg-2">{t('sc.s2_done', sc.bot, chat)}</p>
            <div class="mt-2 flex gap-2">
              <button class="btn btn-small" disabled={busy} onclick={() => (changeBot = true)}>{t('sc.change_bot')}</button>
              <button class="btn btn-text btn-small" disabled={busy} onclick={forget}><Unlink size={14} /> {t('sc.forget')}</button>
            </div>
          {:else}
            <p class="mt-1.5 text-[13px] text-fg-2">{@render where(false, 'sc.on_computer')} {t('sc.s2_how')}</p>
            <form class="mt-2 flex gap-2" onsubmit={(e) => { e.preventDefault(); addBot() }}>
              <input class="field w-64! font-mono text-[13px]" bind:value={username} placeholder="@mario_expenses_bot" autocomplete="off" spellcheck="false" disabled={busy} />
              <button class="btn btn-primary btn-small" disabled={busy || !username.trim()}>
                {#if busy}<LoaderCircle size={14} class="spin" />{/if} {t('sc.add_bot')}
              </button>
              {#if changeBot}<button type="button" class="btn btn-text btn-small" disabled={busy} onclick={() => (changeBot = false)}>{t('common.cancel')}</button>{/if}
            </form>
            <p class="mt-1 text-xs text-muted">{t('sc.s2_rights')}</p>
          {/if}
        </div>
      </li>

      {#if sc.configured && !changeBot}
        <!-- 3. the setup code (no secret) to the user's own Saved Messages -->
        <li>
          {@render stepTitle(3, sc.sent && !sc.stale, t('sc.s3_title'))}
          <div class="pl-7">
            {#if sc.stale}<p class="mt-1.5 rounded-lg bg-warn-soft px-3 py-2 text-[13px] text-warn">{t('sc.stale')}</p>{/if}
            <p class="mt-1.5 text-[13px] text-fg-2">{@render where(false, 'sc.on_computer')} {t('sc.s3_how')}</p>
            <div class="mt-2 flex flex-wrap gap-2">
              <button class="btn btn-primary btn-small" disabled={busy} onclick={sendCode}>
                {#if busy}<LoaderCircle size={14} class="spin" />{:else}<Send size={14} />{/if} {t('sc.send_saved')}
              </button>
              <button class="btn btn-text btn-small" disabled={busy} onclick={copyCode}><Copy size={14} /> {t('sc.copy_code')}</button>
            </div>
            <p class="mt-1 text-xs text-muted">{t('sc.s3_next')}</p>
            {#each warnings as w}<p class="mt-1 text-xs text-warn">{w}</p>{/each}
          </div>
        </li>

        <!-- 4-6 on the iPhone -->
        <li>
          {@render stepTitle(4, false, t('sc.s4_title'))}
          <p class="mt-1.5 pl-7 text-[13px] text-fg-2">{@render where(true, 'sc.on_iphone')} {t('sc.s4_how')}</p>
          <p class="mt-1 pl-7 text-xs text-muted">{t('sc.s4_next')}</p>
        </li>
        <li>
          {@render stepTitle(5, false, t('sc.s5_title'))}
          <p class="mt-1.5 pl-7 text-[13px] text-fg-2">{@render where(true, 'sc.on_iphone')} {t('sc.s5_how')}</p>
          <p class="mt-1 pl-7 text-xs text-muted">{t('sc.s5_check')}</p>
          <p class="mt-1 flex items-start gap-1.5 pl-7 text-xs text-warn"><ShieldAlert size={14} class="mt-px shrink-0" /> {t('sc.secret')}</p>
        </li>
        <li>
          {@render stepTitle(6, false, t('sc.s6_title'))}
          <p class="mt-1.5 pl-7 text-[13px] text-fg-2">{@render where(true, 'sc.on_iphone')} {t('sc.s6_how')}</p>
          <p class="mt-1 pl-7 text-xs text-muted">{t('sc.s6_errors')}</p>
        </li>
        <li>
          {@render stepTitle(7, false, t('sc.s7_title'))}
          <p class="mt-1.5 pl-7 text-[13px] text-fg-2">{@render where(true, 'sc.on_iphone')} {t('sc.s7_how')}</p>
        </li>
      {/if}
    </ol>

    {#if error}<p class="mt-3 text-sm text-warn" role="alert">{error}</p>{/if}
    <p class="mt-4 text-xs text-muted">{t('sc.rotate')}
      <button class="text-accent hover:underline" onclick={() => openLink(sc!.guide)}>{t('sc.guide')}</button></p>
  {/if}
</div>
