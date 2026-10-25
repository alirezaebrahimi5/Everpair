<script>
  import Icon from '../components/Icon.svelte';
  import IconTile from '../components/IconTile.svelte';
  import MoodCheckin from '../components/MoodCheckin.svelte';
  import Empty from '../components/Empty.svelte';
  import ProBadge from '../components/ProBadge.svelte';
  import { session, query, back, openPaywall } from '../lib/state.svelte.js';
  import { moodBy, moodTagBy, energies } from '../lib/constants.js';
  import { jDate, fa } from '../lib/format.js';
  import { isoToJalali } from '../lib/jalali.js';

  const data = query('/moods?days=30');
  let checkinOpen = $state(false);

  const mineToday = $derived(data.data?.mine?.find((m) => m.day === data.data.today));
  const partnerToday = $derived(data.data?.partner?.find((m) => m.day === data.data.today));

  // The last 14 days, oldest first, for the side-by-side chart.
  const days = $derived.by(() => {
    if (!data.data) return [];
    const [y, m, d] = data.data.today.split('-').map(Number);
    return Array.from({ length: 14 }, (_, i) => {
      const t = new Date(Date.UTC(y, m - 1, d - 13 + i));
      return t.toISOString().slice(0, 10);
    });
  });
  const byDay = (list) => Object.fromEntries((list ?? []).map((m) => [m.day, m]));
  const mineBy = $derived(byDay(data.data?.mine));
  const partnerBy = $derived(byDay(data.data?.partner));
  const avg = (list) => (list?.length ? Math.round((list.reduce((s, m) => s + m.mood, 0) / list.length) * 10) / 10 : 0);
</script>

