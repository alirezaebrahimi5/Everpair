<script>
  // The daily assistant brief: cards built on the server from moods, occasions, plans,
  // memories and interests. Each card shows why it was suggested.
  import Icon from './Icon.svelte';
  import IconTile from './IconTile.svelte';
  import MoodCheckin from './MoodCheckin.svelte';
  import PlanForm from './PlanForm.svelte';
  import { api, fileUrl } from '../lib/api.js';
  import ProBadge from './ProBadge.svelte';
  import { session, query, toast, openPaywall } from '../lib/state.svelte.js';
  import { moods, comfortLabel, comfortIcon } from '../lib/constants.js';

  const brief = query('/assistant/today');
  const cards = $derived(brief.data?.cards ?? []);

  let checkinOpen = $state(false);
  let checkinMood = $state(0);
  let planOpen = $state(false);
  let planIdea = $state(null);
  let msgIdx = $state(0);

  function checkin(v) {
    checkinMood = v;
    checkinOpen = true;
  }

  const logUsed = (key) => api.post('/assistant/feedback', { key, action: 'used' }).catch(() => {});

  async function copy(opt) {
    try {
      await navigator.clipboard.writeText(opt.text);
      toast('کپی شد؛ برایش بفرست', { type: 'success' });
      logUsed(opt.key);
    } catch {
      toast(opt.text);
    }
  }

  async function share(opt) {
    if (!navigator.share) return copy(opt);
    try {
      await navigator.share({ text: opt.text });
      logUsed(opt.key);
    } catch {}
  }
</script>

