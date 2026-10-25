<script>
  import Icon from '../components/Icon.svelte';
  import Avatar from '../components/Avatar.svelte';
  import { api } from '../lib/api.js';
  import { session, query, mutate, toastError } from '../lib/state.svelte.js';
  import { fa } from '../lib/format.js';
  import IconTile from '../components/IconTile.svelte';

  const game = query('/games/state');
  const rewards = query('/rewards');
  const myScore = $derived(game.data?.scores?.[session.me.id] ?? 0);
  const theirScore = $derived(session.partner ? (game.data?.scores?.[session.partner.id] ?? 0) : 0);
  const toGuess = $derived(game.data?.to_guess?.length ?? 0);

  let newReward = $state('');
  const rewardIdeas = ['انتخاب فیلم بعدی', 'انتخاب غذای دیت بعدی', 'یک ماساژ ده‌دقیقه‌ای', 'معافیت از ظرف‌شستن', 'انتخاب برنامه آخر هفته'];

  async function addReward(title = newReward) {
    if (!title.trim()) return;
    try {
      const r = await api.post('/rewards', { title });
      mutate('/rewards', (d) => [...d, r]);
      newReward = '';
    } catch (e) {
      toastError(e);
    }
  }
  async function delReward(id) {
    mutate('/rewards', (d) => d.filter((r) => r.id !== id));
    try {
      await api.del(`/rewards/${id}`);
    } catch (e) {
      toastError(e);
    }
  }
</script>

<div class="page stack">
  <div class="page-head" style="margin-bottom: 0">
    <div>
      <h1>بازی و گفت‌وگو</h1>
      <p class="sub">گوشی را به ابزاری برای با هم بودن تبدیل کنید</p>
    </div>
  </div>

  {#if session.partner}
    <section class="card score">
      <div class="side">
        <Avatar user={session.me} size={48} />
        <b class="pts num">{fa(myScore)}</b>
        <span class="muted tiny">تو</span>
      </div>
      <div class="vs">
        <Icon name="trophy" size={26} />
        <span class="tiny muted">امتیاز حدس‌ها</span>
      </div>
      <div class="side">
        <Avatar user={session.partner} size={48} />
        <b class="pts num">{fa(theirScore)}</b>
        <span class="muted tiny">{session.partner.name}</span>
      </div>
    </section>
  {/if}

  <a href="/play/know-me" class="card game tap g1">
    <IconTile icon="target" tone="rose" size={56} class="g-icon" />
    <span class="grow">
      <b>چقدر من را می‌شناسی؟</b>
      <span class="small">به سؤال درباره خودت جواب بده؛ {session.partner?.name ?? 'پارتنرت'} باید حدس بزند.</span>
    </span>
    {#if toGuess}<span class="badge num">{fa(toGuess)}</span>{/if}
  </a>

  <a href="/play/questions" class="card game tap g2">
    <IconTile icon="chats-circle" tone="sky" size={56} class="g-icon" />
    <span class="grow">
      <b>گفت‌وگوهای عمیق</b>
      <span class="small">از خاطرات کودکی تا آرزوهای آینده؛ هر سؤال را می‌شود رد کرد.</span>
    </span>
  </a>

  <a href="/play/cards" class="card game tap g3">
    <IconTile icon="cards-three" tone="butter" size={56} class="g-icon" />
    <span class="grow">
      <b>کارت‌های دونفره</b>
      <span class="small">روی یک گوشی، بدون اینترنت. چالش‌های خنده‌دار و سؤال‌های غیرمنتظره.</span>
    </span>
  </a>

  <section class="card stack-s">
    <div class="between">
      <h2 class="row" style="font-size: 16px; gap: 6px"><Icon name="trophy" size={20} /> جایزه‌های توافقی</h2>
    </div>
    <p class="muted small">برنده بازی‌ها چه چیزی می‌گیرد؟ با هم تصمیم بگیرید؛ فقط چیزهایی که هر دو دوست دارید.</p>
    {#if rewards.data?.length}
      <div class="list">
        {#each rewards.data as r (r.id)}
          <div class="list-item">
            <Icon name="star" size={18} weight="fill" class="reward-star" /><span class="grow">{r.title}</span>
            <button class="icon-btn sm plain" onclick={() => delReward(r.id)} aria-label="حذف"><Icon name="close" size={16} /></button>
          </div>
        {/each}
      </div>
    {:else}
      <div class="chips wrap">
        {#each rewardIdeas as t}<button class="chip" onclick={() => addReward(t)}>+ {t}</button>{/each}
      </div>
    {/if}
    <form class="row" onsubmit={(e) => { e.preventDefault(); addReward(); }}>
      <input class="input grow" bind:value={newReward} placeholder="جایزه دلخواه…" maxlength="80" />
      <button class="btn" disabled={!newReward.trim()} aria-label="افزودن"><Icon name="plus" size={18} /></button>
    </form>
  </section>
</div>

<style>
  .score { display: flex; align-items: center; justify-content: space-around; padding: 18px; }
  .side { display: flex; flex-direction: column; align-items: center; gap: 4px; }
  .pts { font-size: 26px; line-height: 1.2; }
  .vs { display: flex; flex-direction: column; align-items: center; gap: 4px; color: var(--accent); }
  .game { display: flex; gap: 14px; align-items: center; color: inherit; position: relative; border: 0; }
  .game .grow { display: flex; flex-direction: column; gap: 2px; }
  .game b { font-size: 16px; }
  .game .small { color: var(--ink-2); }
  .game :global(.g-icon) { box-shadow: 0 0 0 4px rgb(255 255 255 / .5); }
  :global(.reward-star) { color: var(--accent); }
  .g1 { background: linear-gradient(135deg, var(--surface), color-mix(in srgb, var(--brand-soft) 80%, var(--surface))); }
  .g2 { background: linear-gradient(135deg, var(--surface), color-mix(in srgb, #9fb8d6 28%, var(--surface))); }
  .g3 { background: linear-gradient(135deg, var(--surface), color-mix(in srgb, #d9bf86 30%, var(--surface))); }
  .badge { position: absolute; top: 12px; inset-inline-end: 12px; min-width: 24px; height: 24px; padding: 0 7px; border-radius: 99px; background: var(--bad); color: #fff; font-size: 12px; font-weight: 800; display: grid; place-items: center; }
</style>
