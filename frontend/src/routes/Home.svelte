<script>
  // Home answers one question: "what's one nice thing we can do next?"
  // Everything else (occasions, games, memories) is a short, tappable nudge.
  import Icon from '../components/Icon.svelte';
  import Avatar from '../components/Avatar.svelte';
  import IdeaCard from '../components/IdeaCard.svelte';
  import PlanForm from '../components/PlanForm.svelte';
  import Sheet from '../components/Sheet.svelte';
  import InviteCard from '../components/InviteCard.svelte';
  import { api, fileUrl } from '../lib/api.js';
  import { session, query, mutate, toast, toastError, invalidate } from '../lib/state.svelte.js';
  import { greeting, fa, faNum, daysBetween, relDays, jDate } from '../lib/format.js';
  import { todayIso } from '../lib/jalali.js';
  import { upcoming } from '../lib/occasions.js';
  import { occasionKindBy, energies } from '../lib/constants.js';
  import IconTile from '../components/IconTile.svelte';

  let energy = $state(0);
  const todayUrl = '/suggest/today';
  const today = query(todayUrl);
  const filtered = $derived(energy ? query(`/suggest/ideas?energy=${energy}&limit=6`) : null);
  const occasions = query('/occasions');
  const plans = query('/plans');
  const memories = query('/memories');
  const game = query('/games/state');

  let idx = $state(0);
  const dates = $derived((filtered ? filtered.data : today.data?.dates) ?? []);
  const idea = $derived(dates.length ? dates[idx % dates.length] : null);
  const gesture = $derived(today.data?.gestures?.[0]);

  const next = $derived(upcoming(occasions.data ?? [], session)[0]);
  const togetherDays = $derived(session.couple?.anniversary ? daysBetween(session.couple.anniversary, todayIso()) : null);
  const nextPlans = $derived((plans.data ?? []).slice(0, 2));
  const toGuess = $derived(game.data?.to_guess?.length ?? 0);
  const lastMemory = $derived(memories.data?.[0]);

  let planOpen = $state(false);
  let planIdea = $state(null);
  let inviteOpen = $state(false);

  function plan(i) {
    planIdea = i;
    planOpen = true;
  }

  async function dismiss(i) {
    const url = filtered ? `/suggest/ideas?energy=${energy}&limit=6` : todayUrl;
    const drop = (d) => (Array.isArray(d) ? d.filter((x) => x.id !== i.id) : { ...d, dates: d.dates.filter((x) => x.id !== i.id) });
    mutate(url, drop);
    try {
      await api.post(`/ideas/${i.id}/feedback`, { action: 'dismiss' });
      toast('دیگر پیشنهادش نمی‌دهیم', {
        action: { label: 'برگردان', run: () => api.post(`/ideas/${i.id}/feedback`, { action: 'clear' }).then(() => invalidate('/suggest')) },
      });
    } catch (e) {
      toastError(e);
    }
  }
</script>

