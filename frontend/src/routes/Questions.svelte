<script>
  import Icon from '../components/Icon.svelte';
  import { api } from '../lib/api.js';
  import ProBadge from '../components/ProBadge.svelte';
  import { query, back, invalidate, toast, toastError, openPaywall } from '../lib/state.svelte.js';
  import { fa } from '../lib/format.js';
  import IconTile from '../components/IconTile.svelte';

  const cats = query('/questions/categories');
  const favs = query('/questions/favorites');
  const tones = ['butter', 'peach', 'lilac', 'sky', 'mint', 'rose'];
  let cat = $state(null); // null = picker, '' = all categories
  let q = $state(null);
  let count = $state(0);

  async function next(exclude = q?.id) {
    try {
      q = await api.get(`/questions/next?cat=${cat ?? ''}${exclude ? `&exclude=${exclude}` : ''}`);
    } catch (e) {
      toastError(e);
    }
  }

  function start(c) {
    cat = c;
    q = null;
    count = 0;
    next('');
  }

  async function log(status) {
    const id = q.id;
    if (status !== 'fav') {
      count++;
      next(id);
    }
    try {
      await api.post(`/questions/${id}/log`, { status });
      if (status === 'fav') toast('به سؤال‌های محبوب اضافه شد', { type: 'success' });
      invalidate('/questions');
    } catch (e) {
      toastError(e);
    }
  }

  function stop() {
    cat = null;
    q = null;
  }
</script>

<div class="page bare">
  <div class="page-head">
    <button class="icon-btn" onclick={() => (cat !== null ? stop() : back('/play'))} aria-label="بازگشت"><Icon name="back" /></button>
    <h1 class="grow">گفت‌وگوهای عمیق</h1>
  </div>

  {#if cat === null}
    <div class="stack">
      <p class="ink-2 small">یک دسته را انتخاب کنید. هر کدام می‌توانید هر سؤالی را بدون توضیح رد کنید؛ اینجا قرار است حال خوب بسازد، نه فشار.</p>
      <button class="card random tap" onclick={() => start('')}>
        <IconTile icon="dice-five" tone="butter" />
        <span class="grow"><b>سؤال تصادفی</b><br /><span class="small muted">از همه دسته‌ها</span></span>
        <Icon name="forward" size={20} />
      </button>
      <div class="cats">
        {#each cats.data ?? [] as c, i (c.key)}
          <button class="card cat tap" class:locked={c.locked} onclick={() => (c.locked ? openPaywall('questions') : start(c.key))}>
            <IconTile icon={c.icon} tone={tones[i % tones.length]} size={40} />
            <b>{c.title}</b>
            {#if c.locked}<ProBadge />{/if}
            <span class="depth" aria-label="عمق {c.depth} از ۳">{#each [1, 2, 3] as d}<i class:on={d <= c.depth}></i>{/each}</span>
            <div class="bar"><i style:width="{(c.discussed / c.total) * 100}%"></i></div>
            <span class="tiny muted">{fa(c.discussed)} از {fa(c.total)}</span>
          </button>
        {/each}
      </div>
      {#if favs.data?.length}
        <section class="stack-s">
          <div class="section-title"><h2 class="row" style="gap:6px"><Icon name="heart" size={18} weight="fill" /> سؤال‌های محبوب شما</h2></div>
          <div class="card list">
            {#each favs.data as f (f.id)}<div class="list-item small">{f.text}</div>{/each}
          </div>
        </section>
      {/if}
    </div>
  {:else if q}
    <div class="session">
      {#key q.id}
        <div class="qcard card fade-in">
          <span class="muted small">سؤال {fa(count + 1)}</span>
          <p class="question">{q.text}</p>
        </div>
      {/key}
      <div class="actions">
        <button class="btn block" onclick={() => log('discussed')}><Icon name="check" size={18} /> حرفش را زدیم، بعدی</button>
        <div class="row">
          <button class="btn soft grow" onclick={() => log('skipped')}><Icon name="skip" size={16} /> رد کردن</button>
          <button class="btn soft" onclick={() => log('fav')} aria-label="ذخیره در محبوب‌ها"><Icon name="heart" size={18} /></button>
        </div>
        <button class="btn ghost" onclick={stop}>کافی است برای امشب</button>
      </div>
    </div>
  {/if}
</div>

<style>
  .random { display: flex; align-items: center; gap: 12px; text-align: start; border: 0; cursor: pointer; width: 100%; }
  .cats { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
  .cat { display: flex; flex-direction: column; align-items: flex-start; gap: 4px; text-align: start; border: 0; cursor: pointer; }
  .cat.locked { opacity: .8; }
  .cat b { font-size: 14px; line-height: 1.5; min-height: 42px; }
  .depth { display: flex; gap: 3px; }
  .depth i { width: 7px; height: 7px; border-radius: 50%; background: var(--line); }
  .depth i.on { background: var(--accent); }
  .bar { width: 100%; height: 5px; border-radius: 9px; background: var(--surface-2); overflow: hidden; }
  .bar i { display: block; height: 100%; background: var(--brand); border-radius: 9px; }
  .session { display: flex; flex-direction: column; gap: 18px; min-height: calc(100dvh - 140px); }
  .qcard { flex: 1; display: flex; flex-direction: column; justify-content: center; gap: 12px; padding: 32px 24px; min-height: 280px;
    background: linear-gradient(160deg, var(--surface), var(--brand-soft)); }
  .question { font-size: 23px; font-weight: 800; line-height: 1.75; }
  .actions { display: flex; flex-direction: column; gap: 8px; }
</style>
