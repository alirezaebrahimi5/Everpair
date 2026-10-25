<script>
  import Icon from '../components/Icon.svelte';
  import IdeaCard from '../components/IdeaCard.svelte';
  import PlanForm from '../components/PlanForm.svelte';
  import MemoryForm from '../components/MemoryForm.svelte';
  import Sheet from '../components/Sheet.svelte';
  import DateField from '../components/DateField.svelte';
  import Empty from '../components/Empty.svelte';
  import { api } from '../lib/api.js';
  import { session, route, navigate, query, mutate, invalidate, confirmDialog, toast, toastError } from '../lib/state.svelte.js';
  import { budgets, kinds, occasionKinds, occasionKindBy } from '../lib/constants.js';
  import { jDate, relDays, daysBetween, fa } from '../lib/format.js';
  import { todayIso } from '../lib/jalali.js';
  import { upcoming } from '../lib/occasions.js';
  import UsageMeter from '../components/UsageMeter.svelte';
  import IconTile from '../components/IconTile.svelte';
  import Fab from '../components/Fab.svelte';

  const tabs = [
    { key: 'ideas', label: 'ایده‌ها' },
    { key: 'plans', label: 'برنامه‌ها' },
    { key: 'occasions', label: 'مناسبت‌ها' },
  ];
  let tab = $state(tabs.some((t) => t.key === route.query.get('tab')) ? route.query.get('tab') : 'ideas');
  function setTab(t) {
    tab = t;
    navigate(`/plan?tab=${t}`, { replace: true });
  }

  // ---- ideas ----
  let budget = $state(-1);
  let setting = $state('');
  let kind = $state('');
  let savedOnly = $state(false);
  let shuffle = $state(0);
  const ideasUrl = $derived(`/suggest/ideas?limit=60&budget=${budget}&setting=${setting}&kind=${kind}${shuffle ? `&shuffle=${shuffle}` : ''}`);
  const ideas = $derived(tab === 'ideas' ? query(ideasUrl) : null);
  const shownIdeas = $derived((ideas?.data ?? []).filter((i) => !savedOnly || i.saved));

  async function toggleSave(idea) {
    const action = idea.saved ? 'clear' : 'save';
    mutate(ideasUrl, (d) => d.map((x) => (x.id === idea.id ? { ...x, saved: !idea.saved } : x)));
    try {
      await api.post(`/ideas/${idea.id}/feedback`, { action });
      if (action === 'save') toast('ذخیره شد؛ پارتنرت هم می‌بیند', { type: 'success' });
    } catch (e) {
      toastError(e);
    }
  }

  // ---- plans ----
  const plans = $derived(tab === 'plans' ? query('/plans') : null);
  let planOpen = $state(false);
  let planIdea = $state(null);
  let planEditing = $state(null);
  let memOpen = $state(false);
  let memPlan = $state(null);

  function newPlan(idea = null) {
    planIdea = idea;
    planEditing = null;
    planOpen = true;
  }
  function editPlan(p) {
    planEditing = p;
    planIdea = null;
    planOpen = true;
  }
  function donePlan(p) {
    memPlan = p;
    memOpen = true;
  }
  async function removePlan(p) {
    if (!(await confirmDialog({ title: 'این برنامه لغو شود؟', body: p.title, confirm: 'لغو برنامه', danger: true }))) return;
    mutate('/plans', (d) => d.filter((x) => x.id !== p.id));
    try {
      await api.del(`/plans/${p.id}`);
      invalidate('/suggest');
    } catch (e) {
      toastError(e);
      invalidate('/plans');
    }
  }

  // ---- occasions ----
  const occasions = query('/occasions');
  const allOccasions = $derived(upcoming(occasions.data ?? [], session));
  let occOpen = $state(false);
  let occ = $state({ id: null, title: '', kind: 'birthday', date: '', yearly: true, secret: false });

  function newOccasion() {
    occ = { id: null, title: '', kind: 'anniversary', date: '', yearly: true, secret: false };
    occOpen = true;
  }
  function editOccasion(o) {
    if (o.implicit) return navigate('/settings');
    occ = { ...o };
    occOpen = true;
  }
  async function saveOccasion() {
    try {
      const body = { title: occ.title, kind: occ.kind, date: occ.date, yearly: occ.yearly, secret: occ.secret };
      if (occ.id) await api.patch(`/occasions/${occ.id}`, body);
      else await api.post('/occasions', body);
      invalidate('/occasions');
      occOpen = false;
      toast('ذخیره شد', { type: 'success' });
    } catch (e) {
      toastError(e);
    }
  }
  async function deleteOccasion() {
    if (!(await confirmDialog({ title: 'حذف این مناسبت؟', body: occ.title, confirm: 'حذف', danger: true }))) return;
    try {
      await api.del(`/occasions/${occ.id}`);
      invalidate('/occasions');
      occOpen = false;
    } catch (e) {
      toastError(e);
    }
  }
