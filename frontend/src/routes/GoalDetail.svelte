<script>
  import Icon from '../components/Icon.svelte';
  import IconTile from '../components/IconTile.svelte';
  import Avatar from '../components/Avatar.svelte';
  import Pips from '../components/Pips.svelte';
  import GoalForm from '../components/GoalForm.svelte';
  import GoalCheckin from '../components/GoalCheckin.svelte';
  import { api, fileUrl } from '../lib/api.js';
  import { session, query, back, navigate, invalidate, confirmDialog, toast, toastError } from '../lib/state.svelte.js';
  import { fa, jDate } from '../lib/format.js';

  let { params } = $props();
  const url = `/goals/${params.id}`;
  const res = query(url);
  const g = $derived(res.data);
  const people = $derived([session.me, session.partner].filter(Boolean));
  const milestones = [1, 5, 10, 25, 50, 100, 200];
  const nameOf = (id) => people.find((p) => p.id === id);
  const maxWeek = $derived(Math.max(g?.target ?? 1, ...(g?.weeks ?? []).flatMap((w) => Object.values(w.counts))));

  let editOpen = $state(false);
  let checkinOpen = $state(false);

  async function archive() {
    const ok = await confirmDialog({ title: 'این هدف بایگانی شود؟', body: 'ثبت‌ها می‌مانند و هر وقت خواستید دوباره فعالش می‌کنید.', confirm: 'بایگانی' });
    if (!ok) return;
    try {
      await api.patch(url, { archived: true });
      invalidate('/goals', '/assistant');
      toast('بایگانی شد');
      navigate('/goals', { replace: true });
    } catch (e) {
      toastError(e);
    }
  }

  async function remove() {
    if (!(await confirmDialog({ title: 'هدف و همه ثبت‌هایش حذف شود؟', confirm: 'حذف', danger: true }))) return;
    try {
      await api.del(url);
      invalidate('/goals', '/assistant');
      navigate('/goals', { replace: true });
    } catch (e) {
      toastError(e);
    }
  }

  async function removeCheckin(c) {
    try {
      res.data = await api.del(`${url}/checkins/${c.id}`);
      invalidate('/goals', '/assistant');
    } catch (e) {
      toastError(e);
    }
  }
</script>

