<script>
  // Three quick steps after sign-up: who you are, invite your partner, a few things you love.
  // Every step is skippable; the goal is to reach a useful home screen in under a minute.
  import Logo from '../components/Logo.svelte';
  import DateField from '../components/DateField.svelte';
  import InviteCard from '../components/InviteCard.svelte';
  import { api } from '../lib/api.js';
  import { session, setSession, navigate, toastError } from '../lib/state.svelte.js';
  import { avatars, categoryBy, genders } from '../lib/constants.js';
  import Icon from '../components/Icon.svelte';

  let step = $state(0);
  let avatar = $state(session.me?.avatar || 'cat');
  let birthday = $state(session.me?.birthday || '');
  let gender = $state(session.me?.gender || '');
  let busy = $state(false);

  const quick = [
    { cat: 'gift', items: ['کتاب', 'عطر', 'گیاه آپارتمانی', 'جواهر ظریف', 'لوازم نقاشی'] },
    { cat: 'flower', items: ['رز', 'لاله', 'آفتابگردان', 'مریم', 'نرگس'] },
    { cat: 'food', items: ['پیتزا', 'سوشی', 'کباب', 'بستنی', 'شکلات تلخ', 'کیک'] },
    { cat: 'cafe', items: ['کافه دنج', 'رستوران ایتالیایی', 'فودکورت', 'کافه کتاب'] },
    { cat: 'fun', items: ['سینما', 'کوه', 'بازی رومیزی', 'کنسرت', 'سفر جاده‌ای'] },
    { cat: 'music', items: ['پاپ', 'سنتی', 'راک', 'جز', 'لوفای'] },
  ];
  let picked = $state({});
  const pickedCount = $derived(Object.keys(picked).length);

  function toggle(cat, title) {
    const key = cat + '|' + title;
    if (picked[key]) delete picked[key];
    else picked[key] = { category: cat, title };
  }

  async function saveProfile() {
    busy = true;
    try {
      setSession(await api.patch('/me', { avatar, birthday, gender }));
      step = 1;
    } catch (e) {
      toastError(e);
    } finally {
      busy = false;
    }
  }

  async function finish() {
    busy = true;
    try {
      await Promise.all(Object.values(picked).map((p) => api.post('/interests', { ...p, visibility: 'shared' })));
      navigate('/', { replace: true });
    } catch (e) {
      toastError(e);
    } finally {
      busy = false;
    }
  }
</script>

<div class="page bare onboarding">
  <div class="top">
    <Logo size={64} />
    <div class="dots" aria-label="مرحله {step + 1} از ۳">
      {#each [0, 1, 2] as i}<span class:on={i <= step}></span>{/each}
    </div>
  </div>

  {#if step === 0}
    <section class="stack fade-in">
      <div>
        <h1>سلام {session.me?.name}!</h1>
        <p class="ink-2">یک آواتار برای خودت انتخاب کن.</p>
      </div>
      <div class="avatars">
        {#each avatars as a}
          <button class="av" class:on={avatar === a} onclick={() => (avatar = a)} aria-label={a}><Icon name={a} size={24} /></button>
        {/each}
      </div>
      <DateField bind:value={birthday} label="تاریخ تولدت" hint="برای یادآوری به پارتنرت" optional past={90} future={0} />
      <div class="field">
        <span>جنسیت <span class="hint">(اختیاری؛ برای امکاناتی مثل تقویم چرخه)</span></span>
        <div class="segmented">
          {#each genders as g}
            <button type="button" class:on={gender === g.key} onclick={() => (gender = gender === g.key ? '' : g.key)}><Icon name={g.icon} size={16} /> {g.label}</button>
          {/each}
        </div>
      </div>
      <div class="actions">
        <button class="btn block" disabled={busy} onclick={saveProfile}>ادامه</button>
      </div>
    </section>
  {:else if step === 1}
    <section class="stack fade-in">
      {#if session.partner}
        <div>
          <h1>به {session.partner.name} وصل شدی</h1>
          <p class="ink-2">از این به بعد فضای مشترکتان آماده است. هر کدام هم بخش خصوصی خودتان را دارید.</p>
        </div>
      {:else}
        <div>
          <h1>پارتنرت را دعوت کن</h1>
          <p class="ink-2">Everpair وقتی واقعاً جادو می‌کند که هر دو نفر باشید. لینک را برایش بفرست؛ هر وقت آماده بود وصل می‌شود.</p>
        </div>
        <InviteCard />
      {/if}
      <div class="actions">
        <button class="btn block" onclick={() => (step = 2)}>{session.partner ? 'ادامه' : 'فرستادم، ادامه'}</button>
        {#if !session.partner}<button class="btn ghost block" onclick={() => (step = 2)}>بعداً دعوت می‌کنم</button>{/if}
      </div>
    </section>
  {:else}
    <section class="stack fade-in">
      <div>
        <h1>چند چیز که دوست داری</h1>
        <p class="ink-2">روی هر کدام بزن تا به علایقت اضافه شود. بعداً می‌توانی جزئیات، عکس و لینک خرید هم اضافه کنی.</p>
      </div>
      {#each quick as group}
        <div class="stack-s">
          <span class="label row" style="gap:6px"><Icon name={categoryBy[group.cat].icon} size={16} /> {categoryBy[group.cat].label}</span>
          <div class="chips wrap">
            {#each group.items as title}
              <button class="chip" class:on={picked[group.cat + '|' + title]} onclick={() => toggle(group.cat, title)}>{title}</button>
            {/each}
          </div>
        </div>
      {/each}
      <div class="actions sticky">
        <button class="btn block" disabled={busy} onclick={finish}>
          {busy ? 'در حال ذخیره…' : pickedCount ? `ذخیره ${pickedCount.toLocaleString('fa-IR')} علاقه و شروع` : 'رد شدن و شروع'}
        </button>
      </div>
    </section>
  {/if}
</div>

<style>
  .onboarding { max-width: 520px; }
  .top { display: flex; align-items: center; justify-content: space-between; margin-bottom: 24px; }
  .dots { display: flex; gap: 6px; }
  .dots span { width: 22px; height: 6px; border-radius: 9px; background: var(--line); transition: background .3s, width .3s; }
  .dots span.on { background: var(--brand); width: 30px; }
  h1 { margin-bottom: 6px; }
  .avatars { display: grid; grid-template-columns: repeat(8, 1fr); gap: 8px; }
  .av { aspect-ratio: 1; border-radius: 14px; border: 2px solid transparent; background: var(--surface); color: var(--ink-2); display: grid; place-items: center; cursor: pointer; box-shadow: var(--shadow); transition: transform .15s; }
  .av.on { border-color: var(--brand); background: var(--brand-soft); color: var(--brand); transform: scale(1.06); }
  .actions { display: flex; flex-direction: column; gap: 6px; margin-top: 8px; }
  .actions.sticky { position: sticky; bottom: 0; padding: 12px 0 calc(8px + var(--safe-b)); background: linear-gradient(transparent, var(--bg) 30%); }
  @media (max-width: 380px) { .avatars { grid-template-columns: repeat(6, 1fr); } }
</style>
