<script>
  import Icon from '../components/Icon.svelte';
  import Avatar from '../components/Avatar.svelte';
  import Hearts from '../components/Hearts.svelte';
  import MemoryForm from '../components/MemoryForm.svelte';
  import PlanForm from '../components/PlanForm.svelte';
  import { api, fileUrl } from '../lib/api.js';
  import { session, query, back, navigate, invalidate, confirmDialog, toast, toastError, mutate } from '../lib/state.svelte.js';
  import { jDate, toman, fa } from '../lib/format.js';
  import { kinds, againOptions } from '../lib/constants.js';

  let { params } = $props();
  const url = `/memories/${params.id}`;
  const mem = query(url);
  const m = $derived(mem.data);

  const mine = $derived(m?.reactions?.find((r) => r.user_id === session.me.id));
  const theirs = $derived(session.partner ? m?.reactions?.find((r) => r.user_id === session.partner.id) : null);

  let rating = $state(0);
  let again = $state(0);
  let note = $state('');
  let editingReaction = $state(false);
  let saving = $state(false);
  $effect(() => {
    if (mine && !editingReaction) {
      rating = mine.rating;
      again = mine.again;
      note = mine.note;
    }
  });

  const againOf = (r) => againOptions.find((o) => o.v === r.again) ?? againOptions[1];

  let lightbox = $state(-1);
  let editOpen = $state(false);
  let planOpen = $state(false);

  async function saveReaction() {
    saving = true;
    try {
      mem.data = await api.put(`${url}/reaction`, { rating, again, note });
      editingReaction = false;
      invalidate('/memories', '/suggest');
      toast('حس‌ات ثبت شد', { type: 'success' });
    } catch (e) {
      toastError(e);
    } finally {
      saving = false;
    }
  }

  async function remove() {
    if (!(await confirmDialog({ title: 'این خاطره حذف شود؟', body: 'عکس‌ها و نظرهای هر دو نفر هم حذف می‌شوند.', confirm: 'حذف', danger: true }))) return;
    try {
      await api.del(url);
      mutate('/memories', (d) => d.filter((x) => x.id !== params.id));
      navigate('/memories', { replace: true });
    } catch (e) {
      toastError(e);
    }
  }

  async function removePhoto(id) {
    if (!(await confirmDialog({ title: 'این عکس حذف شود؟', confirm: 'حذف', danger: true }))) return;
    try {
      mem.data = await api.del(`${url}/photos/${id}`);
      lightbox = -1;
      invalidate('/memories');
    } catch (e) {
      toastError(e);
    }
  }

  function lbKey(e) {
    if (lightbox < 0) return;
    if (e.key === 'Escape') lightbox = -1;
    if (e.key === 'ArrowLeft') lightbox = Math.min(lightbox + 1, m.photos.length - 1);
    if (e.key === 'ArrowRight') lightbox = Math.max(lightbox - 1, 0);
  }
</script>

<svelte:window onkeydown={lbKey} />

