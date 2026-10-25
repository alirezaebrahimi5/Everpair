<script>
  import IconTile from './IconTile.svelte';

  let { icon = 'sparkle', tone = 'brand', title, text = '', children } = $props();
</script>

<div class="empty fade-in">
  <IconTile {icon} {tone} size={76} radius={28} class="bubble" />
  <h3>{title}</h3>
  {#if text}<p class="muted small">{text}</p>{/if}
  {@render children?.()}
</div>

<style>
  .empty { text-align: center; padding: 36px 20px; display: flex; flex-direction: column; align-items: center; gap: 8px; }
  .empty :global(.bubble) { transform: rotate(-6deg); margin-bottom: 6px; }
  p { max-width: 300px; }
  .empty :global(.btn) { margin-top: 10px; }
</style>
