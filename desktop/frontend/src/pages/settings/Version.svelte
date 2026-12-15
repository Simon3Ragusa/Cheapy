<script lang="ts">
  import { onMount } from 'svelte'
  import { FlaskConical, LoaderCircle } from '@lucide/svelte'
  import { checkUpdate, inApp, info, setBetaUpdates } from '../../lib/api'
  import { app, notify, ui } from '../../lib/state.svelte'
  import { t } from '../../lib/i18n.svelte'

  let version = $state('')
  let busy = $state(false)
  let beta = $state(false)
  // hidden option (like Android's developer options): 7 taps on the version show it
  const TAPS = 7
  let taps = $state(0)
  let unlocked = $state(false)
  onMount(async () => {
    try { const i = await info(); version = i.version; beta = i.beta_updates; unlocked = beta } catch { /* nothing */ }
  })

  function tap() {
    if (unlocked) return
    taps++
    if (taps >= TAPS) { unlocked = true; notify(t('beta.unlocked')) }
    else if (taps >= 4) notify(t('beta.taps_left', TAPS - taps))
  }

  async function toggle() {
    const on = !beta
    try { await setBetaUpdates(on); beta = on; notify(t(on ? 'beta.on' : 'beta.off')) }
    catch (e) { notify((e as Error).message, 'error') }
  }

  async function check() {
    busy = true
    try {
      app.update = await checkUpdate()
      if (app.update.available) ui.dialog = { kind: 'update' }
      else notify(app.update.supported ? t('ver.latest') : t('ver.published', app.update.latest))
    } catch (e) { notify((e as Error).message, 'error') }
    busy = false
  }
</script>

<div class="mt-6 rounded-xl border border-line px-4 py-3">
  <div class="flex items-center justify-between">
    <div>
      <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
      <div class="text-sm select-none" onclick={tap}>Cheapy {version}</div>
      <div class="hint">{t('ver.hint')}</div>
    </div>
    <button class="btn btn-small" disabled={!inApp() || busy} onclick={check}>
      {#if busy}<LoaderCircle size={14} class="spin" />{/if} {t('ver.check')}
    </button>
  </div>
  {#if unlocked}
    <div class="mt-3 border-t border-line pt-3">
      <label class="flex items-center justify-between gap-4 text-sm">
        <span class="flex items-center gap-2"><FlaskConical size={15} /> {t('beta.title')}</span>
        <input type="checkbox" checked={beta} onchange={toggle} />
      </label>
      <p class="hint">{t('beta.hint')}</p>
    </div>
  {/if}
</div>
