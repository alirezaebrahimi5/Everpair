<script>
  import Icon from '../components/Icon.svelte';
  import Empty from '../components/Empty.svelte';
  import Sheet from '../components/Sheet.svelte';
  import InterestForm from '../components/InterestForm.svelte';
  import { api, fileUrl } from '../lib/api.js';
  import { session, route, navigate, query, mutate, invalidate, confirmDialog, toast, toastError } from '../lib/state.svelte.js';
  import { categories, categoryBy } from '../lib/constants.js';
  import UsageMeter from '../components/UsageMeter.svelte';
  import { toman, timeAgo } from '../lib/format.js';
  import IconTile from '../components/IconTile.svelte';
  import Pips from '../components/Pips.svelte';
  import Fab from '../components/Fab.svelte';

  let tab = $state(route.query.get('tab') === 'partner' && session.partner ? 'partner' : 'me');
  let cat = $state('');
  const url = $derived(tab === 'partner' ? '/interests?subject=partner' : '/interests');
  const list = $derived(query(url));
  const items = $derived(list.data ?? []);
  const shown = $derived(cat ? items.filter((i) => i.category === cat) : items);
  const counts = $derived(items.reduce((m, i) => ((m[i.category] = (m[i.category] || 0) + 1), m), {}));
  const usedCats = $derived(categories.filter((c) => counts[c.key]));

  let formOpen = $state(false);
  let editing = $state(null);
  let viewing = $state(null);
  let viewOpen = $state(false);

  function setTab(t) {
    tab = t;
    cat = '';
    navigate(t === 'partner' ? '/interests?tab=partner' : '/interests', { replace: true });
  }

  function add() {
    editing = null;
    formOpen = true;
  }
  function open(i) {
    viewing = i;
    viewOpen = true;
  }
  function edit() {
    editing = viewing;
    viewOpen = false;
    formOpen = true;
  }

  async function remove() {
    if (!(await confirmDialog({ title: 'حذف شود؟', body: viewing.title, confirm: 'حذف', danger: true }))) return;
    const id = viewing.id;
    viewOpen = false;
    mutate(url, (d) => d.filter((x) => x.id !== id));
    try {
      await api.del(`/interests/${id}`);
      invalidate('/suggest');
    } catch (e) {
      toastError(e);
      invalidate('/interests');
    }
  }

  async function toggleGifted() {
    try {
      const { gifted } = await api.post(`/interests/${viewing.id}/gifted`);
      viewing = { ...viewing, gifted_at: gifted ? new Date().toISOString() : null };
      mutate(url, (d) => d.map((x) => (x.id === viewing.id ? viewing : x)));
      toast(gifted ? 'علامت خورد؛ فقط خودت می‌بینی' : 'علامت برداشته شد', { type: 'success' });
      invalidate('/suggest');
    } catch (e) {
      toastError(e);
    }
  }

  const mine = (i) => i.owner_id === session.me.id;
  const isClue = (i) => i.owner_id !== i.subject_id;
</script>

