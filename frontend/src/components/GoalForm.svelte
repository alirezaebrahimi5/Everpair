<script>
  // Create or edit a shared goal, starting from a template or from scratch.
  import Sheet from './Sheet.svelte';
  import Icon from './Icon.svelte';
  import IconTile from './IconTile.svelte';
  import { api } from '../lib/api.js';
  import { toast, toastError, invalidate } from '../lib/state.svelte.js';
  import { goalTemplates, goalIcons } from '../lib/constants.js';
  import { fa } from '../lib/format.js';

  let { open = $bindable(false), goal = null, onsaved } = $props();

  let title = $state('');
  let icon = $state('plant');
  let cadence = $state('weekly');
  let target = $state(1);
  let busy = $state(false);

  $effect(() => {
    if (!open) return;
    title = goal?.title ?? '';
    icon = goal?.icon ?? 'plant';
    cadence = goal?.cadence ?? 'weekly';
    target = goal?.target ?? 1;
  });

  function useTemplate(t) {
    ({ title, icon, cadence, target } = t);
  }

  async function save() {
    busy = true;
    try {
      const body = { title, icon, cadence, target };
      const g = goal ? await api.patch(`/goals/${goal.id}`, body) : await api.post('/goals', body);
      invalidate('/goals');
      toast(goal ? 'ذخیره شد' : 'هدف تازه‌تان ساخته شد', { type: 'success' });
      open = false;
      onsaved?.(g);
    } catch (e) {
      toastError(e);
    } finally {
      busy = false;
    }
  }
</script>

<Sheet bind:open title={goal ? 'ویرایش هدف' : 'هدف مشترک تازه'}>
  <div class="stack">
    {#if !goal}
      <div class="field">
        <span>از یک ایده شروع کنید</span>
        <div class="chips wrap">
          {#each goalTemplates as t (t.title)}
            <button type="button" class="chip" class:on={title === t.title} onclick={() => useTemplate(t)}><Icon name={t.icon} size={15} /> {t.title}</button>
          {/each}
        </div>
      </div>
    {/if}
    <label class="field">
      <span>هدف شما</span>
      <input class="input" bind:value={title} maxlength="80" placeholder="مثلاً هر هفته یک غذای جدید" />
    </label>
    <div class="field">
      <span>آیکون</span>
      <div class="icons">
        {#each goalIcons as i}
          <button type="button" class="ic" class:on={icon === i} onclick={() => (icon = i)} aria-label={i}>
            <IconTile icon={i} tone={icon === i ? 'mint' : 'brand'} size={40} radius={14} />
          </button>
        {/each}
      </div>
    </div>
    <div class="field">
      <span>تکرار</span>
      <div class="segmented">
        <button type="button" class:on={cadence === 'weekly'} onclick={() => (cadence = 'weekly')}>هفتگی</button>
        <button type="button" class:on={cadence === 'daily'} onclick={() => { cadence = 'daily'; target = 1; }}>روزانه</button>
      </div>
    </div>
    {#if cadence === 'weekly'}
      <div class="field">
        <span>چند بار در هفته؟</span>
        <div class="row target">
          <button type="button" class="icon-btn sm" onclick={() => (target = Math.min(7, target + 1))} aria-label="بیشتر"><Icon name="plus" size={16} /></button>
          <b class="num">{fa(target)}</b>
          <button type="button" class="icon-btn sm" onclick={() => (target = Math.max(1, target - 1))} aria-label="کمتر">−</button>
        </div>
      </div>
    {/if}
    <p class="tiny muted">اینجا روزشماری و «زنجیره» نداریم؛ اگر یک هفته نشد، هفته بعد از نو شروع می‌کنید.</p>
  </div>
  {#snippet footer()}
    <button class="btn" disabled={busy || !title.trim()} onclick={save}>{goal ? 'ذخیره' : 'ساختن هدف'}</button>
  {/snippet}
</Sheet>

<style>
  .icons { display: grid; grid-template-columns: repeat(8, 1fr); gap: 6px; }
  .ic { border: 2px solid transparent; border-radius: 16px; background: none; padding: 0; cursor: pointer; display: grid; place-items: center; }
  .ic.on { border-color: var(--good); }
  .target { gap: 14px; }
  .target b { font-size: 20px; min-width: 24px; text-align: center; }
  .target .icon-btn { font-size: 18px; font-weight: 800; }
  @media (max-width: 420px) { .icons { grid-template-columns: repeat(6, 1fr); } }
</style>
