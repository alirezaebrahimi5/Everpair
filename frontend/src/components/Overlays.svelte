<script>
  // Global toasts + confirm dialog.
  import { toasts, dismissToast, dialog, closeDialog } from '../lib/state.svelte.js';
  import Icon from './Icon.svelte';
</script>

<div class="toasts" aria-live="polite">
  {#each toasts as t (t.id)}
    <div class="toast {t.type}">
      {#if t.type === 'success'}<Icon name="check" size={18} />{/if}
      <span class="grow">{t.message}</span>
      {#if t.action}
        <button onclick={() => { t.action.run(); dismissToast(t.id); }}>{t.action.label}</button>
      {/if}
    </div>
  {/each}
</div>

{#if dialog.open}
  <div class="backdrop" role="presentation" onclick={() => closeDialog(false)}></div>
  <div class="dialog" role="alertdialog" aria-modal="true" aria-labelledby="dlg-title">
    <h2 id="dlg-title">{dialog.title}</h2>
    {#if dialog.body}<p class="ink-2">{dialog.body}</p>{/if}
    <div class="row">
      <button class="btn line grow" onclick={() => closeDialog(false)}>انصراف</button>
      <!-- svelte-ignore a11y_autofocus -->
      <button class="btn grow" class:danger={dialog.danger} onclick={() => closeDialog(true)} autofocus>{dialog.confirm}</button>
    </div>
  </div>
{/if}

<style>
  .toasts {
    position: fixed; z-index: 90; inset-inline: 0; top: calc(12px + var(--safe-t));
    display: flex; flex-direction: column; align-items: center; gap: 8px; pointer-events: none; padding: 0 16px;
  }
  .toast {
    pointer-events: auto; display: flex; align-items: center; gap: 10px;
    max-width: 480px; width: 100%; padding: 12px 16px; border-radius: 16px;
    background: var(--ink); color: var(--bg); font-size: 14px; font-weight: 600;
    box-shadow: var(--shadow-l); animation: drop .3s var(--ease);
  }
  .toast.error { background: var(--bad); color: #fff; }
  .toast.success :global(svg) { color: #9fd8ae; }
  .toast button { border: 0; background: transparent; color: inherit; font-weight: 800; text-decoration: underline; cursor: pointer; }
  @keyframes drop { from { opacity: 0; transform: translateY(-12px); } }
  .backdrop { position: fixed; inset: 0; z-index: 80; background: rgb(30 20 18 / .4); backdrop-filter: blur(3px); }
  .dialog {
    position: fixed; z-index: 81; top: 50%; left: 50%; transform: translate(-50%, -50%);
    width: min(400px, calc(100vw - 40px)); background: var(--surface); border-radius: var(--radius-l);
    padding: 22px; display: flex; flex-direction: column; gap: 12px; box-shadow: var(--shadow-l);
    animation: pop .2s var(--ease);
  }
  .dialog .row { margin-top: 8px; }
  .btn.danger { background: var(--bad); color: #fff; }
  @keyframes pop { from { opacity: 0; transform: translate(-50%, -46%) scale(.96); } }
</style>
