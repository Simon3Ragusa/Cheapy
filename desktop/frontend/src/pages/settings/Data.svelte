<script lang="ts">
  import { onMount } from 'svelte'
  import { FolderOpen, ShieldAlert } from '@lucide/svelte'
  import { openDataDir, openStatementsDir, info, mode, saveSettings, chooseStatementsDir, type Info } from '../../lib/api'
  import { settingsIn } from '../../lib/settings'
  import { app, notify, run } from '../../lib/state.svelte'
  import { t } from '../../lib/i18n.svelte'

  let inf = $state<Info | null>(null)
  onMount(async () => { inf = await info() })

  async function open(f: () => Promise<void>) {
    try { await f() } catch (e) { notify((e as Error).message, 'error') }
  }

  // in the browser there is no window to choose a folder: the path is typed
  let typing = $state(false)
  let path = $state('')

  async function change() {
    if (mode() === 'web') { path = inf?.statements_dir ?? ''; typing = true; return }
    let chosen = ''
    try { chosen = await chooseStatementsDir() } catch (e) { notify((e as Error).message, 'error'); return }
    await set(chosen)
  }

  async function set(dir: string) {
    dir = dir.trim()
    if (!dir) return
    const r = await run(() => saveSettings(settingsIn(app.data!.settings, { output_dir: dir })), () => t('data.changed'))
    if (r.ok) { inf = await info(); typing = false }
  }
</script>

<h2 class="text-[15px] font-semibold">{t('st.data')}</h2>
<p class="mt-0.5 text-[13px] text-muted">{t('data.subtitle')}</p>

<div class="mt-5 flex flex-col gap-3">
  <div class="rounded-xl border border-line p-4">
    <div class="flex items-center justify-between gap-4">
      <div class="min-w-0">
        <div class="text-sm font-medium">{t('data.statements')}</div>
        <div class="truncate font-mono text-xs text-muted" title={inf?.statements_dir}>{inf?.statements_dir ?? '…'}</div>
      </div>
      <div class="flex shrink-0 gap-2">
        <button class="btn btn-small" onclick={() => open(openStatementsDir)}><FolderOpen size={14} /> {t('data.open')}</button>
        <button class="btn btn-small" onclick={change}>{t('data.change')}</button>
      </div>
    </div>
    {#if typing}
      <form class="mt-3 flex gap-2" onsubmit={(e) => { e.preventDefault(); set(path) }}>
        <input class="field flex-1 font-mono text-[13px]" bind:value={path} placeholder={t('data.path_example')} />
        <button type="button" class="btn btn-text" onclick={() => (typing = false)}>{t('common.cancel')}</button>
        <button class="btn btn-primary" disabled={!path.trim()}>{t('common.save')}</button>
      </form>
    {/if}
    <p class="hint">{t('data.statements_hint')}</p>
  </div>

  <div class="rounded-xl border border-line p-4">
    <div class="flex items-center justify-between gap-4">
      <div class="min-w-0">
        <div class="text-sm font-medium">{t('data.app_data')}</div>
        <div class="truncate font-mono text-xs text-muted" title={inf?.data_dir}>{inf?.data_dir ?? '…'}</div>
      </div>
      <button class="btn btn-small shrink-0" onclick={() => open(openDataDir)}><FolderOpen size={14} /> {t('data.open')}</button>
    </div>
    <p class="hint">{t('data.backup_hint')}</p>
    <p class="mt-2 flex items-start gap-1.5 text-xs text-warn"><ShieldAlert size={14} class="mt-px shrink-0" /> {t('data.secret_hint')}</p>
  </div>

  {#if inf}<p class="text-xs text-muted">Cheapy {inf.version}</p>{/if}
</div>
