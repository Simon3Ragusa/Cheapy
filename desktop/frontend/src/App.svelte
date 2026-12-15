<script lang="ts">
  import { onMount } from 'svelte'
  import { CircleAlert, RotateCcw } from '@lucide/svelte'
  import { listen, checkUpdate, inApp, info, prepare, setLanguage, type Info } from './lib/api'
  import { app, applyTheme, reload, ui, watchDeviceTheme, type Page } from './lib/state.svelte'
  import { i18n, systemLang, t, type Lang } from './lib/i18n.svelte'
  import Sidebar from './lib/components/Sidebar.svelte'
  import Toasts from './lib/components/Toasts.svelte'
  import Overview from './pages/Overview.svelte'
  import Analysis from './pages/Analysis.svelte'
  import Forecast from './pages/Forecast.svelte'
  import Budget from './pages/Budget.svelte'
  import Review from './pages/Review.svelte'
  import Settings from './pages/Settings.svelte'
  import Wizard from './pages/Wizard.svelte'
  import TransactionDialog from './dialogs/TransactionDialog.svelte'
  import ExportDialog from './dialogs/ExportDialog.svelte'
  import ReviewDialog from './dialogs/ReviewDialog.svelte'
  import BudgetDialog from './dialogs/BudgetDialog.svelte'
  import BankDialog from './dialogs/BankDialog.svelte'
  import UpdateDialog from './dialogs/UpdateDialog.svelte'
  import AccountDialog from './dialogs/AccountDialog.svelte'

  import GuideDialog from './dialogs/GuideDialog.svelte'
  import { highlightsFor } from './lib/guide'

  function closeNews() {
    localStorage.setItem('cheapy.whats-new.' + app.version, 'seen')
    ui.dialog = null
  }

  let ready = $state(false)
  let bank = $state(false)

  onMount(watchDeviceTheme)
  onMount(async () => {
    applyTheme()
    await prepare()
    // the first call to the backend can get lost while the connection opens: short wait and new attempt
    const within = <T,>(p: Promise<T>, ms: number) =>
      Promise.race([p, new Promise<never>((_, no) => setTimeout(() => no(new Error('timeout')), ms))])
    let inf: Info | null = null
    for (let i = 0; i < 4; i++) {
      try { inf = await within(info(), 2500); break } catch { /* again; when in doubt start normally */ }
    }
    // language: the saved one; a new installation follows the system; an existing one without it stays Italian
    const saved = inf?.language === 'it' || inf?.language === 'en' ? inf.language as Lang : null
    const lang: Lang = saved ?? (inf?.first_run ? systemLang() : 'it')
    i18n.lang = lang
    document.documentElement.lang = lang
    if (!saved && inf && inApp()) await setLanguage(lang).catch(() => {})

    const p = new URLSearchParams(location.search)   // ?page=..&month=..&theme=dark&lang=en (for the previews)
    await reload(p.get('month') ?? undefined)
    ui.firstRun = inf?.first_run ?? false   // after the data: the first setup starts from the default categories
    app.version = inf?.version ?? ''
    if (inApp() && inf && app.data && highlightsFor(app.version)) {
      const key = 'cheapy.whats-new.' + app.version
      if (inf.first_run) localStorage.setItem(key, 'seen')
      else if (!localStorage.getItem(key)) ui.dialog = { kind: 'whats-new' }
    }
    bank = inf?.bank ?? false
    if (p.get('page')) ui.page = p.get('page') as Page
    if (p.get('theme')) { ui.dark = p.get('theme') === 'dark'; applyTheme() }
    ready = true

    listen('automations', (e) => (app.automations = e))
    // is there a new version? (silently: without internet nothing happens)
    if (inApp()) checkUpdate().then((a) => (app.update = a)).catch(() => {})
    // the statements can change outside the app (Excel): when the window is focused again they are read again
    let last = Date.now()
    addEventListener('focus', () => {
      if (Date.now() - last > 3000 && !ui.dialog) { last = Date.now(); reload() }
    })
  })

  const alreadyOpen = $derived(/già aperto|already open/i.test(app.error))
</script>

{#if ui.firstRun}
  <Wizard />
{:else}
  <div class="flex h-full">
    <Sidebar {bank} />
    <main class="min-w-0 flex-1 overflow-y-auto">
      {#if app.data && ui.month && app.data.months[ui.month]}
        {#if ui.page === 'overview'}<Overview />
        {:else if ui.page === 'analysis'}<Analysis />
        {:else if ui.page === 'forecast'}<Forecast />
        {:else if ui.page === 'budget'}<Budget />
        {:else if ui.page === 'review'}<Review />
        {:else}<Settings />{/if}
      {:else if ready && app.error}
        <div class="flex h-full flex-col items-center justify-center gap-3 p-10 text-center">
          <CircleAlert size={30} class="text-neg" />
          <p class="font-medium">{alreadyOpen ? t('app.already_open') : t('app.cannot_read')}</p>
          <p class="max-w-md text-sm text-muted">{app.error}</p>
          <button class="btn mt-2" onclick={() => reload()}><RotateCcw size={15} /> {t('ex.retry')}</button>
        </div>
      {/if}
    </main>
  </div>
{/if}

{#if ui.dialog}
  {#key ui.dialog}
    {#if ui.dialog.kind === 'transaction'}<TransactionDialog tx={ui.dialog.tx} month={ui.dialog.month} />
    {:else if ui.dialog.kind === 'export'}<ExportDialog fromStart={ui.dialog.fromStart} />
    {:else if ui.dialog.kind === 'review'}<ReviewDialog />
    {:else if ui.dialog.kind === 'budget'}<BudgetDialog />
    {:else if ui.dialog.kind === 'bank'}<BankDialog />
    {:else if ui.dialog.kind === 'update'}<UpdateDialog />
    {:else if ui.dialog.kind === 'tour'}<GuideDialog kind="tour" version={app.version} onclose={() => (ui.dialog = null)} />
    {:else if ui.dialog.kind === 'whats-new'}<GuideDialog kind="whats-new" version={app.version} onclose={closeNews} />
    {:else if ui.dialog.kind === 'account'}<AccountDialog id={ui.dialog.id} />{/if}
  {/key}
{/if}

<Toasts />
