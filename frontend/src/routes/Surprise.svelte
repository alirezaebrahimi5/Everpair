<script>
  // Surprise assistant: turns the partner's wishes and your private clues into concrete options,
  // each with a reason, an estimated cost and a next step.
  import Icon from '../components/Icon.svelte';
  import IdeaCard from '../components/IdeaCard.svelte';
  import PlanForm from '../components/PlanForm.svelte';
  import InterestForm from '../components/InterestForm.svelte';
  import Empty from '../components/Empty.svelte';
  import { api, fileUrl } from '../lib/api.js';
  import { session, query, back, invalidate, toast, toastError, openPaywall } from '../lib/state.svelte.js';
  import { categoryBy, occasionKindBy } from '../lib/constants.js';
  import { toman, relDays } from '../lib/format.js';
  import { upcoming } from '../lib/occasions.js';
  import IconTile from '../components/IconTile.svelte';

  const presets = [
    { v: 0, label: 'هر بودجه‌ای' },
    { v: 500_000, label: 'تا ۵۰۰ هزار' },
    { v: 2_000_000, label: 'تا ۲ میلیون' },
    { v: 5_000_000, label: 'تا ۵ میلیون' },
  ];
  let budget = $state(0);
  const res = $derived(session.partner ? query(`/suggest/surprise?budget=${budget}`) : { data: null });
  const occasions = query('/occasions');
  const soon = $derived(upcoming(occasions.data ?? [], session).find((o) => o.next.days <= 45 && o.id !== 'bd-me'));

  let planOpen = $state(false);
  let planIdea = $state(null);
  let clueOpen = $state(false);

  function plan(idea) {
    planIdea = idea;
    planOpen = true;
  }

  async function gifted(item) {
    try {
      await api.post(`/interests/${item.id}/gifted`);
      invalidate('/suggest', '/interests');
      toast('عالی! از فهرست پیشنهادها کنار رفت', { type: 'success' });
    } catch (e) {
      toastError(e);
    }
  }
</script>

<div class="page bare">
  <div class="page-head">
    <button class="icon-btn" onclick={() => back('/')} aria-label="بازگشت"><Icon name="back" /></button>
    <div class="grow">
      <h1>دستیار سورپرایز</h1>
      <p class="sub">برای {session.partner?.name ?? 'پارتنرت'}</p>
    </div>
    {#if session.partner}
      <button class="btn soft sm" onclick={() => (clueOpen = true)}><Icon name="plus" size={16} /> سرنخ</button>
    {/if}
  </div>

  {#if !session.partner}
    <Empty icon="envelope-simple" tone="rose" title="اول پارتنرت را دعوت کن" text="دستیار سورپرایز از علایقی که پارتنرت ثبت می‌کند و یادداشت‌های خصوصی تو استفاده می‌کند.">
      <a class="btn" href="/settings">دعوت پارتنر</a>
    </Empty>
  {:else}
    <div class="stack">
      {#if soon}
        <div class="card hero occasion">
          <IconTile icon={occasionKindBy[soon.kind]?.icon} tone="glass" size={46} />
          <div><b>{soon.title}</b><div class="muted small">{relDays(soon.next.days)}؛ وقت خوبی برای آماده‌شدن است</div></div>
        </div>
      {/if}

      <div class="stack-s">
        <span class="label">بودجه‌ات</span>
        <div class="chips wrap">
          {#each presets as p}<button class="chip" class:on={budget === p.v} onclick={() => (budget = p.v)}>{p.label}</button>{/each}
        </div>
      </div>

      {#if res.loading && !res.data}
        <div class="skeleton" style="height: 160px"></div>
        <div class="skeleton" style="height: 160px"></div>
      {:else if res.data}
        <section class="stack-s">
          <div class="section-title"><h2 class="h-icon"><Icon name="gift" size={20} /> از علایق {session.partner.name}</h2></div>
          {#if res.data.items?.length}
            {#each res.data.items as it (it.id)}
              <article class="card gift fade-in">
                <div class="g-thumb">
                  {#if it.image_id}<img src={fileUrl(it.image_id)} alt="" loading="lazy" />{:else}<IconTile icon={categoryBy[it.category]?.icon} tone={categoryBy[it.category]?.tone} size={72} radius={14} />{/if}
                </div>
                <div class="grow stack-s">
                  <div class="between">
                    <b>{it.title}</b>
                    {#if it.price}<span class="tag">{toman(it.price, { compact: true })}</span>{/if}
                  </div>
                  <div class="row wrap">
                    {#each it.reasons.slice(0, 2) as r}<span class="tag brand"><Icon name="sparkles" size={12} /> {r}</span>{/each}
                  </div>
                  <div class="row">
                    {#if it.link}<a class="btn sm line" href={it.link} target="_blank" rel="noopener noreferrer"><Icon name="link" size={15} /> خرید</a>{/if}
                    <button class="btn sm soft" onclick={() => gifted(it)}><Icon name="check" size={15} /> تهیه کردم</button>
                  </div>
                </div>
              </article>
            {/each}
          {:else}
            <div class="card tinted small ink-2">
              {budget ? 'موردی در این بودجه نیست. ' : ''}هنوز سرنخ کافی نداریم. هر وقت {session.partner.name} به چیزی اشاره کرد، با دکمه «سرنخ» یادداشتش کن.
            </div>
          {/if}
        </section>

        {#if res.data.dates?.length}
          <section class="stack-s">
            <div class="section-title"><h2 class="h-icon"><Icon name="sparkle" size={20} /> یک تجربه مشترک</h2></div>
            {#each res.data.dates as idea (idea.id)}
              <IdeaCard {idea} onplan={plan} />
            {/each}
          </section>
        {/if}

        {#if res.data.gestures?.length}
          <section class="stack-s">
            <div class="section-title"><h2 class="h-icon"><Icon name="envelope-simple" size={20} /> کارهای کوچک، همین امروز</h2></div>
            {#each res.data.gestures as idea (idea.id)}
              <IdeaCard {idea} compact />
            {/each}
          </section>
        {/if}
      {/if}
      {#if res.data?.locked}
        <button class="card upsell" onclick={() => openPaywall('surprise')}>
          <IconTile icon="crown-simple" tone="butter" size={48} />
          <span class="grow">
            <b>همه ایده‌های سورپرایز با پرو</b>
            <span class="small ink-2" style="display:block">فهرست کامل هدیه‌ها، تجربه‌های مشترک و کارهای کوچک برای {session.partner?.name}.</span>
          </span>
          <Icon name="forward" size={20} />
        </button>
      {/if}
      <p class="muted tiny center">پیشنهادها فقط از اطلاعاتی ساخته می‌شوند که شما دو نفر ثبت کرده‌اید.</p>
    </div>
  {/if}
</div>

<PlanForm bind:open={planOpen} idea={planIdea} secretDefault />
<InterestForm bind:open={clueOpen} subject="partner" />

<style>
  .occasion { display: flex; gap: 12px; align-items: center; }
  .upsell { display: flex; gap: 12px; align-items: center; text-align: start; width: 100%; cursor: pointer; border: 1.5px dashed color-mix(in srgb, #b48a1c 45%, transparent); }
  .gift { display: flex; gap: 12px; align-items: flex-start; }
  .g-thumb { width: 72px; height: 72px; flex: none; border-radius: 14px; overflow: hidden; background: var(--surface-2); display: grid; place-items: center; }
  .g-thumb img { width: 100%; height: 100%; object-fit: cover; }
</style>
