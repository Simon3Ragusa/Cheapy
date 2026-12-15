<script lang="ts">
  // iPhone widget: step-by-step guide shared by Settings → Telegram and the setup wizard. The desktop only
  // ever sees the bot's public @username; the token goes from BotFather straight into the shortcut on the iPhone.
  import { onMount } from 'svelte'
  import { Check, Copy, LoaderCircle, Monitor, Send, ShieldAlert, Smartphone, Unlink } from '@lucide/svelte'
  import { openLink, mode, shortcut, configureShortcut, disconnectShortcut, iPhoneProfile, sendShortcutCode, type Shortcut } from '../../lib/api'
  import WizardHelp from '../../lib/components/WizardHelp.svelte'
  import { t, type Key } from '../../lib/i18n.svelte'
  import { ClipboardSetText } from '../../../wailsjs/runtime/runtime'

  // The user finishes the setup guide explicitly after the test on the iPhone.
  let { chat, usableChat, ready = $bindable(false), onFinish }: { chat: string; usableChat: boolean; ready?: boolean; onFinish?: () => void } = $props()

  let sc = $state<Shortcut | null>(null)
  let setupStep = $state(1)
  let setupFinished = $state(false)
  $effect(() => { ready = setupFinished })
  let username = $state('')
  let changeBot = $state(false)
  let busy = $state(false) // one action at a time: a second tap does nothing
  let error = $state('')
  let warnings = $state<string[]>([])
  let testName = $state('Cheapy')
  let confirmedName = $state('')
  let confirmation = $state('')
  const testConfirmed = $derived(!!confirmedName && confirmedName === testName.trim())
  const setupTopics = ['bot', 'add', 'send', 'download', 'install', 'test', 'widget'] as const
  const updateTopics = ['send', 'download', 'install', 'test', 'widget'] as const

  // update of an existing shortcut: the step reached, kept so "Later" resumes there (null = not updating)
  const UPDATE_KEY = 'cheapy.iphone-update'
  const saved = localStorage.getItem(UPDATE_KEY)
  let update = $state<number | null>(saved === null ? null : Math.min(Math.max(+saved || 0, 0), 4))
  let updateOpen = $state(false)
  const goUpdate = (n: number) => { confirmation = ''; update = n; updateOpen = true; localStorage.setItem(UPDATE_KEY, String(n)) }
  const endUpdate = () => { confirmedName = ''; update = null; updateOpen = false; localStorage.removeItem(UPDATE_KEY) }
  const finishUpdate = () => { endUpdate(); onFinish?.() }
  const updateSteps: [boolean, Key, Key][] = [ // on the iPhone?, title, how
    [false, 'sc.up1_title', 'sc.up1_how'], [true, 'sc.up2_title', 'sc.up2_how'], [true, 'sc.up3_title', 'sc.up3_how'],
    [true, 'sc.up4_title', 'sc.up4_how'], [true, 'sc.up5_title', 'sc.up5_how'],
  ]

  onMount(async () => {
    try {
      sc = await shortcut()
      if (sc.configured) {
        setupStep = 3
        if (onFinish && usableChat) goUpdate(sc?.stale ? 0 : (update ?? 0))
      }
    } catch (e) { error = (e as Error).message }
  })

  async function action(f: () => Promise<void>) {
    if (busy) return
    busy = true
    error = ''; confirmation = ''
    try { await f() } catch (e) { error = (e as Error).message }
    busy = false
  }
  const addBot = () => action(async () => {
    sc = await configureShortcut(username)
    username = ''; changeBot = false
    setupStep = 3
    confirmation = t('sc.bot_added', sc.bot, chat)
  })
  const sendCode = () => action(async () => {
    warnings = (await sendShortcutCode()).warnings ?? []
    sc = await shortcut()
    confirmation = t('sc.code_sent')
  })
  const copyCode = () => action(async () => {
    const p = await iPhoneProfile()
    warnings = p.warnings ?? []
    if (!await ClipboardSetText(p.code)) throw new Error(t('sc.copy_error'))
    sc = await shortcut()
    confirmation = t('sc.code_copied')
  })
  const copyDownload = () => action(async () => {
    if (!await ClipboardSetText(sc!.download)) throw new Error(t('sc.copy_error'))
    confirmation = t('sc.download_copied')
  })
  const copyTestLink = () => action(async () => {
    const name = encodeURIComponent(testName.trim())
    if (!await ClipboardSetText(`shortcuts://run-shortcut?name=${name}&input=text&text=cheapy.test`)) {
      throw new Error(t('sc.copy_error'))
    }
    confirmation = t('guide.test_link_copied')
  })
  const forget = () => action(async () => { await disconnectShortcut(); sc = await shortcut(); setupStep = 1; setupFinished = false; endUpdate() })
