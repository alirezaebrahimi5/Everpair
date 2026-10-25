<script>
  // Pass-and-play cards on one phone. Fully local, so it works offline once the app is cached.
  import Icon from '../components/Icon.svelte';
  import ProBadge from '../components/ProBadge.svelte';
  import { session, back, isPro, openPaywall } from '../lib/state.svelte.js';
  import { fa } from '../lib/format.js';
  import IconTile from '../components/IconTile.svelte';

  const decks = {
    truth: {
      title: 'حقیقت', icon: 'eye', tone: 'lilac',
      cards: [
        'خجالت‌آورترین لحظه‌ای که جلوی من داشتی کدام بود؟',
        'اولین باری که فهمیدی از من خوشت می‌آید کی بود؟',
        'کدام عادت من را یواشکی دوست داری؟',
        'یک چیزی که هیچ‌وقت به من نگفتی ولی دوست داشتی بگویی؟',
        'بهترین هدیه‌ای که تا حالا گرفتی چه بود؟',
        'اگر یک روز جای من بودی، اولین کارت چه بود؟',
        'کدام خاطره‌مان را بیشتر از همه برای دیگران تعریف می‌کنی؟',
        'یک چیز کوچک که امروز حالت را خوب کرد؟',
        'از کدام کار من بیشتر از همه خنده‌ات می‌گیرد؟',
        'اگر می‌توانستی یک مهارت من را داشته باشی، کدام بود؟',
        'کدام آهنگ تو را یاد من می‌اندازد؟',
        'بزرگ‌ترین ترس کودکی‌ات چه بود؟',
      ],
    },
    dare: {
      title: 'چالش', icon: 'lightning', tone: 'peach', pro: true,
      cards: [
        'با لهجه یک شهر دیگر از من تعریف کن.',
        'یک دقیقه بدون خندیدن به چشم‌های من نگاه کن.',
        'آهنگ موردعلاقه‌ام را با صدای بلند بخوان.',
        'یک شعر سه‌خطی فی‌البداهه درباره من بساز.',
        'ادای اولین دیدارمان را دربیاور.',
        'با چشم بسته پرتره من را بکش.',
        'سه تعریف از من بکن که تا حالا نکرده‌ای.',
        'یک رقص ده‌ثانیه‌ای خنده‌دار اجرا کن.',
        'برنامه دیت بعدی را همین الان در ۳۰ ثانیه تعریف کن.',
        'یک پیام عاشقانه برایم بنویس و بلند بخوان.',
        'تقلید صدای یک حیوان را کن تا من حدس بزنم.',
        'برای من یک لقب جدید و بامزه انتخاب کن.',
      ],
    },
    pick: {
      title: 'این یا آن', icon: 'scales', tone: 'mint', pro: true,
      cards: [
        'کوه یا دریا؟', 'صبحانه مفصل یا شام مفصل؟', 'فیلم ترسناک یا کمدی؟', 'چای یا قهوه؟',
        'سفر با برنامه یا بی‌برنامه؟', 'طلوع یا غروب؟', 'کتاب کاغذی یا صوتی؟', 'مهمانی شلوغ یا شام دونفره؟',
        'تابستان یا زمستان؟', 'پیتزا یا کباب؟', 'گربه یا سگ؟', 'پیاده‌روی یا دوچرخه؟',
      ],
    },
  };

  let deckKey = $state(null);
  let order = $state([]);
  let i = $state(0);
  let flipped = $state(false);
  let turn = $state(0);
  let scores = $state([0, 0]);

  const players = [session.me?.name ?? 'نفر اول', session.partner?.name ?? 'نفر دوم'];

  function shuffle(n) {
    const a = Array.from({ length: n }, (_, k) => k);
    for (let k = n - 1; k > 0; k--) {
      const j = Math.floor(Math.random() * (k + 1));
      [a[k], a[j]] = [a[j], a[k]];
    }
    return a;
  }

  function start(k) {
    deckKey = k;
    order = shuffle(decks[k].cards.length);
    i = 0;
    flipped = false;
  }

  function next(done) {
    if (done) scores[turn]++;
    flipped = false;
    turn = 1 - turn;
    setTimeout(() => (i = (i + 1) % order.length), 160);
  }
</script>

<div class="page bare">
  <div class="page-head">
    <button class="icon-btn" onclick={() => (deckKey ? (deckKey = null) : back('/play'))} aria-label="بازگشت"><Icon name="back" /></button>
    <h1 class="grow">کارت‌های دونفره</h1>
  </div>

  {#if !deckKey}
    <div class="stack">
      <p class="ink-2 small">گوشی را بین خودتان دست‌به‌دست کنید. نوبت هر کس که شد، کارت را برگرداند. هر کارت را می‌شود رد کرد.</p>
      {#each Object.entries(decks) as [k, d]}
        <button class="card deck tap" onclick={() => (d.pro && !isPro() ? openPaywall('cards') : start(k))}>
          <IconTile icon={d.icon} tone={d.tone} size={52} />
          <span class="grow"><b>{d.title}</b> {#if d.pro && !isPro()}<ProBadge />{/if}<br /><span class="muted small">{fa(d.cards.length)} کارت</span></span>
          <Icon name="forward" size={20} />
        </button>
      {/each}
    </div>
  {:else}
    <div class="game">
      <div class="players">
        {#each players as p, k}
          <div class="player" class:on={turn === k}>
            <span>{p}</span><b class="num">{fa(scores[k])}</b>
          </div>
        {/each}
      </div>

      <button class="flip" class:flipped onclick={() => (flipped = true)} aria-label="برگرداندن کارت">
        <div class="face front">
          <IconTile icon={decks[deckKey].icon} tone="glass" size={84} radius={30} />
          <b>نوبت {players[turn]}</b>
          <span class="small">برای دیدن کارت بزن</span>
        </div>
        <div class="face back-face">
          <p>{decks[deckKey].cards[order[i]]}</p>
        </div>
      </button>

      <div class="row">
        <button class="btn grow" disabled={!flipped} onclick={() => next(true)}><Icon name="check" size={18} /> انجام شد</button>
        <button class="btn soft" disabled={!flipped} onclick={() => next(false)}>رد</button>
      </div>
    </div>
  {/if}
</div>

<style>
  .deck { display: flex; align-items: center; gap: 14px; text-align: start; border: 0; cursor: pointer; width: 100%; }
  .game { display: flex; flex-direction: column; gap: 18px; }
  .players { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
  .player { display: flex; justify-content: space-between; align-items: center; padding: 10px 14px; border-radius: 14px; background: var(--surface); border: 2px solid transparent; font-weight: 700; transition: all .2s; }
  .player.on { border-color: var(--brand); background: var(--brand-soft); }
  .player b { font-size: 20px; }
  .flip { position: relative; height: min(56dvh, 420px); border: 0; padding: 0; background: none; perspective: 1200px; cursor: pointer; }
  .face {
    position: absolute; inset: 0; border-radius: var(--radius-l); backface-visibility: hidden;
    display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 8px; padding: 28px;
    transition: transform .55s var(--ease); box-shadow: var(--shadow-l);
  }
  .front { background: linear-gradient(150deg, var(--brand), var(--accent)); color: var(--brand-ink); }
  .back-face { background: var(--surface); transform: rotateY(180deg); }
  .flipped .front { transform: rotateY(-180deg); }
  .flipped .back-face { transform: rotateY(0); }
  .front b { font-size: 20px; }
  .back-face p { font-size: 22px; font-weight: 800; line-height: 1.8; text-align: center; }
</style>
