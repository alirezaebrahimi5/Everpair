<script>
  // Small "Pro" pill. As a button it opens the upgrade sheet for the given feature.
  import Icon from './Icon.svelte';
  import { openPaywall } from '../lib/state.svelte.js';

  let { feature = '', label = 'پرو', button = false } = $props();
</script>

{#if button}
  <button type="button" class="pro" onclick={(e) => { e.stopPropagation(); openPaywall(feature); }}>
    <Icon name="crown-simple" size={13} weight="fill" /> {label}
  </button>
{:else}
  <span class="pro"><Icon name="crown-simple" size={13} weight="fill" /> {label}</span>
{/if}

<style>
  .pro {
    display: inline-flex; align-items: center; gap: 3px; height: 22px; padding: 0 8px; border-radius: 99px; border: 0;
    background: color-mix(in srgb, #b48a1c 16%, var(--surface)); color: #9a7414; font-size: 11px; font-weight: 800;
    white-space: nowrap; cursor: inherit; font-family: inherit;
  }
  button.pro { cursor: pointer; }
  :global([data-theme='night']) .pro { color: #e2bf62; }
</style>