</script>

{#snippet downloadStep()}
  <div class="mt-2 rounded-lg border border-line bg-surface-2 p-3 text-[13px]">
    <p class="font-semibold">{t('sc.download_required')}</p>
    <p class="mt-1 text-fg-2">{t('sc.download_where')}</p>
    {#if sc?.download}<button type="button" class="btn btn-small mt-2" disabled={busy} onclick={copyDownload}>{t('sc.download_link')}</button>{/if}
  </div>
{/snippet}

{#snippet testStep()}
  <div class="mt-2 flex flex-wrap items-end gap-2">
    <label class="text-xs text-fg-2">
      {t('sc.test_name')}
      <input class="field mt-1" bind:value={testName} />
    </label>
    <button type="button" class="btn btn-small" disabled={busy || !testName.trim()} onclick={copyTestLink}>
      <Copy size={14} /> {t('sc.copy_test_link')}
    </button>
  </div>
  <p class="mt-1 text-xs text-muted">{t('sc.test_link_how')}</p>
  <label class="mt-3 flex items-center gap-2 text-[13px] text-fg-2">
    <input type="checkbox" class="accent-[var(--accent)]" checked={testConfirmed} disabled={!testName.trim()}
      onchange={(e) => (confirmedName = e.currentTarget.checked ? testName.trim() : '')} />
    {t('guide.test_confirm')}
  </label>
{/snippet}

{#snippet progress(current: number, total: number)}
  <p class="mt-3 text-xs font-medium text-muted">{t('sc.step_progress', current, total)}</p>
  <div class="mt-2 flex gap-1.5" aria-hidden="true">
    {#each Array.from({ length: total }, (_, i) => i + 1) as n}
      <span class="h-1 flex-1 rounded-full {n <= current ? 'bg-accent' : 'bg-line'}"></span>
    {/each}
  </div>
{/snippet}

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
  {:else if updateOpen && update !== null && sc.configured && !changeBot}
    <!-- update of a shortcut already on the iPhone: same chat and bot, nothing changes on this computer -->
    {@const step = update}
    <div class="mt-4 rounded-lg border border-line p-3">
      <div class="text-sm font-medium">{t('sc.up_title')}</div>
      <p class="mt-1 text-[13px] text-fg-2">{t('sc.up_same', chat, sc.bot)}</p>
      <p class="mt-1 text-xs text-muted">{t('sc.up_old_ok')}</p>
      {#if step === 0}
        <button type="button" class="btn btn-text btn-small mt-1" disabled={busy}
          onclick={() => { updateOpen = false; setupStep = 2; changeBot = true }}>{t('sc.change_bot')}</button>
      {/if}
      {@render progress(step + 1, updateSteps.length)}
      <ol class="mt-3 space-y-3">
        {#each updateSteps as [phone, title, how], i}
          {#if i === step}<li>
            {@render stepTitle(i + 1, i < step, t(title))}
            {#if i === step}
              <div class="pl-7">
                <p class="mt-1.5 text-[13px] text-fg-2">{@render where(phone, phone ? 'sc.on_iphone' : 'sc.on_computer')} {t(how)}</p>
                {#if i === 0}
                  {#if sc.outdated || sc.stale}<p class="mt-1.5 rounded-lg bg-warn-soft px-3 py-2 text-[13px] text-warn">{t(sc.outdated ? 'sc.up_outdated' : 'sc.stale')}</p>{/if}
                  <div class="mt-2 flex flex-wrap gap-2">
                    <button class="btn btn-primary btn-small" disabled={busy} onclick={sendCode}>
                      {#if busy}<LoaderCircle size={14} class="spin" />{:else}<Send size={14} />{/if} {t('sc.send_saved')}
                    </button>
                    <button class="btn btn-text btn-small" disabled={busy} onclick={copyCode}><Copy size={14} /> {t('sc.copy_code')}</button>
                  </div>
                  <p class="mt-1 text-xs text-muted">{t('sc.s3_next')}</p>
                  {#each warnings as w}<p class="mt-1 text-xs text-warn">{w}</p>{/each}
                {:else if i === 1}
                  {@render downloadStep()}
                {:else if i === 2}
                  <p class="mt-1 text-xs text-muted">{t('sc.up3_token')}</p>
                  <p class="mt-1 flex items-start gap-1.5 text-xs text-warn"><ShieldAlert size={14} class="mt-px shrink-0" /> {t('sc.secret')}</p>
                {:else if i === 3}
                  {@render testStep()}
                  <p class="mt-1 text-xs text-muted">{t('sc.up4_errors')}</p>
                {/if}
              </div>
            {/if}
          </li>{/if}
        {/each}
      </ol>
      <WizardHelp topic={updateTopics[step]} />
      {#if step === 4}<p class="mt-3 text-sm text-pos" role="status">{t('guide.test_confirmed')}</p>{/if}
      <div class="mt-3 flex flex-wrap gap-2">
        {#if step > 0}<button class="btn btn-small" disabled={busy} onclick={() => goUpdate(step - 1)}>{t('sc.up_back')}</button>{/if}
        {#if step < updateSteps.length - 1}
          <button class="btn btn-primary btn-small" disabled={busy || (step === 0 && (!sc.sent || sc.stale)) || (step === 3 && !testConfirmed)} onclick={() => goUpdate(step + 1)}>{t('sc.up_next')}</button>
        {:else}
          <button class="btn btn-primary btn-small" disabled={busy} onclick={finishUpdate}>{t('sc.up_done')}</button>
        {/if}
        <button class="btn btn-text btn-small" disabled={busy} onclick={() => { updateOpen = false; onFinish?.() }}>{t('sc.up_later')}</button>
        <button class="btn btn-text btn-small" disabled={busy} onclick={endUpdate}>{t('common.cancel')}</button>
      </div>
    </div>
    {#if error}<p class="mt-3 text-sm text-warn" role="alert">{error}</p>{/if}
  {:else}
    {#if sc.configured && !changeBot}
      <!-- this computer knows only the code it saved, never which copy is installed on the iPhone -->
      <div class="mt-4 rounded-lg px-3 py-2 text-[13px] {sc.sent && (sc.outdated || sc.stale) ? 'bg-warn-soft text-warn' : 'bg-surface-2 text-fg-2'}">
        <p>{t(!sc.sent ? 'sc.up_none' : sc.outdated ? 'sc.up_outdated' : sc.stale ? 'sc.stale' : 'sc.up_unknown')}</p>
        <button class="btn btn-small mt-2" disabled={busy} onclick={() => goUpdate(sc?.stale ? 0 : (update ?? 0))}>{t(update === null ? 'sc.up_title' : 'sc.up_resume')}</button>
      </div>
    {/if}
    {@render progress(setupStep, 7)}
    <ol class="mt-2">
      <!-- 1. the bot, created by the user with BotFather (an older version may have saved one already) -->
      <li hidden={setupStep !== 1}>
        {@render stepTitle(1, sc.configured || sc.legacy, t('sc.s1_title'))}
        {#if sc.legacy}<p class="mt-1.5 ml-7 rounded-lg bg-warn-soft px-3 py-2 text-[13px] text-warn">{t('sc.legacy')}</p>{:else}
        <p class="mt-1.5 pl-7 text-[13px] text-fg-2">
          {@render where(true, 'sc.on_any')}
          {t('sc.s1_a')} <button type="button" class="font-medium text-accent hover:underline" onclick={() => openLink('https://t.me/BotFather')}>@BotFather</button>
          {t('sc.s1_b')} <span class="font-mono">/newbot</span>{t('sc.s1_c')}
        </p>
        <p class="mt-1 pl-7 text-xs text-muted">{t('sc.s1_next')}</p>
        <p class="mt-1 flex items-start gap-1.5 pl-7 text-xs text-warn"><ShieldAlert size={14} class="mt-px shrink-0" /> {t('sc.s1_no_token')}</p>
        {/if}
      </li>

      <!-- 2. the bot added to the expenses chat by its public username -->
      <li hidden={setupStep !== 2}>
        {@render stepTitle(2, sc.configured && !changeBot, t('sc.s2_title', chat))}
        <div class="pl-7">
          {#if sc.configured && !changeBot}
            <p class="mt-1.5 text-[13px] text-fg-2">{t('sc.s2_done', sc.bot, chat)}</p>
            <div class="mt-2 flex gap-2">
              <button class="btn btn-small" disabled={busy} onclick={() => { changeBot = true; updateOpen = false }}>{t('sc.change_bot')}</button>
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
        <li hidden={setupStep !== 3}>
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
        <li hidden={setupStep !== 4}>
          {@render stepTitle(4, false, t('sc.s4_title'))}
          <p class="mt-1.5 pl-7 text-[13px] text-fg-2">{@render where(true, 'sc.on_iphone')} {t('sc.s4_how')}</p>
          <div class="pl-7">{@render downloadStep()}</div>
        </li>
        <li hidden={setupStep !== 5}>
          {@render stepTitle(5, false, t('sc.s5_title'))}
          <p class="mt-1.5 pl-7 text-[13px] text-fg-2">{@render where(true, 'sc.on_iphone')} {t('sc.s5_how')}</p>
          <p class="mt-1 pl-7 text-xs text-muted">{t('sc.s5_check')}</p>
          <p class="mt-1 flex items-start gap-1.5 pl-7 text-xs text-warn"><ShieldAlert size={14} class="mt-px shrink-0" /> {t('sc.secret')}</p>
        </li>
        <li hidden={setupStep !== 6}>
          {@render stepTitle(6, false, t('sc.s6_title'))}
          <p class="mt-1.5 pl-7 text-[13px] text-fg-2">{@render where(true, 'sc.on_iphone')} {t('sc.s6_how')}</p>
          <div class="pl-7">{@render testStep()}</div>
          <p class="mt-1 pl-7 text-xs text-muted">{t('sc.s6_errors')}</p>
        </li>
        <li hidden={setupStep !== 7}>
          {@render stepTitle(7, false, t('sc.s7_title'))}
          <p class="mt-1.5 pl-7 text-[13px] text-fg-2">{@render where(true, 'sc.on_iphone')} {t('sc.s7_how')}</p>
        </li>
      {/if}
    </ol>
    <WizardHelp topic={setupTopics[setupStep - 1]} />
    {#if setupStep === 7}<p class="mt-3 text-sm text-pos" role="status">{t('guide.test_confirmed')}</p>{/if}
    <div class="mt-4 flex flex-wrap gap-2">
      {#if setupStep > 1}
        <button type="button" class="btn btn-small" disabled={busy} onclick={() => { confirmation = ''; setupStep-- }}>{t('sc.up_back')}</button>
      {/if}
      {#if setupStep < 7}
        <button type="button" class="btn btn-primary btn-small" disabled={busy || (setupStep >= 2 && (!sc.configured || changeBot)) || (setupStep === 3 && (!sc.sent || sc.stale)) || (setupStep === 6 && !testConfirmed)} onclick={() => { confirmation = ''; setupStep++ }}>{t('sc.up_next')}</button>
      {:else}
        <button type="button" class="btn btn-primary btn-small" disabled={setupFinished} onclick={() => { setupFinished = true; onFinish?.() }}>{t('sc.up_done')}</button>
      {/if}
    </div>

    {#if error}<p class="mt-3 text-sm text-warn" role="alert">{error}</p>{/if}
    <p class="mt-4 text-xs text-muted">{t('sc.rotate')}
      <button class="text-accent hover:underline" onclick={() => openLink(sc!.guide)}>{t('sc.guide')}</button></p>
  {/if}
  {#if confirmation}<p class="mt-3 rounded-lg bg-pos-soft px-3 py-2 text-[13px] text-pos" role="status">{confirmation}</p>{/if}
</div>
