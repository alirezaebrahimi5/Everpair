<script>
  import IconTile from './IconTile.svelte';
  import Icon from './Icon.svelte';
  import { budgets, kinds } from '../lib/constants.js';
  import { duration } from '../lib/format.js';

  let { idea, compact = false, onplan, onskip, ondismiss, onsave } = $props();
</script>

<article class="idea card" class:compact>
  <div class="top">
    <IconTile icon={idea.icon} tone={kinds[idea.kind]?.tone ?? 'brand'} size={compact ? 44 : 52} />
    <div class="grow">
      <h3>{idea.title}</h3>
      <div class="meta">
        <span><Icon name="clock" size={14} /> {duration(idea.minutes)}</span>
        <span>{budgets[idea.budget].label}</span>
        <span><Icon name={idea.setting === 'home' ? 'house-line' : 'buildings'} size={14} /> {idea.setting === 'home' ? 'خانه' : 'بیرون'}</span>
        {#if !compact && kinds[idea.kind]}<span>{kinds[idea.kind].label}</span>{/if}
      </div>
    </div>
    {#if onsave}
      <button class="icon-btn plain sm" class:saved={idea.saved} onclick={() => onsave(idea)} aria-label={idea.saved ? 'حذف از ذخیره‌ها' : 'ذخیره'}>
        <Icon name="bookmark" size={20} weight={idea.saved ? 'fill' : 'duotone'} />
      </button>
    {/if}
  </div>
  {#if !compact}<p class="desc ink-2">{idea.desc}</p>{/if}
  {#if idea.reasons?.length}
    <div class="reasons">
      {#each idea.reasons.slice(0, compact ? 1 : 3) as r}<span class="tag brand"><Icon name="sparkles" size={12} /> {r}</span>{/each}
    </div>
  {/if}
  {#if onplan || onskip || ondismiss}
    <div class="actions">
      {#if onplan}<button class="btn sm grow" onclick={() => onplan(idea)}><Icon name="calendar" size={16} /> برنامه‌اش را بریز</button>{/if}
      {#if onskip}<button class="btn soft sm" onclick={() => onskip(idea)} aria-label="پیشنهاد بعدی"><Icon name="refresh" size={16} /> بعدی</button>{/if}
      {#if ondismiss}<button class="icon-btn sm plain" onclick={() => ondismiss(idea)} aria-label="این را پیشنهاد نده"><Icon name="close" size={18} /></button>{/if}
    </div>
  {/if}
</article>

<style>
  .idea { display: flex; flex-direction: column; gap: 10px; }
  .top { display: flex; gap: 12px; align-items: flex-start; }
  h3 { font-size: 16px; margin-top: 2px; }
  .meta { display: flex; flex-wrap: wrap; gap: 4px 12px; color: var(--muted); font-size: 12.5px; font-weight: 600; margin-top: 2px; }
  .meta span { display: inline-flex; align-items: center; gap: 3px; }
  .desc { font-size: 14px; }
  .reasons { display: flex; flex-wrap: wrap; gap: 6px; }
  .actions { display: flex; gap: 8px; align-items: center; margin-top: 2px; }
  .saved { color: var(--brand); }
</style>
