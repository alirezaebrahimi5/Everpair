<script>
  // Free-plan usage like "۹ از ۳۰"; tapping it opens the upgrade sheet. Hidden for Pro.
  import Icon from './Icon.svelte';
  import { query, isPro, openPaywall } from '../lib/state.svelte.js';
  import { fa } from '../lib/format.js';

  let { kind, label } = $props(); // kind: interests | memories | open_plans
  const billing = query('/billing');
  const used = $derived(billing.data?.usage?.[kind] ?? 0);
  const limit = $derived(billing.data?.limits?.[kind] ?? 0);
  const near = $derived(limit && used >= limit * 0.8);
</script>

{#if !isPro() && limit}
  <button class="meter" class:near onclick={() => openPaywall(kind === 'open_plans' ? 'plans' : kind)}>
    <Icon name="crown-simple" size={13} weight="fill" />
    {fa(Math.min(used, limit))} از {fa(limit)} {label}
  </button>
{/if}

<style>
  .meter {
    display: inline-flex; align-items: center; gap: 4px; height: 26px; padding: 0 10px; border-radius: 99px; border: 0;
    background: var(--surface-2); color: var(--ink-2); font-size: 11.5px; font-weight: 700; cursor: pointer; font-family: inherit;
  }
  .meter :global(svg) { color: #b48a1c; }
  .near { background: color-mix(in srgb, #b48a1c 16%, var(--surface)); color: #9a7414; }
</style>
