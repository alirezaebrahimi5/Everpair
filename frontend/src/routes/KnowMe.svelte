<script>
  // "How well do you know me?" — asynchronous: answer about yourself whenever, your partner guesses later.
  import Icon from '../components/Icon.svelte';
  import Empty from '../components/Empty.svelte';
  import { api } from '../lib/api.js';
  import { session, query, back, invalidate, mutate, toast, toastError } from '../lib/state.svelte.js';
  import { fa } from '../lib/format.js';
  import IconTile from '../components/IconTile.svelte';

  const gs = query('/games/state');
  const pending = $derived(gs.data?.to_guess ?? []);
  let tab = $state('ask');
  $effect(() => {
    if (pending.length && tab === 'ask' && !asked) tab = 'guess';
  });

  // ---- ask ----
  let q = $state(null);
  let answer = $state(-1);
  let asked = $state(0);
  async function loadQuestion() {
    answer = -1;
    try {
      q = await api.get(`/games/question${q ? `?exclude=${q.id}` : ''}`);
    } catch (e) {
      toastError(e);
    }
  }
  loadQuestion();

  async function send() {
    try {
      await api.post('/games/rounds', { question_id: q.id, answer });
      asked++;
      toast(`فرستاده شد؛ ${session.partner.name} باید حدس بزند`, { type: 'success' });
      invalidate('/games');
      loadQuestion();
    } catch (e) {
      toastError(e);
    }
  }

  // ---- guess ----
  let guess = $state(-1);
  let result = $state(null);
  const current = $derived(pending[0]);

  async function submitGuess(i) {
    guess = i;
    try {
      result = await api.post(`/games/rounds/${current.id}/guess`, { guess: i });
      if (navigator.vibrate) navigator.vibrate(result.correct ? 30 : [20, 60, 20]);
    } catch (e) {
      toastError(e);
    }
  }
  function nextGuess() {
    const done = current.id;
    mutate('/games/state', (d) => ({ ...d, to_guess: d.to_guess.filter((r) => r.id !== done) }));
    result = null;
    guess = -1;
    invalidate('/games');
  }
</script>

