<script>
  import Icon from './Icon.svelte';
  import { hasIcon } from '../lib/icons.js';

  let { user, size = 40, ring = false } = $props();
  const icon = $derived(user?.avatar && hasIcon(user.avatar) ? user.avatar : null);
  const initial = $derived(user?.name?.trim()?.[0] ?? '؟');
</script>

<span class="av" class:ring style:width="{size}px" style:height="{size}px" style:font-size="{size * 0.42}px">
  {#if icon}<Icon name={icon} size={Math.round(size * 0.56)} />{:else}{initial}{/if}
</span>

<style>
  .av {
    flex: none; display: inline-grid; place-items: center; border-radius: 50%;
    background: var(--brand-soft); color: var(--brand); font-weight: 800; line-height: 1;
  }
  .ring { box-shadow: 0 0 0 3px var(--surface); }
</style>
