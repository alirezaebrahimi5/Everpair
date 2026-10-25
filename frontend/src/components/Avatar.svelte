<script>
  let { user, size = 40, ring = false } = $props();
  const initial = $derived(user?.name?.trim()?.[0] ?? '؟');
</script>

<span class="av" class:ring style:width="{size}px" style:height="{size}px" style:font-size="{size * (user?.avatar ? 0.52 : 0.42)}px">
  {user?.avatar || initial}
</span>

<style>
  .av {
    flex: none; display: inline-grid; place-items: center; border-radius: 50%;
    background: var(--brand-soft); color: var(--brand); font-weight: 800; line-height: 1;
  }
  .ring { box-shadow: 0 0 0 3px var(--surface); }
</style>
