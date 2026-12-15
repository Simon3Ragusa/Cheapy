<script lang="ts">
  // Telegram sign-in (QR code, or phone number and code; then the password if any), account check and
  // choice of the expenses chat. Shared by Settings → Telegram and the setup wizard.
  import { onDestroy, onMount } from 'svelte'
  import { CircleCheck, LoaderCircle, LogOut, MessageCircle, Search, ShieldAlert } from '@lucide/svelte'
  import {
    listen, mode, openLink, telegramSignIn, telegramChats, telegramLogOut, telegramSendCode,
    telegramPassword, telegramChooseChat, telegramCreateChannel, telegramQR, telegramQRCancel, telegramSaveCredentials, telegramStatus, type TelegramChat, type TelegramStatus,
  } from '../api'
  import WizardHelp from './WizardHelp.svelte'
  import { notify } from '../state.svelte'
  import { i18n, t, type Key } from '../i18n.svelte'

  let { status = $bindable(null), onFinish }: { status?: TelegramStatus | null; onFinish?: () => void } = $props()
  let chatStep = $state(false)
  let busy = $state(false)

  // sign in: QR code by default (window only: in the browser the login token must not travel over the local server)
  const qrAvailable = mode() === 'window'
  let step = $state<'qr' | 'phone' | 'code' | 'password'>(qrAvailable ? 'qr' : 'phone')
  let apiID = $state('')
  let apiHash = $state('')
  let editCredentials = $state(false)
  let savedCredentials = $state(false)
  const topic = $derived(!status?.configured || editCredentials ? 'keys' : status.connected ? (onFinish && !chatStep ? 'account' : 'chat') : step)
  const progress = $derived(topic === 'keys' ? 1 : status?.connected && (!onFinish || chatStep) ? 3 : 2)
  let qr = $state('')
  let qrError = $state('')
  let attempt = 0 // answers of a replaced or abandoned QR login are ignored
  let mounted = false
  let phone = $state(i18n.lang === 'it' ? '+39 ' : '+')
  let code = $state('')
  let password = $state('')

  // chats
  let chats = $state<TelegramChat[] | null>(null)
  let search = $state('')
  const filtered = $derived((chats ?? []).filter((c) => c.name.toLowerCase().includes(search.toLowerCase())))

  async function refresh() {
    try { status = await telegramStatus() } catch (e) { status = { configured: false, connected: false, user: '', chat: '', error: (e as Error).message } }
  }

  async function startQR() {
    if (!mounted || busy) return
    const mine = ++attempt
    step = 'qr'; qr = ''; qrError = ''
    try {
      const needs2FA = await telegramQR()
      if (mine !== attempt) return
      qr = ''
      if (needs2FA) step = 'password'
      else {
        await refresh()
        if (mine === attempt && status?.connected) notify(t('tg.connected'))
      }
    } catch (e) {
      if (mine === attempt) {
        qr = ''
        qrError = (e as Error).message
      }
    }
  }
  function stopQR() {
    attempt++
    if (qrAvailable) telegramQRCancel().catch(() => {})
  }
  function usePhone() { stopQR(); step = 'phone' }

  const unlisten = qrAvailable ? listen('telegram-qr', (png: string) => { if (mounted && step === 'qr') qr = png }) : () => {}
  onMount(async () => {
    mounted = true
    await refresh()
    if (status?.configured && !status.connected && step === 'qr') startQR()
  })
  onDestroy(() => { mounted = false; stopQR(); unlisten() })

  async function action(f: () => Promise<unknown>) {
    busy = true
    try { await f() } catch (e) { notify((e as Error).message, 'error') }
    busy = false
  }

  async function saveCredentials() {
    stopQR()
    await action(async () => {
      await telegramSaveCredentials(apiID, apiHash)
      apiID = ''; apiHash = ''; editCredentials = false; savedCredentials = true
      step = 'qr'
      await refresh()
    })
    if (!editCredentials && status?.configured && !status.connected) startQR()
  }

  const sendCode = () => action(async () => { await telegramSendCode(phone); step = 'code' })
  const signIn = () => action(async () => {
    const needs2FA = await telegramSignIn(code.replace(/\s/g, ''))
    if (needs2FA) step = 'password'
    else { await refresh(); notify(t('tg.connected')) }
  })
  const sendPassword = () => action(async () => { await telegramPassword(password); password = ''; await refresh(); notify(t('tg.connected')) })
  async function logOut() {
    await action(async () => {
      await telegramLogOut(); code = ''; chats = null; chatStep = false; await refresh()
      step = qrAvailable ? 'qr' : 'phone'
    })
    if (qrAvailable && status?.configured && !status.connected) startQR()
  }
  const loadChats = () => action(async () => { chats = await telegramChats() })
  const choose = (c: TelegramChat) => action(async () => {
    await telegramChooseChat(c.id); chats = null; await refresh(); notify(t('tg.chat_chosen', c.name))
  })
  // private expenses channel: created only after an explicit confirmation, and only with no chat chosen
  let confirmChannel = $state(false)
  const createChannel = () => action(async () => {
    confirmChannel = false
    try {
      const name = await telegramCreateChannel(); chats = null; notify(t('tg.chat_chosen', name))
    } finally { await refresh() } // a failed attempt may leave the channel to find by hand
  })
  const chatTypes: Record<TelegramChat['type'], Key> = { user: 'tg.type_user', saved: 'tg.type_saved', group: 'tg.type_group', channel: 'tg.type_channel' }
