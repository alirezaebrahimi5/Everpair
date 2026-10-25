<script>
  // Floating action button. The spacer sits in the normal page flow so the last card can
  // always scroll fully above the button, without relying on :has() or page-specific padding.
  let { onclick, children } = $props();
</script>

<div class="fab-spacer" aria-hidden="true"></div>
<button class="btn fab" {onclick}>{@render children?.()}</button>

<style>
  /* Button height (56) + gap above the tab bar (18) + breathing room (28). */
  .fab-spacer { height: 102px; }
  @media (min-width: 720px) {
    .fab-spacer { height: 116px; }
  }
</style>
