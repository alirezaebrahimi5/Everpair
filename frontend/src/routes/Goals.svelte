<script>
  import Icon from '../components/Icon.svelte';
  import IconTile from '../components/IconTile.svelte';
  import Avatar from '../components/Avatar.svelte';
  import Empty from '../components/Empty.svelte';
  import Fab from '../components/Fab.svelte';
  import ProBadge from '../components/ProBadge.svelte';
  import GoalForm from '../components/GoalForm.svelte';
  import GoalCheckin from '../components/GoalCheckin.svelte';
  import { session, query, back, navigate, openPaywall } from '../lib/state.svelte.js';
  import { goalTemplates } from '../lib/constants.js';
  import { fa } from '../lib/format.js';

  const list = query('/goals');
  const locked = $derived(list.error?.status === 402);
  const people = $derived([session.me, session.partner].filter(Boolean));

  let formOpen = $state(false);
  let checkinOpen = $state(false);
  let checkinGoal = $state(null);

  function checkin(g, e) {
    e.stopPropagation();
    checkinGoal = g;
    checkinOpen = true;
  }

  const cadenceText = (g) => (g.cadence === 'daily' ? 'هر روز' : g.target === 1 ? 'هفته‌ای یک بار' : `هفته‌ای ${fa(g.target)} بار`);
</script>

<div class="page bare">
  <div class="page-head">
    <button class="icon-btn" onclick={() => back('/')} aria-label="بازگشت"><Icon name="back" /></button>
    <div class="grow">
      <h1 class="row" style="gap: 8px">باهم رشد کنیم {#if locked}<ProBadge />{/if}</h1>
      <p class="sub">هدف‌ها و عادت‌های مشترک، بدون فشار و زنجیره</p>
    </div>
  </div>

  {#if locked}
    <div class="stack">
      <section class="card hero-up">
        <IconTile icon="plant" tone="mint" size={64} radius={22} />
        <h2>با هم یک کار تازه شروع کنید</h2>
        <p class="ink-2 small">آشپزی، پیاده‌روی، زبان یا نقاشی؛ پیشرفت هر دو نفر، عکس و یادداشت هر جلسه، و نقطه‌های عطفی که با هم می‌رسید.</p>
        <button class="btn" onclick={() => openPaywall('goals')}><Icon name="crown-simple" size={18} weight="fill" /> فعال‌سازی با پرو</button>
      </section>
      <div class="grid-2">
        {#each goalTemplates.slice(0, 6) as t (t.title)}
          <button class="card tpl" onclick={() => openPaywall('goals')}>
            <IconTile icon={t.icon} tone="mint" size={40} />
            <b class="small">{t.title}</b>
          </button>
        {/each}
      </div>
    </div>
  {:else if list.loading && !list.data}
    <div class="skeleton" style="height: 160px"></div>
  {:else if !list.data?.length}
    <Empty icon="plant" tone="mint" title="اولین هدف مشترکتان" text="یک کار کوچک که دوست دارید با هم انجام دهید؛ مثلاً هر هفته یک غذای جدید.">
      <button class="btn" onclick={() => (formOpen = true)}><Icon name="plus" size={18} /> ساختن هدف</button>
    </Empty>
  {:else}
    <div class="stack">
      {#each list.data as g (g.id)}
        <button class="card goal tap" onclick={() => navigate(`/goals/${g.id}`)}>
          <div class="row">
            <IconTile icon={g.icon} tone="mint" size={48} />
            <div class="grow">
              <b>{g.title}</b>
              <div class="tiny muted">{cadenceText(g)}، {fa(g.together)} بار با هم</div>
            </div>
          </div>
          <div class="people">
            {#each people as p (p.id)}
              <div class="person">
                <Avatar user={p} size={26} />
                <span class="dots" aria-label="{fa(g.progress[p.id] ?? 0)} از {fa(g.target)}">
                  {#each Array(g.target) as _, i}<i class:on={i < (g.progress[p.id] ?? 0)}></i>{/each}
                </span>
                {#if (g.progress[p.id] ?? 0) >= g.target}<Icon name="check-circle" size={16} class="ok" />{/if}
              </div>
            {/each}
          </div>
          <div class="between foot">
            <span class="tiny muted">{g.next_milestone ? `تا نقطه عطف بعدی: ${fa(g.next_milestone - g.together)} جلسه با هم` : 'همه نقطه‌های عطف را رسیده‌اید!'}</span>
            {#if g.done_today[session.me.id]}
              <span class="tag good"><Icon name="check" size={12} /> امروز ثبت شد</span>
            {:else}
              <span class="btn sm" role="button" tabindex="0" onclick={(e) => checkin(g, e)} onkeydown={(e) => e.key === 'Enter' && checkin(g, e)}><Icon name="check" size={15} /> انجام دادم</span>
            {/if}
          </div>
        </button>
      {/each}
    </div>
  {/if}
</div>

{#if !locked}
  <Fab onclick={() => (formOpen = true)}><Icon name="plus" size={20} /> هدف جدید</Fab>
{/if}
<GoalForm bind:open={formOpen} onsaved={(g) => navigate(`/goals/${g.id}`)} />
<GoalCheckin bind:open={checkinOpen} goal={checkinGoal} />

<style>
  .hero-up { display: flex; flex-direction: column; align-items: center; text-align: center; gap: 10px; padding: 24px; }
  .tpl { display: flex; flex-direction: column; align-items: flex-start; gap: 8px; text-align: start; border: 0; cursor: pointer; opacity: .85; }
  .goal { display: flex; flex-direction: column; gap: 12px; text-align: start; width: 100%; border: 0; cursor: pointer; color: inherit; }
  .people { display: flex; gap: 18px; flex-wrap: wrap; }
  .person { display: flex; align-items: center; gap: 8px; }
  .dots { display: flex; gap: 4px; }
  .dots i { width: 12px; height: 12px; border-radius: 50%; background: var(--line); }
  .dots i.on { background: #3f9467; }
  .person :global(.ok) { color: #3f9467; }
  .foot { border-top: 1px solid var(--line); padding-top: 10px; }
</style>
