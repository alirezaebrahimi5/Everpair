<script>
  import Pips from './Pips.svelte';
  import Icon from './Icon.svelte';
  import Sheet from './Sheet.svelte';
  import PhotoPicker from './PhotoPicker.svelte';
  import { api } from '../lib/api.js';
  import { session, toast, toastError, invalidate } from '../lib/state.svelte.js';
  import { categories, priorities } from '../lib/constants.js';
  import { latinDigits, toman } from '../lib/format.js';

  // subject: 'me' | 'partner'. Partner items are private clues for planning surprises.
  let { open = $bindable(false), subject = 'me', item = null, category: initialCategory = '', onsaved } = $props();

  let category = $state('gift');
  let title = $state('');
  let note = $state('');
  let link = $state('');
  let price = $state('');
  let priority = $state(2);
  let isPrivate = $state(false);
  let images = $state([]);
  let busy = $state(false);
  let more = $state(false);

  $effect(() => {
    if (!open) return;
    category = item?.category ?? (initialCategory || 'gift');
    title = item?.title ?? '';
    note = item?.note ?? '';
    link = item?.link ?? '';
    price = item?.price ? String(item.price) : '';
    priority = item?.priority ?? 2;
    isPrivate = item?.visibility === 'private';
    images = item?.image_id ? [item.image_id] : [];
    more = !!(item?.link || item?.price || item?.image_id || item?.note);
  });

  const forPartner = $derived(item ? item.subject_id !== item.owner_id : subject === 'partner');
  const priceNum = $derived(Number(latinDigits(price).replace(/\D/g, '')) || 0);

  async function save() {
    busy = true;
    try {
      const body = {
        category, title, note, link, price: priceNum, priority,
        image_id: images[0] ?? '',
        visibility: isPrivate || forPartner ? 'private' : 'shared',
      };
      if (item) await api.patch(`/interests/${item.id}`, body);
      else await api.post('/interests', { ...body, subject });
      invalidate('/interests', '/suggest', '/billing');
      toast(item ? 'ذخیره شد' : forPartner ? 'یادداشت سورپرایز ذخیره شد' : 'به علایقت اضافه شد', { type: 'success' });
      open = false;
      onsaved?.();
    } catch (e) {
      toastError(e);
    } finally {
      busy = false;
    }
  }
</script>

<Sheet bind:open title={item ? 'ویرایش' : forPartner ? `یادداشت درباره ${session.partner?.name ?? 'پارتنر'}` : 'چه چیزی دوست داری؟'}>
  <div class="stack">
    {#if forPartner}
      <p class="card tinted small ink-2 lock-note"><Icon name="lock" size={16} /> این یادداشت فقط برای خودت است. وقتی {session.partner?.name} به چیزی اشاره کرد، اینجا بنویس تا دستیار سورپرایز یادش بماند.</p>
    {/if}
    <label class="field">
      <span>عنوان</span>
      <input class="input" bind:value={title} maxlength="120"
        placeholder={forPartner ? 'مثلاً «گفت دلش یک ساعت مچی ساده می‌خواهد»' : 'مثلاً «کتاب صد سال تنهایی»'} />
    </label>
    <div class="chips wrap cats" role="radiogroup" aria-label="دسته‌بندی">
      {#each categories as c}
        <button type="button" role="radio" aria-checked={category === c.key} class="chip" class:on={category === c.key} onclick={() => (category = c.key)}>
          <Icon name={c.icon} size={16} /> {c.label}
        </button>
      {/each}
    </div>
    <div class="field">
      <span>چقدر مهم است؟</span>
      <div class="segmented">
        {#each priorities as p}<button type="button" class:on={priority === p.v} onclick={() => (priority = p.v)}><Pips value={p.v} /> {p.label}</button>{/each}
      </div>
    </div>

    {#if !more}
      <button type="button" class="btn ghost sm" onclick={() => (more = true)}>+ عکس، توضیح، قیمت و لینک خرید</button>
    {:else}
      <div class="stack fade-in">
        <PhotoPicker bind:ids={images} multiple={false} label="افزودن تصویر" />
        <label class="field">
          <span>توضیح</span>
          <textarea class="textarea" bind:value={note} maxlength="1000" placeholder="رنگ، سایز، مدل، یا اینکه کجا دیدیش…"></textarea>
        </label>
        <label class="field">
          <span>قیمت تقریبی <span class="hint">{priceNum ? `(${toman(priceNum)})` : '(به تومان)'}</span></span>
          <input class="input" bind:value={price} inputmode="numeric" placeholder="مثلاً ۵۰۰۰۰۰" />
        </label>
        <label class="field">
          <span>لینک خرید یا صفحه فروشگاه</span>
          <input class="input ltr" bind:value={link} inputmode="url" placeholder="https://" />
        </label>
      </div>
    {/if}

    {#if !forPartner}
      <label class="switch-row card tinted">
        <span class="grow">
          <b>فقط برای خودم</b><br />
          <span class="muted small">{isPrivate ? 'پارتنرت این مورد را نمی‌بیند.' : 'پارتنرت می‌بیند و می‌تواند برایت سورپرایز کند.'}</span>
        </span>
        <span class="switch"><input type="checkbox" bind:checked={isPrivate} /><i></i></span>
      </label>
    {/if}
  </div>
  {#snippet footer()}
    <button class="btn" disabled={busy || !title.trim()} onclick={save}>{busy ? 'در حال ذخیره…' : 'ذخیره'}</button>
  {/snippet}
</Sheet>

<style>
  .cats .chip { height: 34px; padding: 0 12px; font-size: 13px; }
  .lock-note { display: flex; gap: 8px; align-items: flex-start; }
  .lock-note :global(svg) { margin-top: 3px; color: var(--brand); }
</style>
