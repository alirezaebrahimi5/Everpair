<script>
  import Icon from '../components/Icon.svelte';
  import IconTile from '../components/IconTile.svelte';
  import Pips from '../components/Pips.svelte';
  import Empty from '../components/Empty.svelte';
  import { fileUrl } from '../lib/api.js';
  import { session, route, navigate, query, back, openPaywall } from '../lib/state.svelte.js';
  import { kinds, categoryBy } from '../lib/constants.js';
  import { jDate, jMonthYear, fa, faNum } from '../lib/format.js';

  const data = query('/history');
  let tab = $state(route.query.get('tab') === 'surprises' ? 'surprises' : 'dates');
  function setTab(t) {
    tab = t;
    navigate(t === 'surprises' ? '/history?tab=surprises' : '/history', { replace: true });
  }

  const st = $derived(data.data?.stats);
  const locked = $derived(data.error?.status === 402);
  const reactionOf = (m, uid) => m.reactions?.find((r) => r.user_id === uid);

  // Group a dated list by Jalali month.
  function groups(list, dayOf) {
    const out = [];
    for (const it of list ?? []) {
      const key = jMonthYear(dayOf(it));
      if (!out.length || out.at(-1).key !== key) out.push({ key, items: [] });
      out.at(-1).items.push(it);
    }
    return out;
  }
  const dateGroups = $derived(groups(data.data?.dates, (m) => m.happened_on));
  const surpriseGroups = $derived(groups(data.data?.surprises, (s) => s.day));

  const surpriseIcon = (s) => (s.kind === 'gift' ? categoryBy[s.category]?.icon ?? 'gift' : kinds[s.category]?.icon ?? 'gift');
</script>

