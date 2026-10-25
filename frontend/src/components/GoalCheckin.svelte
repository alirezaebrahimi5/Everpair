<script>
  // Log a session for a shared goal: when, how much you enjoyed it, a note and a photo.
  import Sheet from './Sheet.svelte';
  import Hearts from './Hearts.svelte';
  import PhotoPicker from './PhotoPicker.svelte';
  import { api } from '../lib/api.js';
  import { toast, toastError, invalidate } from '../lib/state.svelte.js';
  import { addDaysIso, todayIso } from '../lib/jalali.js';

  let { open = $bindable(false), goal = null, onsaved } = $props();

  let when = $state(0);
  let rating = $state(0);
  let note = $state('');
  let photos = $state([]);
  let busy = $state(false);

  $effect(() => {
    if (!open) return;
    when = 0;
    rating = 0;
    note = '';
    photos = [];
  });

  async function save() {
    busy = true;
    try {
      const g = await api.post(`/goals/${goal.id}/checkins`, { day: addDaysIso(todayIso(), when), rating, note, photo_id: photos[0] ?? '' });
      invalidate('/goals', '/assistant');
      toast('ثبت شد؛ آفرین به هر دوتان', { type: 'success' });
      open = false;
      onsaved?.(g);
    } catch (e) {
      toastError(e);
    } finally {
      busy = false;
    }
  }
</script>

<Sheet bind:open title={goal?.title ?? ''}>
  <div class="stack">
    <div class="segmented">
      <button type="button" class:on={when === 0} onclick={() => (when = 0)}>امروز</button>
      <button type="button" class:on={when === -1} onclick={() => (when = -1)}>دیروز</button>
      <button type="button" class:on={when === -2} onclick={() => (when = -2)}>پریروز</button>
    </div>
    <div class="field">
      <span>چقدر لذت بردی؟ <span class="hint">(اختیاری)</span></span>
      <Hearts bind:value={rating} />
    </div>
    <label class="field">
      <span>یادداشت <span class="hint">(اختیاری)</span></span>
      <textarea class="textarea" rows="2" bind:value={note} maxlength="500" placeholder="یک جمله از این جلسه…"></textarea>
    </label>
    <PhotoPicker bind:ids={photos} multiple={false} label="عکس" />
  </div>
  {#snippet footer()}
    <button class="btn" disabled={busy} onclick={save}>{busy ? 'در حال ثبت…' : 'انجام دادم'}</button>
  {/snippet}
</Sheet>
