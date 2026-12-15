<script lang="ts">
  import { ArrowLeft, ArrowRight, BookOpen } from '@lucide/svelte'
  import Modal from '../lib/components/Modal.svelte'
  import { highlightsFor, tour, words } from '../lib/guide'
  import { t } from '../lib/i18n.svelte'
  let { kind, version, onclose }: { kind: 'tour' | 'whats-new'; version: string; onclose: () => void } = $props()
  let step = $state(0)
</script>

<Modal title={t(kind === 'tour' ? 'guide.tour' : 'guide.news')} subtitle={kind === 'whats-new' ? 'Cheapy ' + version : ''} width={600} {onclose}>
  {#if kind === 'tour'}
    <div class="mb-4 flex gap-1.5" aria-hidden="true">
      {#each tour as _, i}<span class="h-1 flex-1 rounded-full {i <= step ? 'bg-accent' : 'bg-line'}"></span>{/each}
    </div>
    <div class="rounded-xl border border-line p-5" aria-live="polite">
      <span class="text-xs font-medium text-muted">{t('sc.step_progress', step + 1, tour.length)}</span>
      <h3 class="mt-2 flex items-center gap-2 text-lg font-semibold"><BookOpen size={18} /> {words(tour[step][0])}</h3>
      <p class="mt-2 text-sm leading-relaxed text-fg-2">{words(tour[step][1])}</p>
    </div>
  {:else}
    <ul class="space-y-3">
      {#each highlightsFor(version) ?? [] as [title, body]}
        <li class="rounded-xl border border-line px-4 py-3">
          <h3 class="text-sm font-semibold">{words(title)}</h3>
          <p class="mt-1 text-[13px] leading-relaxed text-fg-2">{words(body)}</p>
        </li>
      {/each}
    </ul>
  {/if}
  {#snippet footer()}
    {#if kind === 'tour' && step < tour.length - 1}
      <button class="btn btn-text mr-auto" onclick={onclose}>{t('wz.skip')}</button>
      {#if step > 0}<button class="btn" onclick={() => step--}><ArrowLeft size={15} /> {t('wz.back')}</button>{/if}
      <button class="btn btn-primary" onclick={() => step++}>{t('wz.next')} <ArrowRight size={15} /></button>
    {:else}
      {#if kind === 'tour'}<button class="btn" onclick={() => step--}><ArrowLeft size={15} /> {t('wz.back')}</button>{/if}
      <button class="btn btn-primary" onclick={onclose}>{t('sc.up_done')}</button>
    {/if}
  {/snippet}
</Modal>