<div class="page">
  <div class="page-head">
    <div>
      <h1>علایق</h1>
      <p class="sub">{tab === 'me' ? 'چیزهایی که دوست داری' : `آنچه ${session.partner?.name} دوست دارد`}</p>
      <UsageMeter kind="interests" label="مورد رایگان تو" />
    </div>
    {#if tab === 'partner' && session.partner}
      <a class="btn soft sm" href="/surprise"><Icon name="gift" size={16} /> دستیار سورپرایز</a>
    {/if}
  </div>

  <div class="segmented" style="margin-bottom: 14px">
    <button class:on={tab === 'me'} onclick={() => setTab('me')}>من</button>
    <button class:on={tab === 'partner'} onclick={() => setTab('partner')}>{session.partner?.name ?? 'پارتنر'}</button>
  </div>

  {#if tab === 'partner' && !session.partner}
    <Empty icon="envelope-simple" tone="rose" title="هنوز پارتنری وصل نشده" text="وقتی پارتنرت وصل شود، علایقی که به اشتراک می‌گذارد اینجا دیده می‌شود.">
      <a class="btn" href="/settings">دعوت پارتنر</a>
    </Empty>
  {:else}
    {#if usedCats.length > 1}
      <div class="chips" style="margin-bottom: 14px">
        <button class="chip" class:on={!cat} onclick={() => (cat = '')}>همه <span class="count">{items.length.toLocaleString('fa-IR')}</span></button>
        {#each usedCats as c}
          <button class="chip" class:on={cat === c.key} onclick={() => (cat = cat === c.key ? '' : c.key)}>
            <Icon name={c.icon} size={15} /> {c.label} <span class="count">{counts[c.key].toLocaleString('fa-IR')}</span>
          </button>
        {/each}
      </div>
    {/if}

    {#if tab === 'partner' && items.length}
      <p class="muted small hint-line"><Icon name="lock" size={14} /> یادداشت‌های تو درباره {session.partner.name} فقط برای خودت است.</p>
    {/if}

    {#if list.loading && !list.data}
      <div class="grid">{#each Array(4) as _}<div class="skeleton" style="aspect-ratio: .85"></div>{/each}</div>
    {:else if !items.length}
      {#if tab === 'me'}
        <Empty icon="heart" tone="rose" title="از چه چیزهایی خوشت می‌آید؟" text="گل موردعلاقه، کتابی که می‌خواهی بخوانی، کافه‌ای که دوست داری امتحان کنی… هرچه ثبت کنی، سورپرایزها دقیق‌تر می‌شوند.">
          <button class="btn" onclick={add}><Icon name="plus" size={18} /> اولین علاقه</button>
        </Empty>
      {:else}
        <Empty icon="magnifying-glass" tone="lilac" title="سرنخ‌های سورپرایز" text="{session.partner.name} هنوز چیزی به اشتراک نگذاشته. هر وقت به چیزی اشاره کرد، اینجا یادداشتش کن؛ فقط خودت می‌بینی.">
          <button class="btn" onclick={add}><Icon name="plus" size={18} /> یادداشت سورپرایز</button>
        </Empty>
      {/if}
    {:else}
      <div class="grid">
        {#each shown as i (i.id)}
          <button class="item card tap fade-in" class:gifted={i.gifted_at} onclick={() => open(i)}>
            <div class="thumb">
              {#if i.image_id}<img src={fileUrl(i.image_id)} alt="" loading="lazy" />{:else}<IconTile icon={categoryBy[i.category]?.icon} tone={categoryBy[i.category]?.tone} size={64} radius={22} />{/if}
              {#if i.visibility === 'private'}<span class="badge" title="خصوصی"><Icon name="lock" size={12} /></span>{/if}
              {#if i.gifted_at}<span class="badge done">هدیه داده شد</span>{/if}
            </div>
            <div class="info">
              <b class="clamp-2">{i.title}</b>
              <div class="between tiny">
                <Pips value={i.priority} />
                {#if i.price}<span class="muted">{toman(i.price, { compact: true })}</span>{/if}
              </div>
            </div>
          </button>
        {/each}
      </div>
    {/if}
  {/if}
</div>

{#if tab === 'me' || session.partner}
  <Fab onclick={add}><Icon name="plus" size={20} /> {tab === 'me' ? 'افزودن' : 'یادداشت'}</Fab>
{/if}

<InterestForm bind:open={formOpen} subject={tab} item={editing} category={cat} />

<Sheet bind:open={viewOpen} title={categoryBy[viewing?.category]?.label ?? ''}>
  {#if viewing}
    <div class="stack">
      {#if viewing.image_id}<img class="hero-img" src={fileUrl(viewing.image_id)} alt="" />{/if}
      <div>
        <h2>{viewing.title}</h2>
        <div class="row wrap" style="margin-top: 6px">
          <span class="tag brand"><Pips value={viewing.priority} size={12} /> اولویت</span>
          {#if viewing.price}<span class="tag">{toman(viewing.price)}</span>{/if}
          {#if isClue(viewing)}<span class="tag"><Icon name="lock" size={12} /> یادداشت خصوصی تو</span>
          {:else if viewing.visibility === 'private'}<span class="tag"><Icon name="lock" size={12} /> فقط خودت</span>{/if}
          <span class="tag">{timeAgo(viewing.created_at)}</span>
        </div>
      </div>
      {#if viewing.note}<p class="ink-2 note">{viewing.note}</p>{/if}
      {#if viewing.link}
        <a class="btn line" href={viewing.link} target="_blank" rel="noopener noreferrer"><Icon name="link" size={18} /> باز کردن لینک خرید</a>
      {/if}
      {#if viewing.subject_id !== session.me.id}
        <button class="btn" class:soft={viewing.gifted_at} onclick={toggleGifted}>
          <Icon name={viewing.gifted_at ? 'refresh' : 'check'} size={18} />
          {viewing.gifted_at ? 'هنوز هدیه نداده‌ام' : 'هدیه دادم / تهیه کردم'}
        </button>
      {/if}
    </div>
  {/if}
  {#snippet footer()}
    {#if viewing && mine(viewing)}
      <button class="btn danger" onclick={remove}><Icon name="trash" size={18} /> حذف</button>
      <button class="btn soft" onclick={edit}><Icon name="edit" size={18} /> ویرایش</button>
    {:else}
      <button class="btn soft" onclick={() => (viewOpen = false)}>بستن</button>
    {/if}
  {/snippet}
</Sheet>

<style>
  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 12px; }
  .item { padding: 0; overflow: hidden; display: flex; flex-direction: column; text-align: start; border: 0; cursor: pointer; }
  .item.gifted { opacity: .62; }
  .thumb { position: relative; aspect-ratio: 4 / 3; background: var(--surface-2); display: grid; place-items: center; }
  .thumb img { width: 100%; height: 100%; object-fit: cover; }
  .badge { position: absolute; top: 8px; inset-inline-start: 8px; background: rgb(0 0 0 / .5); color: #fff; border-radius: 99px; height: 22px; min-width: 22px; padding: 0 6px; display: grid; place-items: center; font-size: 10.5px; font-weight: 700; }
  .badge.done { inset-inline-start: auto; inset-inline-end: 8px; background: var(--good); }
  .info { padding: 10px 12px 12px; display: flex; flex-direction: column; gap: 6px; flex: 1; justify-content: space-between; }
  .info b { font-size: 14px; line-height: 1.6; }
  .hint-line { margin: -4px 2px 12px; }
  .hero-img { border-radius: var(--radius); max-height: 300px; width: 100%; object-fit: cover; }
  .note { white-space: pre-wrap; }
</style>
