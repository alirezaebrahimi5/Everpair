<script module>
  // Open sheets, oldest first. Page scroll stays locked while any sheet is open, and only
  // the top sheet reacts to Escape, so stacked sheets (e.g. the Pro sheet over a form) work.
  const openSheets = [];

  function push(id) {
    openSheets.push(id);
    document.body.style.overflow = 'hidden';
  }

  function remove(id) {
    const i = openSheets.indexOf(id);
    if (i >= 0) openSheets.splice(i, 1);
    if (!openSheets.length) document.body.style.overflow = '';
  }

  const isTop = (id) => openSheets.at(-1) === id;
</script>

<script>
  // Bottom sheet on phones, centered dialog on wide screens. Swipe down or tap outside to close.
  import Icon from './Icon.svelte';

  let { open = $bindable(false), title = '', onclose, children, footer } = $props();

  let panel = $state();
  let dragY = $state(0);
  let startY = null;

  function close() {
    open = false;
    onclose?.();
  }

  const id = Symbol('sheet');

  $effect(() => {
    if (!open) return;
    push(id);
    const onKey = (e) => e.key === 'Escape' && isTop(id) && close();
    window.addEventListener('keydown', onKey);
    queueMicrotask(() => panel?.querySelector('[autofocus], input, textarea, button:not(.close)')?.focus?.({ preventScroll: true }));
    return () => {
      remove(id);
      window.removeEventListener('keydown', onKey);
    };
  });

  function touchStart(e) {
    if (panel.querySelector('.body').scrollTop > 0) return;
    startY = e.touches[0].clientY;
  }
  function touchMove(e) {
    if (startY === null) return;
    dragY = Math.max(0, e.touches[0].clientY - startY);
  }
  function touchEnd() {
    if (dragY > 110) close();
    dragY = 0;
    startY = null;
  }
</script>

{#if open}
  <div class="backdrop" onclick={close} role="presentation"></div>
  <div
    class="sheet"
    role="dialog"
    aria-modal="true"
    aria-label={title}
    bind:this={panel}
    style:transform={dragY ? `translateY(${dragY}px)` : null}
    style:transition={dragY ? 'none' : null}
  >
    <header role="presentation" ontouchstart={touchStart} ontouchmove={touchMove} ontouchend={touchEnd}>
      <span class="handle"></span>
      <h2>{title}</h2>
      <button class="icon-btn plain sm close" onclick={close} aria-label="بستن"><Icon name="close" size={20} /></button>
    </header>
    <div class="body">{@render children?.()}</div>
    {#if footer}<footer>{@render footer()}</footer>{/if}
  </div>
{/if}

<style>
  .backdrop {
    position: fixed; inset: 0; z-index: 60;
    background: rgb(30 20 18 / .38);
    backdrop-filter: blur(3px);
    animation: fade .2s ease;
  }
  .sheet {
    position: fixed; z-index: 61; inset-inline: 0; bottom: 0;
    max-height: 92dvh; display: flex; flex-direction: column;
    background: var(--surface);
    border-radius: var(--radius-l) var(--radius-l) 0 0;
    box-shadow: var(--shadow-l);
    animation: up .32s var(--ease);
    transition: transform .25s var(--ease);
    max-width: 640px; margin: 0 auto;
  }
  header { position: relative; padding: 22px 20px 10px; display: flex; align-items: center; justify-content: space-between; touch-action: none; }
  .handle { position: absolute; top: 8px; left: 50%; width: 40px; height: 5px; border-radius: 9px; background: var(--line); transform: translateX(-50%); }
  h2 { font-size: 18px; }
  .body { overflow-y: auto; padding: 6px 20px 20px; overscroll-behavior: contain; flex: 1; scrollbar-width: thin; }
  footer { padding: 12px 20px calc(14px + var(--safe-b)); border-top: 1px solid var(--line); display: flex; gap: 10px; }
  footer :global(.btn) { flex: 1; }
  @media (min-width: 720px) {
    .sheet { bottom: auto; top: 50%; inset-inline: 0; width: min(560px, 92vw); border-radius: var(--radius-l); transform: translateY(-50%); animation: pop .25s var(--ease); max-height: 86vh; }
    .handle { display: none; }
  }
  @keyframes up { from { transform: translateY(100%); } }
  @keyframes pop { from { opacity: 0; transform: translateY(-46%) scale(.97); } }
  @keyframes fade { from { opacity: 0; } }
</style>
