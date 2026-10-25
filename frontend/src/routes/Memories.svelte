<script>
  import Icon from '../components/Icon.svelte';
  import Empty from '../components/Empty.svelte';
  import MemoryForm from '../components/MemoryForm.svelte';
  import { fileUrl } from '../lib/api.js';
  import { session, route, query } from '../lib/state.svelte.js';
  import { jDate, jMonthYear, fa } from '../lib/format.js';
  import { kinds } from '../lib/constants.js';
  import UsageMeter from '../components/UsageMeter.svelte';
  import Pips from '../components/Pips.svelte';
  import Fab from '../components/Fab.svelte';

  const list = query('/memories');
  let view = $state('timeline');
  let formOpen = $state(route.query.get('new') === '1');

  // Group by Jalali month for the timeline.
  const groups = $derived.by(() => {
    const out = [];
    for (const m of list.data ?? []) {
      const key = jMonthYear(m.happened_on);
      if (!out.length || out.at(-1).key !== key) out.push({ key, items: [] });
      out.at(-1).items.push(m);
    }
    return out;
  });
  const photos = $derived((list.data ?? []).filter((m) => m.cover));

  const reactionOf = (m, uid) => m.reactions?.find((r) => r.user_id === uid);
</script>

<div class="page">
  <div class="page-head">
    <div>
      <h1>خاطرات</h1>
      <p class="sub">{list.data?.length ? `${fa(list.data.length)} لحظه ثبت‌شده` : 'دفتر خاطرات مشترک شما'}</p>
      <UsageMeter kind="memories" label="خاطره رایگان" />
    </div>
    {#if list.data?.length}
      <div class="segmented view-toggle">
        <button class:on={view === 'timeline'} onclick={() => (view = 'timeline')} aria-label="خط زمان"><Icon name="calendar" size={18} /></button>
        <button class:on={view === 'gallery'} onclick={() => (view = 'gallery')} aria-label="گالری"><Icon name="image" size={18} /></button>
      </div>
    {/if}
  </div>

  {#if list.loading && !list.data}
    <div class="stack">{#each Array(3) as _}<div class="skeleton" style="height: 120px"></div>{/each}</div>
  {:else if !list.data?.length}
    <Empty icon="camera" tone="peach" title="اولین خاطره‌تان را ثبت کنید" text="هر دیت، سفر یا لحظه کوچک؛ با عکس و چند جمله. هر دو نفر می‌توانید جداگانه حس‌تان را ثبت کنید.">
      <button class="btn" onclick={() => (formOpen = true)}><Icon name="plus" size={18} /> ثبت خاطره</button>
    </Empty>
  {:else if view === 'gallery'}
    {#if photos.length}
      <div class="gallery">
        {#each photos as m (m.id)}
          <a href="/memories/{m.id}" class="g-item fade-in">
            <img src={fileUrl(m.cover)} alt={m.title} loading="lazy" />
            {#if m.photo_count > 1}<span class="count">+{fa(m.photo_count - 1)}</span>{/if}
          </a>
        {/each}
      </div>
    {:else}
      <Empty icon="images" tone="sky" title="هنوز عکسی نیست" text="به خاطره‌هایتان عکس اضافه کنید تا گالری‌تان ساخته شود." />
    {/if}
  {:else}
    <div class="timeline">
      {#each groups as g (g.key)}
        <h2 class="month">{g.key}</h2>
        {#each g.items as m (m.id)}
          {@const mine = reactionOf(m, session.me.id)}
          {@const theirs = session.partner && reactionOf(m, session.partner.id)}
          <a href="/memories/{m.id}" class="card mem tap fade-in">
            {#if m.cover}
              <div class="cover">
                <img src={fileUrl(m.cover)} alt="" loading="lazy" />
                {#if m.photo_count > 1}<span class="count">{fa(m.photo_count)} عکس</span>{/if}
              </div>
            {/if}
            <div class="body">
              <div class="between">
                <b>{m.title}</b>
                {#if kinds[m.kind]}<span class="tag"><Icon name={kinds[m.kind].icon} size={12} /> {kinds[m.kind].label}</span>{/if}
              </div>
              <span class="muted small">{jDate(m.happened_on, { weekday: true })}{m.place ? `، ${m.place}` : ''}</span>
              {#if m.story}<p class="small ink-2 clamp-2">{m.story}</p>{/if}
              <div class="reacts small">
                <span class:empty={!mine}>تو: {#if mine}<Pips value={mine.rating} max={5} />{:else}هنوز نظر ندادی{/if}</span>
                {#if session.partner}<span class:empty={!theirs}>{session.partner.name}: {#if theirs}<Pips value={theirs.rating} max={5} />{:else}…{/if}</span>{/if}
              </div>
            </div>
          </a>
        {/each}
      {/each}
    </div>
  {/if}
</div>

<Fab onclick={() => (formOpen = true)}><Icon name="plus" size={20} /> خاطره</Fab>
<MemoryForm bind:open={formOpen} />

<style>
  .view-toggle { width: 104px; }
  .view-toggle button { height: 34px; }
  .timeline { display: flex; flex-direction: column; gap: 12px; }
  .month { font-size: 14px; color: var(--muted); margin: 10px 4px -2px; font-weight: 800; }
  .month:first-child { margin-top: 0; }
  .mem { padding: 0; overflow: hidden; color: inherit; display: block; }
  .cover { position: relative; }
  .cover img { width: 100%; aspect-ratio: 16 / 9; object-fit: cover; }
  .count { position: absolute; bottom: 10px; inset-inline-start: 10px; background: rgb(0 0 0 / .55); color: #fff; font-size: 11.5px; font-weight: 700; padding: 2px 9px; border-radius: 99px; }
  .body { padding: 14px 16px; display: flex; flex-direction: column; gap: 4px; }
  .reacts { display: flex; gap: 16px; color: var(--accent); margin-top: 4px; font-weight: 700; }
  .reacts .empty { color: var(--muted); font-weight: 500; }
  .gallery { display: grid; grid-template-columns: repeat(3, 1fr); gap: 4px; border-radius: var(--radius); overflow: hidden; }
  .g-item { position: relative; aspect-ratio: 1; }
  .g-item img { width: 100%; height: 100%; object-fit: cover; }
  .g-item .count { bottom: 6px; inset-inline-start: 6px; font-size: 10.5px; }
</style>
