<script>
  // Create or edit a date plan. Opened from suggestions (prefilled) or from scratch.
  import Icon from './Icon.svelte';
  import Sheet from './Sheet.svelte';
  import DateField from './DateField.svelte';
  import { api } from '../lib/api.js';
  import { session, toast, toastError, invalidate } from '../lib/state.svelte.js';
  import { budgets } from '../lib/constants.js';

  let { open = $bindable(false), idea = null, plan = null, secretDefault = false, onsaved } = $props();

  let title = $state('');
  let scheduled_on = $state('');
  let budget = $state(1);
  let setting = $state('out');
  let secret = $state(false);
  let notes = $state('');
  let busy = $state(false);

  // Reset the form each time the sheet opens.
  $effect(() => {
    if (!open) return;
    const src = plan ?? idea ?? {};
    title = src.title ?? '';
    scheduled_on = plan?.scheduled_on ?? '';
    budget = src.budget ?? 1;
    setting = src.setting ?? 'out';
    secret = plan?.secret ?? secretDefault;
    notes = plan?.notes ?? (idea?.desc || '');
  });

  async function save() {
    busy = true;
    try {
      const body = { title, scheduled_on, budget, setting, secret, notes };
      if (idea && !plan) body.idea_id = idea.id;
      const saved = plan ? await api.patch(`/plans/${plan.id}`, body) : await api.post('/plans', body);
      invalidate('/plans', '/suggest', '/billing');
      toast(plan ? 'برنامه به‌روز شد' : secret ? 'سورپرایز ثبت شد' : 'به برنامه‌ها اضافه شد', { type: 'success' });
      open = false;
      onsaved?.(saved);
    } catch (e) {
      toastError(e);
    } finally {
      busy = false;
    }
  }
</script>

<Sheet bind:open title={plan ? 'ویرایش برنامه' : 'برنامه‌ریزی دیت'}>
  <div class="stack">
    <label class="field">
      <span>چه کار کنیم؟</span>
      <input class="input" bind:value={title} placeholder="مثلاً شام در کافه جدید" maxlength="120" />
    </label>
    <DateField bind:value={scheduled_on} label="کی؟" optional past={1} future={2}
      quick={[{ label: 'امروز', days: 0 }, { label: 'فردا', days: 1 }, { label: 'هفته بعد', days: 7 }]} />
    <div class="field">
      <span>بودجه</span>
      <div class="segmented">
        {#each budgets as b}<button type="button" class:on={budget === b.v} onclick={() => (budget = b.v)}>{b.label}</button>{/each}
      </div>
    </div>
    <div class="field">
      <span>کجا؟</span>
      <div class="segmented">
        <button type="button" class:on={setting === 'home'} onclick={() => (setting = 'home')}><Icon name="house-line" size={16} /> خانه</button>
        <button type="button" class:on={setting === 'out'} onclick={() => (setting = 'out')}><Icon name="buildings" size={16} /> بیرون</button>
      </div>
    </div>
    {#if session.partner && (!plan || plan.created_by === session.me.id)}
      <label class="switch-row card tinted">
        <span class="grow">
          <b class="row" style="gap:6px"><Icon name="gift" size={18} /> سورپرایز باشد</b><br />
          <span class="muted small">{session.partner.name} فقط می‌بیند که سورپرایزی در راه است، نه جزئیاتش.</span>
        </span>
        <span class="switch"><input type="checkbox" bind:checked={secret} /><i></i></span>
      </label>
    {/if}
    <label class="field">
      <span>یادداشت</span>
      <textarea class="textarea" bind:value={notes} placeholder="هرچه لازم است یادت بماند…" maxlength="2000"></textarea>
    </label>
  </div>
  {#snippet footer()}
    <button class="btn" disabled={busy || !title.trim()} onclick={save}>{busy ? 'در حال ذخیره…' : 'ذخیره برنامه'}</button>
  {/snippet}
</Sheet>
