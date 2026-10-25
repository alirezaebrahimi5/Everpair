<script>
  // Record a memory: photos first (the emotional hook), then the essentials, then your own reaction.
  import Icon from './Icon.svelte';
  import Sheet from './Sheet.svelte';
  import DateField from './DateField.svelte';
  import PhotoPicker from './PhotoPicker.svelte';
  import Hearts from './Hearts.svelte';
  import { api } from '../lib/api.js';
  import ProBadge from './ProBadge.svelte';
  import { toast, toastError, invalidate, navigate, isPro } from '../lib/state.svelte.js';
  import { kinds, againOptions } from '../lib/constants.js';
  import { todayIso } from '../lib/jalali.js';
  import { latinDigits } from '../lib/format.js';

  let { open = $bindable(false), memory = null, plan = null, onsaved } = $props();

  let title = $state('');
  let happened_on = $state('');
  let place = $state('');
  let story = $state('');
  let kind = $state('');
  let cost = $state('');
  let photos = $state([]);
  let rating = $state(0);
  let again = $state(0);
  let busy = $state(false);
  let more = $state(false);

  $effect(() => {
    if (!open) return;
    const src = memory ?? {};
    title = src.title ?? plan?.title ?? '';
    happened_on = src.happened_on ?? (plan?.scheduled_on && plan.scheduled_on <= todayIso() ? plan.scheduled_on : todayIso());
    place = src.place ?? '';
    story = src.story ?? '';
    kind = src.kind ?? plan?.kind ?? '';
    cost = src.cost ? String(src.cost) : '';
    photos = [];
    rating = 0;
    again = 0;
    more = !!memory;
  });

  async function save() {
    busy = true;
    try {
      const body = { title, happened_on, place, story, kind, cost: Number(latinDigits(cost).replace(/\D/g, '')) || 0 };
      let saved;
      if (memory) {
        saved = await api.patch(`/memories/${memory.id}`, body);
        if (photos.length) saved = await api.post(`/memories/${memory.id}/photos`, { photo_ids: photos });
      } else {
        saved = await api.post('/memories', { ...body, photo_ids: photos, plan_id: plan?.id ?? '', idea_id: plan?.idea_id ?? '' });
        if (rating) saved = await api.put(`/memories/${saved.id}/reaction`, { rating, again, note: '' });
      }
      invalidate('/memories', '/plans', '/suggest', '/billing');
      toast(memory ? 'خاطره به‌روز شد' : 'خاطره ثبت شد', { type: 'success' });
      open = false;
      onsaved?.(saved);
      if (!memory) navigate(`/memories/${saved.id}`);
    } catch (e) {
      toastError(e);
    } finally {
      busy = false;
    }
  }
</script>

<Sheet bind:open title={memory ? 'ویرایش خاطره' : 'ثبت خاطره'}>
  <div class="stack">
    <PhotoPicker bind:ids={photos} label={memory ? 'عکس بیشتر' : 'عکس‌ها'} max={isPro() ? 30 : Math.max(0, 3 - (memory?.photos?.length ?? 0))} />
    {#if !isPro()}
      <p class="tiny muted row" style="gap: 6px">تا ۳ عکس برای هر خاطره؛ تا ۳۰ عکس با <ProBadge feature="photos" button /></p>
    {/if}
    <label class="field">
      <span>عنوانش چه باشد؟</span>
      <input class="input" bind:value={title} placeholder="مثلاً اولین سفالگری ما" maxlength="120" />
    </label>
    <DateField bind:value={happened_on} label="کی بود؟" past={30} future={0}
      quick={[{ label: 'امروز', days: 0 }, { label: 'دیروز', days: -1 }]} />

    {#if !memory}
      <div class="field">
        <span>برای تو چطور بود؟</span>
        <Hearts bind:value={rating} />
      </div>
      {#if rating}
        <div class="segmented fade-in">
          {#each againOptions as o}
            <button type="button" class:on={again === o.v} onclick={() => (again = o.v)}><Icon name={o.icon} size={16} /> {o.label}</button>
          {/each}
        </div>
      {/if}
    {/if}

    <label class="field">
      <span>داستانش</span>
      <textarea class="textarea" bind:value={story} placeholder="چه چیزی این روز را خاص کرد؟" maxlength="5000"></textarea>
    </label>

    {#if !more}
      <button type="button" class="btn ghost sm" onclick={() => (more = true)}>+ مکان، نوع فعالیت و هزینه</button>
    {:else}
      <div class="stack fade-in">
        <label class="field">
          <span>کجا؟</span>
          <input class="input" bind:value={place} placeholder="اسم کافه، پارک، شهر…" maxlength="120" />
        </label>
        <div class="field">
          <span>نوع فعالیت <span class="hint">(برای پیشنهادهای متنوع‌تر)</span></span>
          <div class="chips wrap">
            {#each Object.entries(kinds).filter(([k]) => k !== 'gesture') as [k, v]}
              <button type="button" class="chip" class:on={kind === k} onclick={() => (kind = kind === k ? '' : k)}><Icon name={v.icon} size={16} /> {v.label}</button>
            {/each}
          </div>
        </div>
        <label class="field">
          <span>هزینه <span class="hint">(اختیاری، به تومان)</span></span>
          <input class="input" bind:value={cost} inputmode="numeric" placeholder="۰" />
        </label>
      </div>
    {/if}
  </div>
  {#snippet footer()}
    <button class="btn" disabled={busy || !title.trim() || !happened_on} onclick={save}>{busy ? 'در حال ذخیره…' : 'ذخیره خاطره'}</button>
  {/snippet}
</Sheet>