<div class="page bare detail">
  <div class="topbar">
    <button class="icon-btn" onclick={() => back('/memories')} aria-label="بازگشت"><Icon name="back" /></button>
    {#if m}
      <div class="row">
        <button class="icon-btn" onclick={() => (editOpen = true)} aria-label="ویرایش"><Icon name="edit" size={20} /></button>
        {#if m.created_by === session.me.id}
          <button class="icon-btn" onclick={remove} aria-label="حذف"><Icon name="trash" size={20} /></button>
        {/if}
      </div>
    {/if}
  </div>

  {#if mem.error}
    <p class="card center muted">{mem.error.message}</p>
  {:else if !m}
    <div class="skeleton" style="height: 260px"></div>
  {:else}
    <div class="stack">
      {#if m.photos?.length}
        <div class="carousel" class:single={m.photos.length === 1}>
          {#each m.photos as id, i (id)}
            <button class="slide" onclick={() => (lightbox = i)} aria-label="نمایش عکس {fa(i + 1)}">
              <img src={fileUrl(id)} alt="" loading={i > 1 ? 'lazy' : 'eager'} />
            </button>
          {/each}
        </div>
      {/if}

      <div>
        <h1>{m.title}</h1>
        <div class="row wrap meta">
          <span class="tag"><Icon name="calendar" size={12} /> {jDate(m.happened_on, { weekday: true })}</span>
          {#if m.place}<span class="tag"><Icon name="pin" size={12} /> {m.place}</span>{/if}
          {#if kinds[m.kind]}<span class="tag"><Icon name={kinds[m.kind].icon} size={12} /> {kinds[m.kind].label}</span>{/if}
          {#if m.cost}<span class="tag"><Icon name="wallet" size={12} /> {toman(m.cost)}</span>{/if}
        </div>
      </div>

      {#if m.story}<p class="story">{m.story}</p>{/if}

      <section class="card stack-s">
        <h2 class="h">حس ما دو نفر</h2>
        <div class="react">
          <Avatar user={session.me} size={36} />
          <div class="grow">
            {#if mine && !editingReaction}
              <div class="between">
                <Hearts value={mine.rating} readonly size={20} />
                <button class="btn ghost sm" onclick={() => (editingReaction = true)}>تغییر</button>
              </div>
              <span class="small ink-2 again"><Icon name={againOf(mine).icon} size={15} /> {againOf(mine).label}</span>
              {#if mine.note}<p class="small ink-2 quote">{mine.note}</p>{/if}
            {:else}
              <div class="stack-s">
                <span class="small bold">برای تو چطور بود؟</span>
                <Hearts bind:value={rating} />
                <div class="segmented">
                  {#each againOptions as o}<button type="button" class:on={again === o.v} onclick={() => (again = o.v)}><Icon name={o.icon} size={15} /> {o.label}</button>{/each}
                </div>
                <textarea class="textarea" bind:value={note} placeholder="یک جمله از حس‌ات (اختیاری)" maxlength="1000" rows="2"></textarea>
                <button class="btn sm" disabled={!rating || saving} onclick={saveReaction}>ثبت</button>
              </div>
            {/if}
          </div>
        </div>
        {#if session.partner}
          <hr class="divider" />
          <div class="react">
            <Avatar user={session.partner} size={36} />
            <div class="grow">
              {#if theirs}
                <Hearts value={theirs.rating} readonly size={20} />
                <span class="small ink-2 again"><Icon name={againOf(theirs).icon} size={15} /> {againOf(theirs).label}</span>
                {#if theirs.note}<p class="small ink-2 quote">{theirs.note}</p>{/if}
              {:else}
                <span class="muted small">{session.partner.name} هنوز حسش را ثبت نکرده.</span>
              {/if}
            </div>
          </div>
        {/if}
      </section>

      {#if mine?.again === 1 || theirs?.again === 1}
        <button class="btn soft" onclick={() => (planOpen = true)}><Icon name="refresh" size={18} /> دوباره برنامه‌اش را بریزیم</button>
      {/if}
    </div>
  {/if}
</div>

{#if lightbox >= 0 && m?.photos?.[lightbox]}
  <div class="lightbox" role="dialog" aria-modal="true">
    <img src={fileUrl(m.photos[lightbox])} alt="" />
    <div class="lb-bar">
      <button class="icon-btn" onclick={() => (lightbox = -1)} aria-label="بستن"><Icon name="close" /></button>
      <span class="num">{fa(lightbox + 1)} / {fa(m.photos.length)}</span>
      <button class="icon-btn" onclick={() => removePhoto(m.photos[lightbox])} aria-label="حذف عکس"><Icon name="trash" size={20} /></button>
    </div>
    {#if lightbox > 0}<button class="nav prev" onclick={() => lightbox--} aria-label="قبلی"><Icon name="back" /></button>{/if}
    {#if lightbox < m.photos.length - 1}<button class="nav next" onclick={() => lightbox++} aria-label="بعدی"><Icon name="forward" /></button>{/if}
  </div>
{/if}

<MemoryForm bind:open={editOpen} memory={m} onsaved={(saved) => (mem.data = saved)} />
<PlanForm bind:open={planOpen} idea={m ? { id: m.idea_id, title: m.title, budget: 1, setting: 'out' } : null} />

<style>
  .topbar { display: flex; justify-content: space-between; margin-bottom: 14px; }
  .carousel { display: flex; gap: 8px; overflow-x: auto; scroll-snap-type: x mandatory; scrollbar-width: none; margin: 0 -18px; padding: 0 18px; }
  .carousel::-webkit-scrollbar { display: none; }
  .slide { flex: 0 0 86%; scroll-snap-align: center; border: 0; padding: 0; border-radius: var(--radius); overflow: hidden; cursor: zoom-in; background: var(--surface-2); }
  .single .slide { flex-basis: 100%; }
  .slide img { width: 100%; aspect-ratio: 4 / 3; object-fit: cover; }
  .meta { margin-top: 8px; gap: 6px; }
  .story { white-space: pre-wrap; font-size: 15.5px; line-height: 2; }
  .h { font-size: 15px; }
  .react { display: flex; gap: 12px; align-items: flex-start; }
  .react .grow { display: flex; flex-direction: column; gap: 4px; }
  .again { display: inline-flex; align-items: center; gap: 4px; }
  .quote { border-inline-start: 3px solid var(--brand-soft); padding-inline-start: 10px; }
  .lightbox { position: fixed; inset: 0; z-index: 70; background: #000; display: grid; place-items: center; animation: fade .2s; }
  .lightbox img { max-width: 100%; max-height: 100dvh; object-fit: contain; }
  .lb-bar { position: absolute; top: 0; inset-inline: 0; display: flex; justify-content: space-between; align-items: center; padding: calc(12px + var(--safe-t)) 14px 12px; color: #fff; background: linear-gradient(rgb(0 0 0 / .5), transparent); }
  .lb-bar .icon-btn, .nav { background: rgb(255 255 255 / .15); color: #fff; box-shadow: none; }
  .nav { position: absolute; top: 50%; transform: translateY(-50%); width: 44px; height: 44px; border-radius: 50%; border: 0; display: grid; place-items: center; cursor: pointer; }
  .prev { right: 12px; }
  .next { left: 12px; }
  @keyframes fade { from { opacity: 0; } }
</style>
