<script>
  // Picks what makes her feel better on period/PMS days: grouped suggestions plus her own items.
  import Icon from './Icon.svelte';
  import { comfortGroups, comfortBy, comfortLabel, comfortIcon } from '../lib/constants.js';
  import { fa } from '../lib/format.js';

  let { value = $bindable([]), max = 24 } = $props();

  let custom = $state('');
  const customItems = $derived(value.filter((k) => !comfortBy[k]));

  function toggle(k) {
    if (value.includes(k)) value = value.filter((x) => x !== k);
    else if (value.length < max) value = [...value, k];
  }

  function addCustom(e) {
    e?.preventDefault();
    const t = custom.trim().slice(0, 30);
    if (!t || value.includes(t) || value.length >= max) return;
    value = [...value, t];
    custom = '';
  }
</script>

<div class="picker">
  {#if value.length}
    <div class="picked">
      <span class="tiny muted">انتخاب‌های تو ({fa(value.length)})</span>
      <div class="chips wrap">
        {#each value as k (k)}
          <button type="button" class="chip on" onclick={() => toggle(k)} aria-label="حذف {comfortLabel(k)}">
            <Icon name={comfortIcon(k)} size={15} /> {comfortLabel(k)} <Icon name="close" size={12} />
          </button>
        {/each}
      </div>
    </div>
  {/if}

  <form class="custom" onsubmit={addCustom}>
    <input class="input" bind:value={custom} maxlength="30" placeholder="مورد دلخواه خودت، مثلاً «چای نبات»" />
    <button class="btn soft" disabled={!custom.trim() || value.length >= max} aria-label="افزودن"><Icon name="plus" size={18} /></button>
  </form>

  {#each comfortGroups as g (g.title)}
    <div class="group">
      <span class="label">{g.title}</span>
      <div class="chips wrap">
        {#each g.items as c (c.key)}
          <button type="button" class="chip" class:on={value.includes(c.key)} onclick={() => toggle(c.key)}>
            <Icon name={c.icon} size={15} /> {c.label}
          </button>
        {/each}
      </div>
    </div>
  {/each}

  {#if customItems.length}
    <div class="group">
      <span class="label">موارد خودت</span>
      <div class="chips wrap">
        {#each customItems as k (k)}
          <button type="button" class="chip on" onclick={() => toggle(k)}><Icon name="heart" size={15} /> {k}</button>
        {/each}
      </div>
    </div>
  {/if}
</div>

<style>
  .picker { display: flex; flex-direction: column; gap: 14px; }
  .picked { display: flex; flex-direction: column; gap: 6px; padding: 12px; border-radius: 16px; background: var(--surface-2); }
  .custom { display: flex; gap: 8px; }
  .custom .input { flex: 1; width: auto; min-width: 0; min-height: 44px; padding-block: 8px; }
  .group { display: flex; flex-direction: column; gap: 6px; }
  .chip { height: 34px; font-size: 13px; }
</style>