<div class="page bare">
  <div class="page-head">
    <button class="icon-btn" onclick={() => back('/play')} aria-label="بازگشت"><Icon name="back" /></button>
    <h1 class="grow">چقدر من را می‌شناسی؟</h1>
  </div>

  {#if !session.partner}
    <Empty icon="target" tone="sky" title="این بازی دونفره است" text="پارتنرت را دعوت کن تا شروع کنید.">
      <a class="btn" href="/settings">دعوت پارتنر</a>
    </Empty>
  {:else}
    <div class="segmented" style="margin-bottom: 18px">
      <button class:on={tab === 'ask'} onclick={() => (tab = 'ask')}>درباره من بپرس</button>
      <button class:on={tab === 'guess'} onclick={() => (tab = 'guess')}>حدس بزن {#if pending.length}<span class="dot num">{fa(pending.length)}</span>{/if}</button>
      <button class:on={tab === 'results'} onclick={() => (tab = 'results')}>نتایج</button>
    </div>

    {#if tab === 'ask'}
      {#if q}
        {#key q.id}
          <div class="card qcard fade-in stack">
            <span class="muted small">جواب درست را فقط تو می‌دانی…</span>
            <h2>{q.text}</h2>
            <div class="options">
              {#each q.options as o, i}
                <button class="opt" class:on={answer === i} onclick={() => (answer = i)}>{o}</button>
              {/each}
            </div>
            <div class="row">
              <button class="btn grow" disabled={answer < 0} onclick={send}>بفرست برای {session.partner.name}</button>
              <button class="btn soft" onclick={loadQuestion} aria-label="سؤال دیگر"><Icon name="refresh" size={18} /></button>
            </div>
          </div>
        {/key}
      {/if}
      {#if gs.data?.waiting?.length}
        <p class="muted small center" style="margin-top: 14px">{fa(gs.data.waiting.length)} سؤال منتظر حدس {session.partner.name} است.</p>
      {/if}
    {:else if tab === 'guess'}
      {#if current}
        {#key current.id}
          <div class="card qcard fade-in stack">
            <span class="muted small">{session.partner.name} جواب داده. حدس تو؟</span>
            <h2>{current.question.text}</h2>
            <div class="options">
              {#each current.question.options as o, i}
                <button
                  class="opt"
                  class:on={guess === i && !result}
                  class:right={result && i === result.answer}
                  class:wrong={result && guess === i && !result.correct}
                  disabled={!!result}
                  onclick={() => submitGuess(i)}>{o}</button>
              {/each}
            </div>
            {#if result}
              <div class="verdict fade-in" class:ok={result.correct}>
                <Icon name={result.correct ? 'confetti' : 'smiley-meh'} size={20} />
                {result.correct ? 'درست حدس زدی! یک امتیاز گرفتی.' : `نه! جوابش «${current.question.options[result.answer]}» بود. یک بهانه خوب برای گپ زدن.`}
              </div>
              <button class="btn" onclick={nextGuess}>{pending.length > 1 ? 'سؤال بعدی' : 'تمام'}</button>
            {/if}
          </div>
        {/key}
      {:else}
        <Empty icon="clock" tone="butter" title="فعلاً سؤالی برای حدس نیست" text="وقتی {session.partner.name} به سؤالی جواب بدهد، اینجا ظاهر می‌شود. تا آن موقع، تو برایش سؤال بفرست!">
          <button class="btn" onclick={() => (tab = 'ask')}>درباره من بپرس</button>
        </Empty>
      {/if}
    {:else}
      {#if gs.data?.recent?.length}
        <div class="card list">
          {#each gs.data.recent as r (r.id)}
            <div class="list-item">
              <IconTile icon={r.correct ? 'check-circle' : 'x-circle'} tone={r.correct ? 'mint' : 'rose'} size={40} />
              <span class="grow">
                <b class="small">{r.question.text}</b>
                <span class="muted tiny" style="display:block">
                  {r.guesser_id === session.me.id ? 'حدس تو' : `حدس ${session.partner.name}`}: {r.question.options[r.guess]}
                  {#if !r.correct}، جواب: {r.question.options[r.answer]}{/if}
                </span>
              </span>
            </div>
          {/each}
        </div>
      {:else}
        <Empty icon="trophy" tone="butter" title="هنوز نتیجه‌ای نیست" text="بعد از اولین حدس‌ها، نتیجه‌ها اینجا می‌آیند." />
      {/if}
    {/if}
  {/if}
</div>

<style>
  .qcard { padding: 22px; }
  .qcard h2 { font-size: 20px; line-height: 1.6; }
  .options { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
  .opt {
    min-height: 64px; padding: 10px; border-radius: 16px; border: 2px solid var(--line); background: var(--surface);
    font-weight: 700; font-size: 14.5px; cursor: pointer; transition: all .15s var(--ease);
  }
  .opt:active { transform: scale(.97); }
  .opt.on { border-color: var(--brand); background: var(--brand-soft); color: var(--brand); }
  .opt.right { border-color: var(--good); background: color-mix(in srgb, var(--good) 15%, var(--surface)); color: var(--good); }
  .opt.wrong { border-color: var(--bad); background: color-mix(in srgb, var(--bad) 12%, var(--surface)); color: var(--bad); }
  .opt:disabled { cursor: default; }
  .verdict { display: flex; gap: 8px; align-items: center; padding: 12px 14px; border-radius: 14px; background: var(--surface-2); font-weight: 700; }
  .verdict.ok { background: color-mix(in srgb, var(--good) 15%, transparent); color: var(--good); }
  .dot { background: var(--bad); color: #fff; font-size: 11px; border-radius: 99px; padding: 0 6px; margin-inline-start: 4px; }
</style>