<div class="page bare">
  <div class="topbar">
    <button class="icon-btn" onclick={() => back('/goals')} aria-label="بازگشت"><Icon name="back" /></button>
    {#if g}
      <div class="row">
        <button class="icon-btn" onclick={() => (editOpen = true)} aria-label="ویرایش"><Icon name="edit" size={20} /></button>
        <button class="icon-btn" onclick={archive} aria-label="بایگانی"><Icon name="flag" size={20} /></button>
        <button class="icon-btn" onclick={remove} aria-label="حذف"><Icon name="trash" size={20} /></button>
      </div>
    {/if}
  </div>

  {#if res.error}
    <p class="card center muted">{res.error.message}</p>
  {:else if !g}
    <div class="skeleton" style="height: 240px"></div>
  {:else}
    <div class="stack">
      <div class="row head">
        <IconTile icon={g.icon} tone="mint" size={60} radius={22} />
        <div class="grow">
          <h1>{g.title}</h1>
          <span class="muted small">{g.cadence === 'daily' ? 'هر روز' : `هفته‌ای ${fa(g.target)} بار`}، {fa(g.total)} ثبت</span>
        </div>
      </div>

      <section class="card stack-s">
        <h2 class="h">{g.cadence === 'daily' ? 'امروز' : 'این هفته'}</h2>
        {#each people as p (p.id)}
          {@const n = g.progress[p.id] ?? 0}
          <div class="prog">
            <Avatar user={p} size={30} />
            <div class="bar"><i style:width="{Math.min(100, (n / g.target) * 100)}%"></i></div>
            <b class="num small">{fa(n)}/{fa(g.target)}</b>
          </div>
        {/each}
        {#if g.done_today[session.me.id]}
          <span class="tag good" style="align-self:flex-start"><Icon name="check" size={12} /> امروز ثبت کرده‌ای</span>
        {:else}
          <button class="btn" onclick={() => (checkinOpen = true)}><Icon name="check" size={18} /> انجام دادم</button>
        {/if}
      </section>

      <section class="card stack-s">
        <h2 class="h">هشت هفته اخیر</h2>
        <div class="chart" role="img" aria-label="نمودار هشت هفته">
          {#each g.weeks as w (w.start)}
            <div class="col">
              <div class="bars">
                {#each people as p (p.id)}
                  <i class:me={p.id === session.me.id} style:height="{((w.counts[p.id] ?? 0) / maxWeek) * 100}%"></i>
                {/each}
              </div>
              <span class="dn">{jDate(w.start, { year: false }).split(' ')[0]}</span>
            </div>
          {/each}
        </div>
        <div class="legend tiny">
          {#each people as p (p.id)}<span><i class:me={p.id === session.me.id}></i> {p.id === session.me.id ? 'تو' : p.name}</span>{/each}
        </div>
      </section>

      <section class="card stack-s">
        <h2 class="h">نقطه‌های عطف <span class="muted small">({fa(g.together)} جلسه با هم)</span></h2>
        <div class="medals">
          {#each milestones as m}
            <span class="medal" class:on={g.together >= m}><Icon name="medal" size={20} /><b class="num">{fa(m)}</b></span>
          {/each}
        </div>
        {#if g.next_milestone}
          <span class="small ink-2">{fa(g.next_milestone - g.together)} جلسه دیگر که هر دو انجام دهید تا نشان {fa(g.next_milestone)}.</span>
        {/if}
      </section>

      {#if g.checkins?.length}
        <section class="stack-s">
          <div class="section-title"><h2>ثبت‌ها</h2></div>
          <div class="card list">
            {#each g.checkins as c (c.id)}
              <div class="list-item ci">
                <Avatar user={nameOf(c.user_id)} size={32} />
                <div class="grow stack-s">
                  <div class="between">
                    <span class="small"><b>{c.user_id === session.me.id ? 'تو' : nameOf(c.user_id)?.name}</b> <span class="muted">{jDate(c.day, { year: false })}</span></span>
                    {#if c.rating}<Pips value={c.rating} max={5} size={11} />{/if}
                  </div>
                  {#if c.note}<p class="small ink-2">{c.note}</p>{/if}
                  {#if c.photo_id}<img src={fileUrl(c.photo_id)} alt="" loading="lazy" class="photo" />{/if}
                </div>
                {#if c.user_id === session.me.id}
                  <button class="icon-btn sm plain" onclick={() => removeCheckin(c)} aria-label="حذف ثبت"><Icon name="trash" size={16} /></button>
                {/if}
              </div>
            {/each}
          </div>
        </section>
      {/if}
    </div>
  {/if}
</div>

<GoalForm bind:open={editOpen} goal={g} onsaved={(x) => (res.data = x)} />
<GoalCheckin bind:open={checkinOpen} goal={g} onsaved={(x) => (res.data = x)} />

<style>
  .topbar { display: flex; justify-content: space-between; margin-bottom: 14px; }
  .head h1 { font-size: 22px; }
  .h { font-size: 15px; }
  .prog { display: flex; align-items: center; gap: 10px; }
  .bar { flex: 1; height: 10px; border-radius: 9px; background: var(--surface-2); overflow: hidden; }
  .bar i { display: block; height: 100%; background: #3f9467; border-radius: 9px; transition: width .4s var(--ease); }
  .chart { display: grid; grid-template-columns: repeat(8, 1fr); gap: 6px; height: 110px; align-items: end; }
  .col { display: flex; flex-direction: column; align-items: center; gap: 4px; height: 100%; }
  .bars { flex: 1; width: 100%; display: flex; align-items: flex-end; justify-content: center; gap: 3px; }
  .bars i { width: 40%; max-width: 12px; min-height: 3px; border-radius: 6px 6px 3px 3px; background: color-mix(in srgb, #3f9467 45%, var(--surface)); }
  .bars i.me, .legend i.me { background: #3f9467; }
  .dn { font-size: 10px; color: var(--muted); }
  .legend { display: flex; gap: 14px; color: var(--ink-2); }
  .legend i { display: inline-block; width: 10px; height: 10px; border-radius: 3px; vertical-align: middle; margin-inline-end: 4px; background: color-mix(in srgb, #3f9467 45%, var(--surface)); }
  .medals { display: flex; flex-wrap: wrap; gap: 8px; }
  .medal { display: inline-flex; align-items: center; gap: 4px; padding: 6px 10px; border-radius: 99px; background: var(--surface-2); color: var(--muted); font-size: 13px; }
  .medal.on { background: color-mix(in srgb, #b48a1c 16%, var(--surface)); color: #9a7414; }
  .ci { align-items: flex-start; }
  .photo { border-radius: 12px; max-height: 180px; width: 100%; object-fit: cover; }
</style>
