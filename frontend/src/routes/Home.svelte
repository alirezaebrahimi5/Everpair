<script>
  // Home is the daily assistant: today's brief first, then a few short, tappable nudges.
  import Icon from '../components/Icon.svelte';
  import Avatar from '../components/Avatar.svelte';
  import Sheet from '../components/Sheet.svelte';
  import InviteCard from '../components/InviteCard.svelte';
  import { session, query } from '../lib/state.svelte.js';
  import { greeting, fa, faNum, daysBetween, relDays, jDate } from '../lib/format.js';
  import { todayIso } from '../lib/jalali.js';
  import { upcoming } from '../lib/occasions.js';
  import { occasionKindBy } from '../lib/constants.js';
  import IconTile from '../components/IconTile.svelte';
  import AssistantFeed from '../components/AssistantFeed.svelte';
  import ProBadge from '../components/ProBadge.svelte';

  const occasions = query('/occasions');
  const plans = query('/plans');
  const game = query('/games/state');

  const next = $derived(upcoming(occasions.data ?? [], session)[0]);
  const togetherDays = $derived(session.couple?.anniversary ? daysBetween(session.couple.anniversary, todayIso()) : null);
  const nextPlans = $derived((plans.data ?? []).slice(0, 2));
  const toGuess = $derived(game.data?.to_guess?.length ?? 0);

  let inviteOpen = $state(false);
</script>

<div class="page stack">
  <header class="between">
    <div>
      <p class="muted small row" style="gap: 6px">{greeting()} {#if session.couple?.pro?.active}<ProBadge />{/if}</p>
      <h1>{session.me.name}{session.partner ? ` و ${session.partner.name}` : ''}</h1>
    </div>
    <a href="/settings" class="pair" aria-label="تنظیمات و پروفایل">
      <Avatar user={session.me} size={42} ring />
      {#if session.partner}<Avatar user={session.partner} size={42} ring />{/if}
    </a>
  </header>

  {#if !session.partner}
    <button class="card invite-banner tap" onclick={() => (inviteOpen = true)}>
      <IconTile icon="envelope-simple" tone="rose" />
      <span class="grow">
        <b>پارتنرت را دعوت کن</b>
        <span class="muted small">بازی‌ها، سورپرایزها و خاطرات مشترک با دو نفر کامل می‌شوند.</span>
      </span>
      <Icon name="forward" size={20} />
    </button>
  {/if}

  <!-- Together + next occasion -->
  <section class="card hero together">
    {#if togetherDays !== null && togetherDays >= 0}
      <div class="days"><span class="big num">{faNum(togetherDays)}</span> روز با هم</div>
    {:else}
      <a href="/settings" class="set-anniv">تاریخ آشنایی‌تان را ثبت کنید <Icon name="forward" size={16} /></a>
    {/if}
    {#if next}
      <div class="next">
        <IconTile icon={occasionKindBy[next.kind]?.icon ?? 'push-pin'} tone="glass" size={42} />
        <div class="grow">
          <b>{next.title}{next.next.years > 0 && next.kind === 'birthday' ? ` (${fa(next.next.years)} سالگی)` : next.next.years > 0 && next.kind === 'anniversary' ? ` (${fa(next.next.years)} سال)` : ''}</b>
          <div class="muted small">{relDays(next.next.days)}، {jDate(next.next.iso, { year: false })}</div>
        </div>
        {#if session.partner && next.id !== 'bd-me' && next.next.days <= 30}
          <a class="btn hero-btn sm" href="/surprise"><Icon name="gift" size={16} /> ایده سورپرایز</a>
        {/if}
      </div>
    {:else}
      <a href="/plan?tab=occasions" class="next add">
        <IconTile icon="calendar-heart" tone="glass" size={42} />
        <span class="grow small">تولدها و مناسبت‌هایتان را اضافه کنید تا به‌موقع یادتان بیندازیم.</span>
      </a>
    {/if}
  </section>

  <AssistantFeed />

  {#if toGuess}
    <a href="/play/know-me" class="card nudge tap">
      <IconTile icon="target" tone="sky" />
      <span class="grow"><b>{session.partner?.name} منتظر حدس توست!</b><br /><span class="muted small">{fa(toGuess)} سؤال «چقدر من را می‌شناسی؟»</span></span>
      <Icon name="forward" size={20} />
    </a>
  {/if}

  {#if nextPlans.length}
    <section class="stack-s">
      <div class="section-title"><h2>برنامه‌های پیش‌رو</h2><a href="/plan?tab=plans">همه</a></div>
      <div class="card list">
        {#each nextPlans as p}
          <a href="/plan?tab=plans" class="list-item">
            <IconTile icon={p.masked ? 'gift' : 'calendar-heart'} tone={p.masked ? 'rose' : 'brand'} />
            <span class="grow">
              <b class="ellipsis" style="display:block">{p.title}</b>
              <span class="muted small">{p.scheduled_on ? `${relDays(daysBetween(todayIso(), p.scheduled_on))}، ${jDate(p.scheduled_on, { year: false })}` : 'بدون تاریخ'}</span>
            </span>
          </a>
        {/each}
      </div>
    </section>
  {/if}

  <section class="grid-2">
    <a href="/history" class="card tile tap">
      <IconTile icon="clock-counter-clockwise" tone="mint" class="t-icon" />
      <b>تاریخچه</b>
      <span class="muted small">دیت‌ها و سورپرایزها</span>
    </a>
    <a href="/mood" class="card tile tap">
      <IconTile icon="smiley" tone="butter" class="t-icon" />
      <b>حال و هوا</b>
      <span class="muted small">روند حال دو هفته اخیر</span>
    </a>
    <a href="/goals" class="card tile tap">
      <IconTile icon="plant" tone="mint" class="t-icon" />
      <b class="row" style="gap: 6px">باهم رشد کنیم {#if !session.couple?.pro?.active}<ProBadge />{/if}</b>
      <span class="muted small">هدف‌ها و عادت‌های مشترک</span>
    </a>
    {#if session.me.gender === 'female' || session.partner?.gender === 'female'}
      <a href="/cycle" class="card tile tap">
        <IconTile icon="calendar-dots" tone="rose" class="t-icon" />
        <b>تقویم چرخه</b>
        <span class="muted small">{session.me.gender === 'female' ? 'پریود و PMS' : `روزهای ${session.partner.name}`}</span>
      </a>
    {/if}
  </section>
</div>

<Sheet bind:open={inviteOpen} title="دعوت پارتنر">
  <InviteCard />
</Sheet>

<style>
  header h1 { font-size: 24px; }
  .pair { display: flex; }
  .pair :global(.av + .av) { margin-inline-start: -12px; }
  .invite-banner { display: flex; align-items: center; gap: 12px; text-align: start; border: 1.5px dashed var(--brand-tint); width: 100%; }
  .invite-banner b { display: block; }
  .together { display: flex; flex-direction: column; gap: 14px; padding: 18px; }
  .days { font-weight: 700; font-size: 15px; }
  .big { font-size: 34px; font-weight: 800; margin-inline-end: 4px; }
  .set-anniv { color: inherit; font-weight: 700; opacity: .9; display: inline-flex; align-items: center; gap: 4px; }
  .next { display: flex; align-items: center; gap: 12px; background: rgb(255 255 255 / .16); border-radius: 14px; padding: 10px 12px; color: inherit; }
  .nudge { display: flex; gap: 12px; align-items: center; color: inherit; }
  .tile { display: flex; flex-direction: column; gap: 2px; color: inherit; }
  .tile :global(.t-icon) { margin-bottom: 6px; }
</style>
