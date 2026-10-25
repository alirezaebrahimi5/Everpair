<script>
  let { emoji = '✨', title, text = '', children } = $props();
</script>

<div class="empty fade-in">
  <div class="bubble">{emoji}</div>
  <h3>{title}</h3>
  {#if text}<p class="muted small">{text}</p>{/if}
  {@render children?.()}
</div>

<style>
  .empty { text-align: center; padding: 36px 20px; display: flex; flex-direction: column; align-items: center; gap: 8px; }
  .bubble {
    width: 76px; height: 76px; border-radius: 28px; display: grid; place-items: center; font-size: 36px;
    background: var(--brand-soft); margin-bottom: 6px; transform: rotate(-6deg);
  }
  p { max-width: 300px; }
  .empty :global(.btn) { margin-top: 10px; }
</style>