<div class="page stack">
  <header class="between">
    <div>
      <p class="muted small">{greeting()}</p>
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

  <!-- Suggestion of the day -->
  <section class="stack-s">
    <div class="section-title">
      <h2>پیشنهاد امروز</h2>
      <a href="/plan">همه ایده‌ها</a>
    </div>
    <div class="energy" role="group" aria-label="انرژی امروز">
      <span class="muted small">امروز چطوری؟</span>
      {#each energies as e}
        <button class="chip" class:on={energy === e.v} onclick={() => { energy = energy === e.v ? 0 : e.v; idx = 0; }}><Icon name={e.icon} size={15} /> {e.label}</button>
      {/each}
    </div>
    {#if idea}
      {#key idea.id}
        <div class="fade-in">
          <IdeaCard {idea} onplan={plan} onskip={() => idx++} ondismiss={dismiss} />
        </div>
      {/key}
    {:else if today.loading || filtered?.loading}
      <div class="skeleton" style="height: 210px"></div>
    {:else}
      <div class="card muted center">پیشنهادی با این شرایط پیدا نشد.</div>
    {/if}
  </section>

  {#if session.partner && gesture}
    <a href="/surprise" class="card gesture tap">
      <IconTile icon={gesture.icon} tone="rose" />
      <span class="grow">
        <span class="muted tiny">یک کار کوچک برای {session.partner.name}</span>
        <b>{gesture.title}</b>
        <span class="small ink-2 clamp-2">{gesture.desc}</span>
      </span>
    </a>
  {/if}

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
    <a href="/play/questions" class="card tile tap">
      <IconTile icon="chats-circle" tone="sky" class="t-icon" />
      <b>سؤال امشب</b>
      <span class="muted small">یک گفت‌وگوی تازه</span>
    </a>
    <a href="/interests?tab=partner" class="card tile tap">
      <IconTile icon="gift" tone="rose" class="t-icon" />
      <b>علایق {session.partner?.name ?? 'پارتنر'}</b>
      <span class="muted small">یادداشت‌های سورپرایز</span>
    </a>
  </section>

  <section class="stack-s">
    <div class="section-title"><h2>آخرین خاطره</h2><a href="/memories">دفتر خاطرات</a></div>
    {#if lastMemory}
      <a href="/memories/{lastMemory.id}" class="card memory tap">
        {#if lastMemory.cover}<img src={fileUrl(lastMemory.cover)} alt="" loading="lazy" />{/if}
        <div class="m-body">
          <b>{lastMemory.title}</b>
          <span class="muted small">{jDate(lastMemory.happened_on)}</span>
        </div>
      </a>
    {:else if !memories.loading}
      <a href="/memories?new=1" class="card tinted center tap empty-mem">
        <IconTile icon="camera" tone="peach" size={52} />
        <b>اولین خاطره‌تان را ثبت کنید</b>
        <span class="muted small">یک عکس و یک جمله کافی است.</span>
      </a>
    {/if}
  </section>
</div>

<PlanForm bind:open={planOpen} idea={planIdea} />
<Sheet bind:open={inviteOpen} title="دعوت پارتنر">
  <InviteCard />
</Sheet>

<style>
  header h1 { font-size: 24px; }
  .pair { display: flex; }
  .pair :global(.av + .av) { margin-inline-start: -12px; }
  .invite-banner { display: flex; align-items: center; gap: 12px; text-align: start; border: 1.5px dashed var(--brand-tint); width: 100%; }
  .invite-banner b, .gesture b { display: block; }
  .together { display: flex; flex-direction: column; gap: 14px; padding: 18px; }
  .days { font-weight: 700; font-size: 15px; }
  .big { font-size: 34px; font-weight: 800; margin-inline-end: 4px; }
  .set-anniv { color: inherit; font-weight: 700; opacity: .9; display: inline-flex; align-items: center; gap: 4px; }
  .next { display: flex; align-items: center; gap: 12px; background: rgb(255 255 255 / .16); border-radius: 14px; padding: 10px 12px; color: inherit; }
  .energy { display: flex; align-items: center; gap: 6px; margin-bottom: 4px; }
  .energy > span { flex: 1; white-space: nowrap; }
  .energy .chip { height: 32px; font-size: 12.5px; padding: 0 10px; }
  .gesture, .nudge { display: flex; gap: 12px; align-items: center; color: inherit; }
  .gesture .grow { display: flex; flex-direction: column; }
  .tile { display: flex; flex-direction: column; gap: 2px; color: inherit; }
  .tile :global(.t-icon) { margin-bottom: 6px; }
  .memory { padding: 0; overflow: hidden; color: inherit; display: block; }
  .memory img { width: 100%; aspect-ratio: 16 / 9; object-fit: cover; }
  .m-body { padding: 12px 16px; display: flex; justify-content: space-between; align-items: center; gap: 8px; }
  .empty-mem { display: flex; flex-direction: column; align-items: center; gap: 4px; color: inherit; padding: 24px; }
</style>