<div class="page bare">
  <div class="page-head">
    <button class="icon-btn" onclick={() => back('/')} aria-label="بازگشت"><Icon name="back" /></button>
    <div class="grow">
      <h1>تاریخچه</h1>
      <p class="sub">همه دیت‌ها و سورپرایزهایی که با هم داشتید</p>
    </div>
  </div>

  {#if locked}
    <Empty icon="crown-simple" tone="butter" title="تاریخچه با Everpair پرو" text="آمار دیت‌ها، خط زمانی همه دیت‌ها و سورپرایزهایی که برای هم داشتید، یک‌جا.">
      <button class="btn" onclick={() => openPaywall('history')}><Icon name="crown-simple" size={18} weight="fill" /> فعال‌سازی پرو</button>
    </Empty>
  {:else}
  {#if st}
    <div class="stats">
      <div class="card stat"><b class="num">{faNum(st.dates)}</b><span>دیت ثبت‌شده</span></div>
      <div class="card stat"><b class="num">{st.avg_rating ? faNum(st.avg_rating) : '–'}</b><span>میانگین رضایت</span></div>
      <div class="card stat">
        <b class="num">{st.days_since_last < 0 ? '–' : fa(st.days_since_last)}</b><span>روز از آخرین دیت</span>
      </div>
      <div class="card stat"><b class="num">{fa(st.surprises_by_me)} / {fa(st.surprises_for_me)}</b><span>سورپرایز: از تو / برای تو</span></div>
    </div>
    {#if st.top_kind && kinds[st.top_kind]}
      <p class="card tinted small fav"><Icon name={kinds[st.top_kind].icon} size={18} /> بیشتر دیت‌هایتان «{kinds[st.top_kind].label}» بوده؛ دستیار برای تنوع، ایده‌های دیگری هم پیشنهاد می‌دهد.</p>
    {/if}
  {/if}

  <div class="segmented" style="margin: 14px 0">
    <button class:on={tab === 'dates'} onclick={() => setTab('dates')}><Icon name="calendar-heart" size={16} /> دیت‌ها</button>
    <button class:on={tab === 'surprises'} onclick={() => setTab('surprises')}><Icon name="gift" size={16} /> سورپرایزها</button>
  </div>

  {#if data.loading && !data.data}
    <div class="skeleton" style="height: 140px"></div>
  {:else if tab === 'dates'}
    {#if !dateGroups.length}
      <Empty icon="calendar-heart" title="هنوز دیتی ثبت نشده" text="بعد از هر دیت، یک خاطره ثبت کنید تا اینجا جمع شود.">
        <a class="btn" href="/memories?new=1">ثبت خاطره</a>
      </Empty>
    {:else}
      <div class="timeline">
        {#each dateGroups as g (g.key)}
          <h2 class="month">{g.key}</h2>
          {#each g.items as m (m.id)}
            {@const mine = reactionOf(m, session.me.id)}
            {@const theirs = session.partner && reactionOf(m, session.partner.id)}
            <a href="/memories/{m.id}" class="card row-item tap">
              {#if m.cover}<img src={fileUrl(m.cover)} alt="" loading="lazy" />{:else}<IconTile icon={kinds[m.kind]?.icon ?? 'heart'} tone={kinds[m.kind]?.tone ?? 'brand'} size={64} />{/if}
              <div class="grow">
                <b>{m.title}</b>
                <div class="muted tiny">{jDate(m.happened_on, { weekday: true })}{m.place ? `، ${m.place}` : ''}</div>
                <div class="rates tiny">
                  <span>تو {#if mine}<Pips value={mine.rating} max={5} size={11} />{:else}–{/if}</span>
                  {#if session.partner}<span>{session.partner.name} {#if theirs}<Pips value={theirs.rating} max={5} size={11} />{:else}–{/if}</span>{/if}
                </div>
              </div>
            </a>
          {/each}
        {/each}
      </div>
    {/if}
  {:else if !surpriseGroups.length}
    <Empty icon="gift" tone="rose" title="هنوز سورپرایزی در تاریخچه نیست" text="برنامه‌های سورپرایزی بعد از روزشان اینجا نمایش داده می‌شوند، همراه با هدیه‌هایی که علامت «هدیه دادم» خورده‌اند.">
      <a class="btn" href="/surprise">دستیار سورپرایز</a>
    </Empty>
  {:else}
    <div class="timeline">
      {#each surpriseGroups as g (g.key)}
        <h2 class="month">{g.key}</h2>
        {#each g.items as s, i (g.key + i)}
          <div class="card row-item">
            {#if s.image_id}<img src={fileUrl(s.image_id)} alt="" loading="lazy" />{:else}<IconTile icon={surpriseIcon(s)} tone={s.from_me ? 'rose' : 'lilac'} size={64} />{/if}
            <div class="grow">
              <b>{s.title}</b>
              <div class="muted tiny">{jDate(s.day)}</div>
              <span class="tag" class:brand={s.from_me}>
                <Icon name={s.kind === 'gift' ? 'gift' : 'calendar-heart'} size={12} />
                {s.kind === 'gift' ? 'هدیه' : 'برنامه سورپرایز'}، {s.from_me ? `از تو برای ${session.partner?.name ?? 'پارتنرت'}` : `از ${session.partner?.name ?? 'پارتنرت'} برای تو`}
              </span>
            </div>
          </div>
        {/each}
      {/each}
    </div>
  {/if}
  {/if}
</div>

<style>
  .stats { display: grid; grid-template-columns: repeat(2, 1fr); gap: 10px; }
  .stat { display: flex; flex-direction: column; gap: 2px; padding: 14px; }
  .stat b { font-size: 24px; color: var(--brand); line-height: 1.3; }
  .stat span { font-size: 12px; color: var(--muted); font-weight: 600; }
  .fav { display: flex; gap: 8px; align-items: center; margin-top: 10px; }
  .timeline { display: flex; flex-direction: column; gap: 10px; }
  .month { font-size: 14px; color: var(--muted); margin: 8px 4px 0; font-weight: 800; }
  .month:first-child { margin-top: 0; }
  .row-item { display: flex; gap: 12px; align-items: center; color: inherit; padding: 10px; }
  .row-item img { width: 64px; height: 64px; border-radius: 16px; object-fit: cover; flex: none; }
  .rates { display: flex; gap: 14px; margin-top: 4px; color: var(--ink-2); }
  .rates span { display: inline-flex; align-items: center; gap: 4px; }
  .tag { margin-top: 4px; }
  @media (min-width: 560px) { .stats { grid-template-columns: repeat(4, 1fr); } }
</style>
