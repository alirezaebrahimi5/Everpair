<script>
  // Small filled hearts showing a 1–3 priority.
  import Icon from './Icon.svelte';

  let { value = 1, max = 3, size = 13 } = $props();
</script>

<span class="pips" aria-label="اولویت {value} از {max}">
  {#each Array(max) as _, i}<Icon name="heart" {size} weight={i < value ? 'fill' : 'duotone'} class={i < value ? 'on' : 'off'} />{/each}
</span>

<style>
  .pips { display: inline-flex; gap: 1px; color: var(--accent); }
  .pips :global(.off) { color: var(--line); }
</style>
