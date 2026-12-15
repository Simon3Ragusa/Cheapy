<script lang="ts">
  import { CircleHelp } from '@lucide/svelte'
  import { help, words } from '../guide'
  import { t } from '../i18n.svelte'
  let { topic }: { topic: keyof typeof help } = $props()
</script>

{#key topic}
  <details class="mt-4 rounded-lg border border-line px-3 py-2 text-sm">
    <summary class="cursor-pointer font-medium text-fg-2">
      <CircleHelp class="mr-1 inline-block align-text-bottom" size={15} />{t('guide.help')}
    </summary>
    <ul class="mt-2 list-disc space-y-2 pl-5 text-[13px] leading-relaxed text-fg-2">
      {#each help[topic] as item}<li>{words(item)}</li>{/each}
    </ul>
  </details>
{/key}