</script>

<div class="page">
  <div class="page-head">
    <div>
      <h1>برنامه</h1>
      <p class="sub">ایده بگیرید، برنامه بریزید، هیچ مناسبتی را جا نیندازید</p>
    </div>
    <a class="btn soft sm" href="/history"><Icon name="clock-counter-clockwise" size={16} /> تاریخچه</a>
  </div>

  <div class="segmented" style="margin-bottom: 16px">
    {#each tabs as t}<button class:on={tab === t.key} onclick={() => setTab(t.key)}>{t.label}</button>{/each}
  </div>

  {#if tab === 'ideas'}
    <div class="stack">
      <div class="filters stack-s">
        <div class="chips">
          <button class="chip" class:on={savedOnly} onclick={() => (savedOnly = !savedOnly)}><Icon name="bookmark" size={14} /> ذخیره‌شده‌ها</button>
          <button class="chip" class:on={setting === 'home'} onclick={() => (setting = setting === 'home' ? '' : 'home')}><Icon name="house-line" size={15} /> خانگی</button>
          <button class="chip" class:on={setting === 'out'} onclick={() => (setting = setting === 'out' ? '' : 'out')}><Icon name="buildings" size={15} /> بیرون</button>
          {#each budgets as b}
            <button class="chip" class:on={budget === b.v} onclick={() => (budget = budget === b.v ? -1 : b.v)}>{b.short === b.label ? '' : b.short + ' '}{b.label}</button>
          {/each}
        </div>
        <div class="chips">
          {#each Object.entries(kinds).filter(([k]) => !['gesture', 'other'].includes(k)) as [k, v]}
            <button class="chip" class:on={kind === k} onclick={() => (kind = kind === k ? '' : k)}><Icon name={v.icon} size={15} /> {v.label}</button>
          {/each}
        </div>
      </div>
      <div class="between">
        <span class="muted small">{fa(shownIdeas.length)} ایده، مرتب‌شده برای شما</span>
        <button class="btn ghost sm" onclick={() => shuffle++}><Icon name="refresh" size={16} /> چینش تازه</button>
      </div>
      {#if ideas?.loading && !ideas?.data}
        {#each Array(3) as _}<div class="skeleton" style="height: 190px"></div>{/each}
      {:else if !shownIdeas.length}
        <Empty icon="magnifying-glass" tone="sky" title="ایده‌ای با این فیلترها نیست" text="چند فیلتر را بردارید." />
      {:else}
        {#each shownIdeas as idea (idea.id)}
          <IdeaCard {idea} onplan={newPlan} onsave={toggleSave} />
        {/each}
      {/if}
    </div>
  {:else if tab === 'plans'}
    <div class="stack">
      <UsageMeter kind="open_plans" label="برنامه باز رایگان" />
      {#if plans?.loading && !plans?.data}
        <div class="skeleton" style="height: 120px"></div>
      {:else if !plans?.data?.length}
        <Empty icon="calendar-heart" title="برنامه‌ای در پیش نیست" text="از بخش ایده‌ها یکی را انتخاب کنید یا برنامه خودتان را بنویسید.">
          <button class="btn" onclick={() => setTab('ideas')}>دیدن ایده‌ها</button>
        </Empty>
      {:else}
        {#each plans.data as p (p.id)}
          {@const days = p.scheduled_on ? daysBetween(todayIso(), p.scheduled_on) : null}
          <article class="card plan fade-in" class:masked={p.masked}>
            <div class="row">
              <div class="date-badge" class:soon={days !== null && days <= 2}>
                {#if p.scheduled_on}
                  <b>{jDate(p.scheduled_on, { year: false }).split(' ')[0]}</b>
                  <span>{jDate(p.scheduled_on, { year: false }).split(' ')[1]}</span>
                {:else}<span>بدون تاریخ</span>{/if}
              </div>
              <div class="grow">
                <b>{p.title}</b>
                <div class="muted small">
                  {#if days !== null}{relDays(days)}{/if}
                  {#if !p.masked}، {budgets[p.budget].label}، {p.setting === 'home' ? 'خانه' : 'بیرون'}{/if}
                  {#if p.secret && !p.masked}، سورپرایز{/if}
                </div>
              </div>
            </div>
            {#if p.masked}
              <p class="small ink-2">{session.partner?.name} چیزی برایت تدارک دیده. فقط صبر کن!</p>
            {:else}
              {#if p.notes}<p class="small ink-2 clamp-2">{p.notes}</p>{/if}
              <div class="row">
                <button class="btn sm grow" onclick={() => donePlan(p)}><Icon name="check" size={16} /> انجام شد؛ ثبت خاطره</button>
                <button class="icon-btn sm plain" onclick={() => editPlan(p)} aria-label="ویرایش"><Icon name="edit" size={18} /></button>
                <button class="icon-btn sm plain" onclick={() => removePlan(p)} aria-label="لغو"><Icon name="trash" size={18} /></button>
              </div>
            {/if}
          </article>
        {/each}
      {/if}
    </div>
  {:else}
    <div class="stack">
      {#if !allOccasions.length}
        <Empty icon="cake" tone="peach" title="هنوز مناسبتی ثبت نشده" text="سالگرد، تولدها و روزهای خاص‌تان را ثبت کنید تا به‌موقع یادآوری کنیم و پیشنهاد سورپرایز بدهیم." />
      {:else}
        <div class="card list">
          {#each allOccasions as o (o.id)}
            <button class="list-item occ" onclick={() => editOccasion(o)}>
              <IconTile icon={occasionKindBy[o.kind]?.icon ?? 'push-pin'} tone={occasionKindBy[o.kind]?.tone} />
              <span class="grow">
                <b>{o.title}</b> {#if o.secret}<span class="tag"><Icon name="lock" size={12} /> خصوصی</span>{/if}
                <span class="muted small" style="display:block">{jDate(o.next.iso)}{o.yearly ? '، هر سال' : ''}</span>
              </span>
              <span class="when" class:soon={o.next.days <= 7}>{relDays(o.next.days)}</span>
            </button>
          {/each}
        </div>
      {/if}
      <p class="muted tiny center">تولدها و تاریخ آشنایی از بخش تنظیمات می‌آیند.</p>
    </div>
  {/if}
</div>

{#if tab !== 'ideas'}
  <Fab onclick={() => (tab === 'plans' ? newPlan() : newOccasion())}>
    <Icon name="plus" size={20} /> {tab === 'plans' ? 'برنامه جدید' : 'مناسبت'}
  </Fab>
{/if}

<PlanForm bind:open={planOpen} idea={planIdea} plan={planEditing} onsaved={() => tab === 'ideas' && toast('در تب برنامه‌ها ببینید', { action: { label: 'برو', run: () => setTab('plans') } })} />
<MemoryForm bind:open={memOpen} plan={memPlan} />

<Sheet bind:open={occOpen} title={occ.id ? 'ویرایش مناسبت' : 'مناسبت جدید'}>
  <div class="stack">
    <div class="chips wrap">
      {#each occasionKinds as k}
        <button type="button" class="chip" class:on={occ.kind === k.key} onclick={() => (occ.kind = k.key)}><Icon name={k.icon} size={15} /> {k.label}</button>
      {/each}
    </div>
    <label class="field">
      <span>عنوان</span>
      <input class="input" bind:value={occ.title} maxlength="80" placeholder="مثلاً سالگرد ازدواج، تولد مادر علی…" />
    </label>
    <DateField bind:value={occ.date} label="تاریخ" past={80} future={3} />
    <label class="switch-row">
      <span class="grow"><b>هر سال تکرار شود</b></span>
      <span class="switch"><input type="checkbox" bind:checked={occ.yearly} /><i></i></span>
    </label>
    {#if session.partner && (!occ.id || occ.created_by === session.me.id)}
      <label class="switch-row">
        <span class="grow"><b>فقط برای خودم</b><br /><span class="muted small">مثلاً برای برنامه‌ریزی یک سورپرایز</span></span>
        <span class="switch"><input type="checkbox" bind:checked={occ.secret} /><i></i></span>
      </label>
    {/if}
  </div>
  {#snippet footer()}
    {#if occ.id}<button class="btn danger" onclick={deleteOccasion}>حذف</button>{/if}
    <button class="btn" disabled={!occ.title.trim() || !occ.date} onclick={saveOccasion}>ذخیره</button>
  {/snippet}
</Sheet>

<style>
  .plan { display: flex; flex-direction: column; gap: 10px; }
  .plan.masked { background: linear-gradient(135deg, var(--surface), var(--brand-soft)); }
  .date-badge { width: 56px; height: 60px; flex: none; border-radius: 14px; background: var(--surface-2); display: flex; flex-direction: column; align-items: center; justify-content: center; line-height: 1.3; font-size: 11px; color: var(--ink-2); text-align: center; }
  .date-badge b { font-size: 20px; color: var(--ink); }
  .date-badge.soon { background: var(--brand); color: var(--brand-ink); }
  .date-badge.soon b { color: var(--brand-ink); }
  .occ { width: 100%; border: 0; border-bottom: 1px solid var(--line); background: none; text-align: start; cursor: pointer; }
  .when { font-size: 12.5px; font-weight: 700; color: var(--ink-2); white-space: nowrap; }
  .when.soon { color: var(--brand); }
</style>
