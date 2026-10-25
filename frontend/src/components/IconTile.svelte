<script>
  // A soft pastel tile holding a duotone icon. Replaces emoji badges across the app.
  import Icon from './Icon.svelte';

  let { icon, tone = 'brand', size = 44, radius = null, class: cls = '' } = $props();
</script>

<span
  class="tile tone-{tone} {cls}"
  style:width="{size}px"
  style:height="{size}px"
  style:border-radius="{radius ?? Math.round(size * 0.32)}px"
>
  <Icon name={icon} size={Math.round(size * 0.54)} />
</span>

<style>
  .tile { flex: none; display: inline-grid; place-items: center; background: var(--tone-bg); color: var(--tone-fg); }
</style>