<div class="page bare">
  <div class="page-head">
    <button class="icon-btn" onclick={() => back('/')} aria-label="بازگشت"><Icon name="back" /></button>
    <div class="grow">
      <h1>حال و هوا</h1>
      <p class="sub">ثبت روزانه حال، برای اینکه بیشتر هوای هم را داشته باشید</p>
    </div>
    {#if session.me.gender === 'female' || session.partner?.gender === 'female'}
      <a class="btn soft sm" href="/cycle"><Icon name="calendar-dots" size={16} /> تقویم چرخه</a>
    {/if}
  </div>

  <div class="stack">
    <div class="grid-2">
      <button class="card today tap" onclick={() => (checkinOpen = true)}>
        <span class="muted tiny">امروز تو</span>
        {#if mineToday}
          <IconTile icon={moodBy[mineToday.mood].icon} tone={moodBy[mineToday.mood].tone} size={52} />
          <b>{moodBy[mineToday.mood].label}</b>
          <span class="tiny muted">{mineToday.shared ? 'به اشتراک گذاشته‌ای' : 'فقط برای خودت'}، تغییر</span>
        {:else}
          <IconTile icon="plus" size={52} />
          <b>ثبت حال امروز</b>
        {/if}
      </button>
      {#if session.partner}
        <div class="card today">
          <span class="muted tiny">امروز {session.partner.name}</span>
          {#if partnerToday}
            <IconTile icon={moodBy[partnerToday.mood].icon} tone={moodBy[partnerToday.mood].tone} size={52} />
            <b>{moodBy[partnerToday.mood].label}</b>
            <span class="tiny muted">انرژی: {energies.find((e) => e.v === partnerToday.energy)?.label}</span>
          {:else}
            <IconTile icon="smiley-meh" size={52} />
            <span class="small muted center">هنوز ثبت یا به اشتراک گذاشته نشده</span>
          {/if}
        </div>
      {/if}
    </div>

    {#if partnerToday?.note}
      <p class="card tinted small quote"><Icon name="quotes" size={16} /> {partnerToday.note}</p>
    {/if}

    {#if data.data && (data.data.mine.length || data.data.partner.length)}
      <section class="card stack-s">
        <div class="between">
          <h2 class="h">دو هفته اخیر</h2>
          <span class="tiny muted">میانگین تو {fa(avg(data.data.mine))}{session.partner && data.data.partner.length ? `، ${session.partner.name} ${fa(avg(data.data.partner))}` : ''}</span>
        </div>
        <div class="chart" role="img" aria-label="نمودار حال دو هفته اخیر">
          {#each days as d}
            <div class="col">
              <div class="bars">
                <i class="me" style:height="{(mineBy[d]?.mood ?? 0) * 20}%"></i>
                {#if session.partner}<i class="partner" style:height="{(partnerBy[d]?.mood ?? 0) * 20}%"></i>{/if}
              </div>
              <span class="dn">{fa(isoToJalali(d)[2])}</span>
            </div>
          {/each}
        </div>
        {#if data.data.limited}
          <button class="limit tiny" onclick={() => openPaywall('moods')}>نمایش هفت روز اخیر؛ روند ۳۰ روزه <ProBadge /></button>
        {/if}
        <div class="legend tiny">
          <span><i class="me"></i> تو</span>
          {#if session.partner}<span><i class="partner"></i> {session.partner.name}</span>{/if}
        </div>
      </section>

      <section class="stack-s">
        <div class="section-title"><h2>ثبت‌های تو</h2></div>
        <div class="card list">
          {#each data.data.mine as m (m.day)}
            <div class="list-item">
              <IconTile icon={moodBy[m.mood].icon} tone={moodBy[m.mood].tone} size={40} />
              <div class="grow">
                <div class="between"><b class="small">{moodBy[m.mood].label}</b><span class="tiny muted">{jDate(m.day, { year: false })}</span></div>
                {#if m.tags.length}
                  <div class="row wrap tags">{#each m.tags as t}<span class="tag"><Icon name={moodTagBy[t]?.icon} size={12} /> {moodTagBy[t]?.label}</span>{/each}</div>
                {/if}
                {#if m.note}<p class="small ink-2">{m.note}</p>{/if}
              </div>
            </div>
          {/each}
        </div>
      </section>
    {:else if data.data}
      <Empty icon="smiley" tone="butter" title="هنوز حالی ثبت نشده" text="هر روز با یک لمس حالت را ثبت کن. دستیار از آن برای پیشنهاد جمله، دیت و هدیه مناسب همان روز استفاده می‌کند.">
        <button class="btn" onclick={() => (checkinOpen = true)}>ثبت حال امروز</button>
      </Empty>
    {/if}
  </div>
</div>

<MoodCheckin bind:open={checkinOpen} />

<style>
  .h { font-size: 15px; }
  .today { display: flex; flex-direction: column; align-items: center; gap: 6px; text-align: center; border: 0; cursor: pointer; }
  div.today { cursor: default; }
  .quote { display: flex; gap: 8px; align-items: flex-start; }
  .chart { display: grid; grid-template-columns: repeat(14, 1fr); gap: 4px; height: 120px; align-items: end; padding-top: 8px; }
  .col { display: flex; flex-direction: column; align-items: center; gap: 4px; height: 100%; }
  .bars { flex: 1; width: 100%; display: flex; align-items: flex-end; justify-content: center; gap: 2px; }
  .bars i { width: 42%; max-width: 10px; border-radius: 6px 6px 3px 3px; min-height: 3px; transition: height .4s var(--ease); }
  i.me { background: var(--brand); }
  i.partner { background: var(--brand-tint); }
  .dn { font-size: 10px; color: var(--muted); }
  .limit { display: inline-flex; align-items: center; gap: 6px; border: 0; background: none; color: var(--ink-2); cursor: pointer; padding: 0; font-family: inherit; }
  .legend { display: flex; gap: 14px; color: var(--ink-2); }
  .legend i { display: inline-block; width: 10px; height: 10px; border-radius: 3px; vertical-align: middle; margin-inline-end: 4px; }
  .tags { gap: 4px; margin: 2px 0; }
</style>