</script>

{#if status && qrAvailable}
  <p class="text-xs font-medium text-muted">{t('sc.step_progress', progress, 3)}</p>
  <div class="mt-2 flex gap-1.5" aria-hidden="true">
    {#each [1, 2, 3] as n}<span class="h-1 flex-1 rounded-full {n <= progress ? 'bg-accent' : 'bg-line'}"></span>{/each}
  </div>
{/if}

{#if !status}
  <div class="mt-8 flex items-center gap-2 text-sm text-muted"><LoaderCircle size={16} class="spin" /> {t('tg.checking')}</div>
{:else}
  {#if savedCredentials && !editCredentials && !status.connected}
    <p class="mt-3 rounded-lg bg-pos-soft px-3 py-2 text-sm text-pos" role="status">{t('guide.saved_keys')}</p>
  {/if}
  {#if status.error && (status.configured || !qrAvailable)}
    <p class="mt-4 rounded-xl bg-neg-soft px-3.5 py-2.5 text-[13px] text-neg">{status.error}</p>
  {/if}

  {#if qrAvailable && (!status.configured || editCredentials)}
    <div class="mt-5 rounded-xl border border-line p-4">
      <div class="text-sm font-medium">{t('tg.keys_title')}</div>
      <p class="mt-1 text-[13px] text-fg-2">{t('tg.keys_how')}</p>
      <button type="button" class="mt-2 text-sm text-accent underline" onclick={() => openLink('https://my.telegram.org/apps')}>{t('tg.keys_open')}</button>
      <form class="mt-3 space-y-3" autocomplete="off" onsubmit={(e) => { e.preventDefault(); saveCredentials() }}>
        <label class="block text-xs text-muted">API ID
          <input class="field mt-1 w-full" bind:value={apiID} inputmode="numeric" autocomplete="off" />
        </label>
        <label class="block text-xs text-muted">API hash
          <input class="field mt-1 w-full" type="password" bind:value={apiHash} autocomplete="off" spellcheck="false" />
        </label>
        <p class="text-xs text-muted">{t('tg.keys_private')}</p>
        <button class="btn btn-primary" disabled={busy || !apiID.trim() || !apiHash.trim()}>{t('sc.up_next')}</button>
      </form>
    </div>
  {:else if status.configured && !status.connected}
    <!-- sign in: QR code, or phone number and code; then the password if the account has one -->
    <div class="mt-5 rounded-xl border border-line p-4">
      <div class="text-sm font-medium">{t('tg.step2')}</div>
      {#if step === 'qr'}
        <p class="mt-1 text-[13px] text-fg-2">{t('tg.qr_scan')}</p>
        <div class="mt-3 flex items-center gap-4">
          <div class="flex size-48 shrink-0 items-center justify-center rounded-lg bg-white p-2">
            {#if qr}<img src={qr} alt={t('tg.qr_scan')} class="size-full [image-rendering:pixelated]" />
            {:else if !qrError}<LoaderCircle size={20} class="spin text-muted" aria-label={t('tg.qr_loading')} />{/if}
          </div>
          <div class="flex flex-col items-start gap-2">
            {#if qrError}
              <p class="text-[13px] text-neg">{qrError}</p>
              <button class="btn btn-small" onclick={startQR}>{t('tg.qr_retry')}</button>
            {/if}
            <button class="btn btn-text -ml-2" onclick={usePhone}>{t('tg.use_phone')}</button>
          </div>
        </div>
        <p class="mt-2 text-xs text-muted">{t('tg.qr_next')}</p>
        <p class="mt-2 flex items-start gap-1.5 text-xs text-warn"><ShieldAlert size={14} class="mt-px shrink-0" /> {t('tg.qr_secret')}</p>
      {:else if step === 'phone'}
        <p class="mt-1 text-[13px] text-fg-2">{t('tg.code_will_arrive')}</p>
        <form class="mt-3 flex gap-2" onsubmit={(e) => { e.preventDefault(); sendCode() }}>
          <input class="field num w-56!" bind:value={phone} placeholder={t('tg.phone_example')} inputmode="tel" />
          <button class="btn btn-primary" disabled={phone.replace(/\D/g, '').length < 8 || busy}>
            {#if busy}<LoaderCircle size={15} class="spin" />{/if} {t('tg.send_code')}
          </button>
        </form>
        {#if qrAvailable}<button class="mt-2 text-xs text-muted hover:underline" disabled={busy} onclick={startQR}>{t('tg.use_qr')}</button>{/if}
      {:else if step === 'code'}
        <p class="mt-1 text-[13px] text-fg-2">{t('tg.write_code')}</p>
        <form class="mt-3 flex gap-2" onsubmit={(e) => { e.preventDefault(); signIn() }}>
          <!-- svelte-ignore a11y_autofocus -->
          <input class="field num w-40! tracking-[.3em]" bind:value={code} placeholder="12345" inputmode="numeric" autofocus />
          <button class="btn btn-primary" disabled={code.replace(/\D/g, '').length < 5 || busy}>{t('tg.sign_in')}</button>
          <button type="button" class="btn btn-text" onclick={() => (step = 'phone')}>{t('tg.change_number')}</button>
        </form>
        <p class="mt-2 flex items-start gap-1.5 text-xs text-warn"><ShieldAlert size={14} class="mt-px shrink-0" /> {t('tg.code_secret')}</p>
      {:else}
        <p class="mt-1 text-[13px] text-fg-2">{t('tg.two_step')}</p>
        <form class="mt-3 flex gap-2" onsubmit={(e) => { e.preventDefault(); sendPassword() }}>
          <!-- svelte-ignore a11y_autofocus -->
          <input type="password" class="field w-64!" bind:value={password} autofocus />
          <button class="btn btn-primary" disabled={!password || busy}>{t('tg.sign_in')}</button>
        </form>
      {/if}
      {#if qrAvailable}<button type="button" class="mt-3 text-xs text-muted hover:underline" disabled={busy} onclick={() => { stopQR(); editCredentials = true }}>{t('tg.keys_change')}</button>{/if}
    </div>
  {:else if status.connected}
    <!-- connected: check the account, then the expenses chat -->
    <div class="mt-5 flex items-center gap-3 rounded-xl border border-line p-4">
      <CircleCheck size={20} class="text-pos" />
      <div class="flex-1">
        <div class="text-sm font-medium">{t('tg.connected_as', status.user)}</div>
        <div class="text-xs text-muted">{status.chat ? t('tg.expenses_chat', status.chat) : t('tg.choose_chat_hint')}</div>
      </div>
      {#if !onFinish || chatStep}
        <button class="btn btn-small" disabled={busy} onclick={loadChats}><MessageCircle size={14} /> {status.chat ? t('tg.change_chat') : t('tg.choose_chat')}</button>
      {/if}
      {#if !onFinish || !chatStep}
        <button class="btn btn-danger btn-small" disabled={busy} onclick={logOut}><LogOut size={14} /> {t('tg.log_out')}</button>
      {/if}
    </div>
    {#if !onFinish || !chatStep}<p class="hint">{t('tg.verify')}</p>{/if}

    {#if (!onFinish || chatStep) && qrAvailable && !status.has_chat}
      <div class="mt-3 rounded-xl border border-line p-4">
        {#if status.channel_pending}
          <!-- an earlier creation had no sure answer: look for that channel, never create a second one blindly -->
          <p class="text-[13px] text-fg-2">{t('tg.channel_pending')}</p>
          <div class="mt-3 flex gap-2">
            <button class="btn btn-small" disabled={busy} onclick={createChannel}>{t('tg.channel_find')}</button>
            <button class="btn btn-small" disabled={busy} onclick={loadChats}><MessageCircle size={14} /> {t('tg.choose_chat')}</button>
          </div>
        {:else if confirmChannel}
          <p class="text-[13px] text-fg-2">{t('tg.channel_confirm')}</p>
          <div class="mt-3 flex gap-2">
            <button class="btn btn-primary btn-small" disabled={busy} onclick={createChannel}>
              {#if busy}<LoaderCircle size={14} class="spin" />{/if} {t('tg.channel_create')}
            </button>
            <button class="btn btn-text btn-small" disabled={busy} onclick={() => (confirmChannel = false)}>{t('common.cancel')}</button>
          </div>
        {:else}
          <p class="text-[13px] text-fg-2">{t('tg.channel_offer')}</p>
          <button class="btn btn-small mt-3" disabled={busy} onclick={() => (confirmChannel = true)}>{t('tg.channel_new')}</button>
        {/if}
      </div>
    {/if}

    {#if chats}
      <div class="mt-3 rounded-xl border border-line">
        <label class="flex items-center gap-2 border-b border-line px-3 py-2">
          <Search size={15} class="text-muted" />
          <input class="flex-1 bg-transparent text-sm outline-none" bind:value={search} placeholder={t('tg.search_chat')} />
          <button class="text-xs text-muted hover:text-fg" onclick={() => (chats = null)}>{t('common.close')}</button>
        </label>
        <div class="max-h-64 overflow-y-auto p-1">
          {#each filtered as c (c.id)}
            <button class="flex w-full items-center justify-between rounded-lg px-3 py-2 text-left text-sm hover:bg-surface-2" disabled={busy} onclick={() => choose(c)}>
              <span class="truncate">{c.name}</span><span class="text-xs text-muted">{t(chatTypes[c.type])}</span>
            </button>
          {:else}<p class="py-4 text-center text-sm text-muted">{t('tg.no_chats')}</p>{/each}
        </div>
      </div>
      <p class="hint">{t('tg.chat_advice')}</p>
    {/if}

    {#if onFinish}
      <div class="mt-4 flex justify-end gap-2">
        {#if chatStep}
          <button type="button" class="btn btn-small" disabled={busy} onclick={() => { chatStep = false; chats = null }}>{t('sc.up_back')}</button>
          <button type="button" class="btn btn-primary btn-small" disabled={busy || !status.chat} onclick={onFinish}>{t('sc.up_done')}</button>
        {:else}
          <button type="button" class="btn btn-primary btn-small" disabled={busy} onclick={() => (chatStep = true)}>{t('sc.up_next')}</button>
        {/if}
      </div>
    {/if}
  {/if}
  {#if qrAvailable}<WizardHelp {topic} />{/if}
{/if}
