<script>
  // Daily mood check-in. Only the mood is required; everything else is optional, and the
  // partner sees it only when "share" is on.
  import Sheet from './Sheet.svelte';
  import Icon from './Icon.svelte';
  import IconTile from './IconTile.svelte';
  import { api } from '../lib/api.js';
  import { session, query, toast, toastError, invalidate } from '../lib/state.svelte.js';
  import { moods, energies, stressLevels, moodTags } from '../lib/constants.js';

  let { open = $bindable(false), initialMood = 0, onsaved } = $props();

  const data = query('/moods?days=7');

  let mood = $state(0);
  let energy = $state(2);
  let stress = $state(0);
  let tags = $state([]);
  let note = $state('');
  let shared = $state(false);
  let busy = $state(false);

  $effect(() => {
    if (!open) return;
    const t = data.data?.mine?.find((m) => m.day === data.data.today);
    mood = initialMood || t?.mood || 0;
    energy = t?.energy ?? 2;
    stress = t?.stress ?? 0;
    tags = [...(t?.tags ?? [])];
    note = t?.note ?? '';
    shared = t?.shared ?? data.data?.share_default ?? false;
  });

  function toggleTag(k) {
    tags = tags.includes(k) ? tags.filter((t) => t !== k) : [...tags, k];
  }

  async function save() {
    busy = true;
    try {
      const saved = await api.put('/moods/today', { mood, energy, stress, tags, note, shared });
      invalidate('/moods', '/assistant');
      toast('حال امروزت ثبت شد', { type: 'success' });
      open = false;
      onsaved?.(saved);
    } catch (e) {
      toastError(e);
    } finally {
      busy = false;
    }
  }
</script>

<Sheet bind:open title="امروز حالت چطور است؟">
  <div class="stack">
    <div class="moods" role="radiogroup" aria-label="حال امروز">
      {#each moods as m}
        <button type="button" role="radio" aria-checked={mood === m.v} class="mood" class:on={mood === m.v} onclick={() => (mood = m.v)}>
          <IconTile icon={m.icon} tone={mood === m.v ? m.tone : 'brand'} size={48} radius={18} />
          <span>{m.label}</span>
        </button>
      {/each}
    </div>

    <div class="field">
      <span>انرژی</span>
      <div class="segmented">
        {#each energies as e}
          <button type="button" class:on={energy === e.v} onclick={() => (energy = e.v)}><Icon name={e.icon} size={16} /> {e.label}</button>
        {/each}
      </div>
    </div>

    <div class="field">
      <span>استرس <span class="hint">(اختیاری)</span></span>
      <div class="segmented">
        {#each stressLevels as st}
          <button type="button" class:on={stress === st.v} onclick={() => (stress = stress === st.v ? 0 : st.v)}>{st.label}</button>
        {/each}
      </div>
    </div>

    <div class="field">
      <span>چه چیزی روی حالت اثر گذاشته؟ <span class="hint">(اختیاری)</span></span>
      <div class="chips wrap">
        {#each moodTags as t}
          <button type="button" class="chip" class:on={tags.includes(t.key)} onclick={() => toggleTag(t.key)}>
            <Icon name={t.icon} size={15} /> {t.label}
          </button>
        {/each}
      </div>
    </div>

    <label class="field">
      <span>یادداشت <span class="hint">(اختیاری)</span></span>
      <textarea class="textarea" rows="2" bind:value={note} maxlength="500" placeholder="یک جمله از امروزت…"></textarea>
    </label>

    {#if session.partner}
      <label class="switch-row card tinted">
        <span class="grow">
          <b>با {session.partner.name} به اشتراک بگذار</b><br />
          <span class="muted small">
            {shared ? `${session.partner.name} حال امروزت را می‌بیند و دستیارش پیشنهادهای مناسب می‌دهد.` : 'فقط برای خودت ثبت می‌شود.'}
          </span>
        </span>
        <span class="switch"><input type="checkbox" bind:checked={shared} /><i></i></span>
      </label>
    {/if}
    <p class="muted tiny">این بخش برای ثبت حال روزانه است و جای تشخیص یا درمان را نمی‌گیرد.</p>
  </div>
  {#snippet footer()}
    <button class="btn" disabled={busy || !mood} onclick={save}>{busy ? 'در حال ذخیره…' : 'ثبت حال امروز'}</button>
  {/snippet}
</Sheet>

<style>
  .moods { display: grid; grid-template-columns: repeat(5, 1fr); gap: 6px; }
  .mood {
    display: flex; flex-direction: column; align-items: center; gap: 4px; padding: 8px 0;
    border: 2px solid transparent; border-radius: 18px; background: none; cursor: pointer;
    font-size: 12px; font-weight: 700; color: var(--ink-2); transition: transform .15s var(--ease), border-color .15s;
  }
  .mood.on { border-color: var(--brand-tint); color: var(--ink); transform: translateY(-2px); }
</style>