<section class="stack-s">
  <div class="section-title">
    <h2 class="row" style="gap: 6px"><Icon name="sparkle" size={20} /> دستیار امروز</h2>
    <a href="/mood">حال و هوا</a>
  </div>

  {#if brief.loading && !brief.data}
    <div class="skeleton" style="height: 180px"></div>
    <div class="skeleton" style="height: 120px"></div>
  {/if}

  {#each cards as c (c.key)}
    {#if c.type === 'checkin'}
      <article class="card checkin fade-in">
        <b>{c.title}</b>
        <div class="moods">
          {#each moods as m}
            <button class="mood" onclick={() => checkin(m.v)} aria-label={m.label}>
              <IconTile icon={m.icon} tone={m.tone} size={46} radius={16} />
              <span>{m.label}</span>
            </button>
          {/each}
        </div>
        <span class="muted tiny">{c.text}</span>
      </article>
    {:else if c.type === 'message'}
      {@const opt = c.options[msgIdx % c.options.length]}
      <article class="card message fade-in">
        <div class="row">
          <IconTile icon={c.icon} tone="glass" size={40} />
          <div class="grow">
            <b>{c.title}</b>
            <div class="why tiny">{c.reason}</div>
          </div>
        </div>
        {#key opt.key}<p class="sentence fade-in">«{opt.text}»</p>{/key}
        <div class="row">
          <button class="btn hero-btn sm grow" onclick={() => share(opt)}><Icon name="paper-plane-tilt" size={16} /> بفرست</button>
          <button class="btn sm glass" onclick={() => copy(opt)}><Icon name="copy" size={16} /> کپی</button>
          {#if c.options.length > 1}
            <button class="btn sm glass" onclick={() => msgIdx++} aria-label="جمله دیگر"><Icon name="refresh" size={16} /></button>
          {:else if c.locked}
            <button class="btn sm glass" onclick={() => openPaywall('assistant')} aria-label="جمله‌های بیشتر با پرو"><Icon name="crown-simple" size={16} /> بیشتر</button>
          {/if}
        </div>
      </article>
    {:else if c.type === 'locked'}
      <button class="card locked fade-in" onclick={() => openPaywall('assistant')}>
        <IconTile icon={c.icon} tone={c.tone} size={48} />
        <span class="grow stack-s">
          <span class="row" style="gap: 8px"><b>{c.title}</b><ProBadge /></span>
          <span class="small ink-2">{c.text}</span>
          <span class="btn sm unlock"><Icon name="crown-simple" size={15} weight="fill" /> باز کردن با پرو</span>
        </span>
      </button>
    {:else}
      <article class="card item fade-in {c.type}">
        {#if c.type === 'gift' && c.data?.image_id}
          <img class="thumb" src={fileUrl(c.data.image_id)} alt="" loading="lazy" />
        {:else if c.type === 'throwback' && c.data?.cover}
          <img class="thumb" src={fileUrl(c.data.cover)} alt="" loading="lazy" />
        {:else}
          <IconTile icon={c.icon} tone={c.tone} size={48} />
        {/if}
        <div class="grow stack-s body">
          <b>{c.title}</b>
          {#if c.text}<p class="small ink-2 clamp-3">{c.text}</p>{/if}
          {#if c.data?.note}<p class="small quote"><Icon name="quotes" size={14} /> {c.data.note}</p>{/if}
          {#if c.type === 'care' && c.data?.comforts?.length}
            <div class="chips wrap">
              {#each c.data.comforts as k}<span class="chip comfort"><Icon name={comfortIcon(k)} size={14} /> {comfortLabel(k)}</span>{/each}
            </div>
          {/if}
          {#if c.reason}<span class="tag brand reason"><Icon name="sparkles" size={12} /> {c.reason}</span>{/if}
          {#if c.type === 'date' || c.action}
            <div class="row">
              {#if c.type === 'date'}
                <button class="btn sm" onclick={() => { planIdea = c.data; planOpen = true; }}><Icon name="calendar" size={15} /> برنامه‌اش را بریز</button>
              {/if}
              {#if c.action}<a class="btn soft sm" href={c.action.href}>{c.action.label}</a>{/if}
            </div>
          {/if}
        </div>
      </article>
    {/if}
  {/each}
</section>

<MoodCheckin bind:open={checkinOpen} initialMood={checkinMood} />
<PlanForm bind:open={planOpen} idea={planIdea} />

<style>
  .checkin { display: flex; flex-direction: column; gap: 10px; }
  .moods { display: grid; grid-template-columns: repeat(5, 1fr); gap: 4px; }
  .mood { display: flex; flex-direction: column; align-items: center; gap: 4px; border: 0; background: none; cursor: pointer; font-size: 11.5px; font-weight: 700; color: var(--ink-2); transition: transform .15s var(--ease); }
  .mood:active { transform: scale(.92); }
  .message {
    display: flex; flex-direction: column; gap: 12px; border: 0;
    background: linear-gradient(150deg, var(--brand), color-mix(in srgb, var(--brand) 65%, var(--accent)));
    color: var(--brand-ink);
  }
  .why { opacity: .8; }
  .sentence { font-size: 18px; font-weight: 700; line-height: 1.9; }
  .btn.glass { background: rgb(255 255 255 / .18); color: inherit; }
  .item { display: flex; gap: 12px; align-items: flex-start; }
  .thumb { width: 64px; height: 64px; flex: none; border-radius: 16px; object-fit: cover; }
  .body b { line-height: 1.6; }
  .reason { align-self: flex-start; }
  .quote { display: flex; gap: 6px; color: var(--ink-2); border-inline-start: 3px solid var(--brand-soft); padding-inline-start: 8px; }
  .clamp-3 { display: -webkit-box; -webkit-line-clamp: 3; -webkit-box-orient: vertical; overflow: hidden; }
  .locked { display: flex; gap: 12px; align-items: flex-start; text-align: start; width: 100%; cursor: pointer; border: 1.5px dashed color-mix(in srgb, #b48a1c 45%, transparent); background: color-mix(in srgb, #b48a1c 6%, var(--surface)); }
  .unlock { align-self: flex-start; background: #b48a1c; color: #fff; }
  .comfort { height: 30px; font-size: 12px; cursor: default; }
  .item.care { background: linear-gradient(135deg, var(--surface), color-mix(in srgb, #d0646a 9%, var(--surface))); }
  .item.partner_mood { background: linear-gradient(135deg, var(--surface), color-mix(in srgb, #4a7fc0 10%, var(--surface))); }
</style>
