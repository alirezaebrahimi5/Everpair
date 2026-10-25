<script>
  // Cycle & PMS tracker. Opt-in, owned by her: predictions come from her own logs, and her
  // partner sees only the phase and predicted dates, and only if she turns sharing on.
  import Icon from '../components/Icon.svelte';
  import IconTile from '../components/IconTile.svelte';
  import Sheet from '../components/Sheet.svelte';
  import DateField from '../components/DateField.svelte';
  import Empty from '../components/Empty.svelte';
  import { api } from '../lib/api.js';
  import { session, query, back, invalidate, confirmDialog, toast, toastError } from '../lib/state.svelte.js';
  import { comforts, comfortBy, cycleSymptoms, flows, cyclePhases } from '../lib/constants.js';
  import { jDate, fa, relDays, daysBetween } from '../lib/format.js';
  import { todayIso } from '../lib/jalali.js';

  const data = query('/cycle');
  const female = $derived(session.me.gender === 'female');
  const d = $derived(data.data);
  const st = $derived(d?.status);
  const phase = $derived(cyclePhases[st?.phase ?? 'unknown']);
  const todayLog = $derived(d?.days?.find((x) => x.day === d.today) ?? { flow: 0, symptoms: [] });

  async function run(promise, msg) {
    try {
      data.data = await promise;
      invalidate('/assistant');
      if (msg) toast(msg, { type: 'success' });
    } catch (e) {
      toastError(e);
    }
  }

  // ---- setup ----
  let setup = $state({ last: '', cycle_len: 28, period_len: 5, pms_days: 5, comforts: ['chocolate', 'orange_juice', 'choc_milk'], share: false });
  async function saveSetup() {
    try {
      await api.put('/cycle/settings', { enabled: true, cycle_len: setup.cycle_len, period_len: setup.period_len, pms_days: setup.pms_days, share: setup.share, comforts: setup.comforts });
      await run(api.post('/cycle/start', { day: setup.last }), 'تقویم چرخه فعال شد');
    } catch (e) {
      toastError(e);
    }
  }
  const toggle = (list, k) => (list.includes(k) ? list.filter((x) => x !== k) : [...list, k]);

  // ---- start / end, optionally on another day ----
  let dateSheet = $state(false);
  let dateAction = $state('start');
  let dateValue = $state('');
  function pickDate(action) {
    dateAction = action;
    dateValue = todayIso();
    dateSheet = true;
  }
  async function confirmDate() {
    dateSheet = false;
    await run(api.post(`/cycle/${dateAction}`, { day: dateValue }), dateAction === 'start' ? 'شروع پریود ثبت شد' : 'پایان پریود ثبت شد');
  }

  function saveToday(flow, symptoms) {
    run(api.put('/cycle/today', { flow, symptoms }));
  }

  async function removePeriod(p) {
    if (!(await confirmDialog({ title: 'این ثبت حذف شود؟', body: jDate(p.start), confirm: 'حذف', danger: true }))) return;
    run(api.del(`/cycle/periods/${p.id}`));
  }

  // ---- settings ----
  let settingsOpen = $state(false);
  let edit = $state(null);
  function openSettings() {
    edit = { ...d.settings, comforts: [...d.settings.comforts] };
    settingsOpen = true;
  }
  async function saveSettings() {
    settingsOpen = false;
    await run(api.put('/cycle/settings', edit), 'ذخیره شد');
  }

  // Ring geometry: period arc at the start, PMS arc before the next period, a dot for today.
  const R = 80;
  const C = 2 * Math.PI * R;
  const arc = (from, len, total) => `${(len / total) * C} ${C}`;
  const offset = (from, total) => -((from / total) * C);

  const periodGaps = $derived.by(() => {
    const list = d?.periods ?? [];
    return list.map((p, i) => ({
      ...p,
      length: p.end ? daysBetween(p.start, p.end) + 1 : null,
      cycle: list[i - 1] ? daysBetween(p.start, list[i - 1].start) : null,
    }));
  });
</script>

<div class="page bare">
  <div class="page-head">
    <button class="icon-btn" onclick={() => back('/')} aria-label="بازگشت"><Icon name="back" /></button>
    <div class="grow">
      <h1>تقویم چرخه</h1>
      <p class="sub">پریود و PMS، با پیش‌بینی از روی ثبت‌های خودت</p>
    </div>
    {#if female && d?.setup}
      <button class="icon-btn" onclick={openSettings} aria-label="تنظیمات چرخه"><Icon name="settings" size={20} /></button>
    {/if}
  </div>

  {#if !d}
    <div class="skeleton" style="height: 260px"></div>
  {:else}
    <div class="stack">
      {#if female && !d.setup}
        <section class="card stack">
          <div class="row">
            <IconTile icon="calendar-dots" tone="rose" size={52} />
            <div class="grow">
              <b>تقویم چرخه را فعال کن</b>
              <p class="small ink-2">با ثبت شروع و پایان هر پریود، زمان پریود و روزهای PMS بعدی را تخمین می‌زنیم و قبلش خبرت می‌کنیم.</p>
            </div>
          </div>
          <DateField bind:value={setup.last} label="اولین روز آخرین پریودت" past={1} future={0} quick={[{ label: 'امروز', days: 0 }]} />
          <div class="steppers">
            {#each [['cycle_len', 'طول چرخه', 20, 45], ['period_len', 'طول پریود', 2, 10], ['pms_days', 'روزهای PMS', 0, 10]] as [k, label, min, max]}
              <div class="stepper">
                <span class="tiny muted">{label}</span>
                <div class="row">
                  <button type="button" class="icon-btn sm" onclick={() => (setup[k] = Math.min(max, setup[k] + 1))} aria-label="بیشتر"><Icon name="plus" size={16} /></button>
                  <b class="num">{fa(setup[k])}</b>
                  <button type="button" class="icon-btn sm" onclick={() => (setup[k] = Math.max(min, setup[k] - 1))} aria-label="کمتر">−</button>
                </div>
                <span class="tiny muted">روز</span>
              </div>
            {/each}
          </div>
          <p class="tiny muted">اگر مطمئن نیستی همین مقادیر را بگذار؛ بعد از چند ثبت، خودش یاد می‌گیرد.</p>
          <div class="field">
            <span>این روزها چه چیزی حالت را بهتر می‌کند؟</span>
            <div class="chips wrap">
              {#each comforts as c}
                <button type="button" class="chip" class:on={setup.comforts.includes(c.key)} onclick={() => (setup.comforts = toggle(setup.comforts, c.key))}><Icon name={c.icon} size={15} /> {c.label}</button>
              {/each}
            </div>
          </div>
          {#if session.partner}
            <label class="switch-row card tinted">
              <span class="grow">
                <b>{session.partner.name} هم باخبر باشد</b><br />
                <span class="muted small">فقط روزهای پریود و PMS و تاریخ‌های تخمینی را می‌بیند، نه علائم و یادداشت‌ها. دستیارش بر همین اساس پیشنهاد می‌دهد.</span>
              </span>
              <span class="switch"><input type="checkbox" bind:checked={setup.share} /><i></i></span>
            </label>
          {/if}
          <button class="btn" disabled={!setup.last} onclick={saveSetup}>فعال‌سازی تقویم</button>
        </section>
      {:else if female && d.setup}
        <section class="card ring-card">
          <svg viewBox="0 0 200 200" class="ring" aria-hidden="true">
            <circle cx="100" cy="100" r={R} class="track" />
            <circle cx="100" cy="100" r={R} class="seg period" stroke-dasharray={arc(0, st.period_len, st.cycle_len)} />
            <circle cx="100" cy="100" r={R} class="seg pms" stroke-dasharray={arc(0, d.settings.pms_days, st.cycle_len)}
              stroke-dashoffset={offset(st.cycle_len - d.settings.pms_days, st.cycle_len)} />
            {#if st.phase !== 'unknown' && st.phase !== 'late'}
              {@const a = ((Math.min(st.cycle_day, st.cycle_len) - 0.5) / st.cycle_len) * 2 * Math.PI - Math.PI / 2}
              <circle cx={100 + R * Math.cos(a)} cy={100 + R * Math.sin(a)} r="9" class="dot" />
            {/if}
          </svg>
          <div class="ring-center">
            <span class="tiny muted">روز</span>
            <b class="num day">{fa(Math.max(1, st.cycle_day))}</b>
            <span class="tag" class:brand={st.phase === 'period'}>{phase.label}{st.phase === 'period' ? ` ${fa(st.period_day)}` : ''}</span>
          </div>
        </section>

        <div class="grid-2">
          <div class="card info">
            <span class="tiny muted">پریود بعدی</span>
            <b>{st.phase === 'late' ? `${fa(st.late_days)} روز دیرکرد` : relDays(st.days_to_next)}</b>
            <span class="tiny muted">{jDate(st.next_start, { year: false })}{st.range > 2 ? `، ± ${fa(st.range)} روز` : ''}</span>
          </div>
          <div class="card info">
            <span class="tiny muted">{st.phase === 'period' ? 'پایان تخمینی' : 'شروع PMS'}</span>
            <b>{st.phase === 'period' ? jDate(st.expected_end, { year: false }) : st.days_to_pms > 0 ? relDays(st.days_to_pms) : st.phase === 'pms' ? 'شروع شده' : '–'}</b>
            <span class="tiny muted">{st.phase === 'period' ? `معمولاً ${fa(st.period_len)} روز` : jDate(st.pms_start, { year: false })}</span>
          </div>
        </div>

        {#if st.irregular}
          <p class="card tinted small notice"><Icon name="info" size={18} /> چرخه‌ات این اواخر جابه‌جا شده؛ تاریخ‌ها تقریبی‌ترند. با ثبت هر شروع و پایان، دقیق‌تر می‌شوند.</p>
        {/if}

        <div class="row">
          {#if st.phase === 'period'}
            <button class="btn grow" onclick={() => run(api.post('/cycle/end', {}), 'پایان پریود ثبت شد')}><Icon name="check" size={18} /> پریودم تمام شد</button>
            <button class="btn soft" onclick={() => pickDate('end')}>روز دیگر</button>
          {:else}
            <button class="btn grow" onclick={() => run(api.post('/cycle/start', {}), 'شروع پریود ثبت شد')}><Icon name="drop" size={18} /> پریودم شروع شد</button>
            <button class="btn soft" onclick={() => pickDate('start')}>روز دیگر</button>
          {/if}
        </div>

        <section class="card stack-s">
          <h2 class="h">امروز چطوری؟</h2>
          {#if st.phase === 'period'}
            <div class="segmented">
              {#each flows as f}
                <button type="button" class:on={todayLog.flow === f.v} onclick={() => saveToday(todayLog.flow === f.v ? 0 : f.v, todayLog.symptoms)}>{f.label}</button>
              {/each}
            </div>
          {/if}
          <div class="chips wrap">
            {#each cycleSymptoms as s}
              <button type="button" class="chip" class:on={todayLog.symptoms.includes(s.key)} onclick={() => saveToday(todayLog.flow, toggle(todayLog.symptoms, s.key))}>
                <Icon name={s.icon} size={15} /> {s.label}
              </button>
            {/each}
          </div>
          <span class="tiny muted">علائم فقط برای خودت است و با کسی به اشتراک گذاشته نمی‌شود.</span>
        </section>

        {#if periodGaps.length}
          <section class="stack-s">
            <div class="section-title"><h2>تاریخچه</h2></div>
            <div class="card list">
              {#each periodGaps as p (p.id)}
                <div class="list-item">
                  <IconTile icon="drop" tone="rose" size={38} />
                  <div class="grow">
                    <b class="small">{jDate(p.start)}</b>
                    <div class="tiny muted">
                      {p.length ? `${fa(p.length)} روز پریود` : 'در جریان'}{p.cycle ? `، چرخه ${fa(p.cycle)} روزه` : ''}
                    </div>
                  </div>
                  <button class="icon-btn sm plain" onclick={() => removePeriod(p)} aria-label="حذف"><Icon name="trash" size={18} /></button>
                </div>
              {/each}
            </div>
          </section>
        {/if}

        <p class="card tinted small notice">
          <Icon name={d.settings.share ? 'users' : 'lock'} size={18} />
          {d.settings.share && session.partner
            ? `${session.partner.name} روزهای پریود و PMS تو را می‌بیند و دستیارش برای همان روزها پیشنهاد می‌دهد.`
            : 'تقویمت فقط برای خودت است.'}
        </p>
      {/if}

      {#if d.partner}
        {@const ps = d.partner.status}
        <section class="card stack-s partner">
          <div class="row">
            <IconTile icon={cyclePhases[ps.phase]?.icon} tone={cyclePhases[ps.phase]?.tone} size={48} />
            <div class="grow">
              <span class="tiny muted">تقویم {d.partner.name}</span>
              <b style="display:block">
                {ps.phase === 'period' ? `روز ${fa(ps.period_day)} پریود` : ps.phase === 'pms' ? 'روزهای PMS' : ps.phase === 'late' ? 'پریود کمی دیر کرده' : 'روزهای عادی'}
              </b>
            </div>
          </div>
          <p class="small ink-2">
            {#if ps.phase === 'period'}این روزها برنامه سبک بگذار و کارهای خانه را تو انجام بده.
            {:else if ps.phase === 'pms'}ممکن است حساس‌تر یا خسته‌تر باشد؛ صبورتر باش. پریود احتمالاً {relDays(ps.days_to_next)}.
            {:else if ps.phase === 'normal'}پریود بعدی احتمالاً {relDays(ps.days_to_next)}، {jDate(ps.next_start, { year: false })}.
            {:else}ممکن است دیر شروع شود؛ چیزی نپرس که فشار بیاورد، فقط هوایش را داشته باش.{/if}
          </p>
          {#if d.partner.comforts?.length}
            <span class="small bold">چیزهایی که این روزها حالش را خوب می‌کند:</span>
            <div class="chips wrap">
              {#each d.partner.comforts as k}<span class="chip"><Icon name={comfortBy[k]?.icon} size={15} /> {comfortBy[k]?.label}</span>{/each}
            </div>
          {/if}
        </section>
      {:else if !female}
        <Empty icon="calendar-dots" tone="rose" title="تقویم چرخه" text={`اگر ${session.partner?.name ?? 'پارتنرت'} تقویم چرخه‌اش را فعال کند و با تو به اشتراک بگذارد، اینجا روزهای پریود و PMS و چیزهایی که حالش را خوب می‌کند را می‌بینی.`} />
      {/if}

      <p class="tiny muted center">پیش‌بینی‌ها تخمینی‌اند و جای مشاوره پزشکی را نمی‌گیرند؛ در چرخه‌های نامنظم ممکن است خطا داشته باشند.</p>
    </div>
  {/if}
</div>

<Sheet bind:open={dateSheet} title={dateAction === 'start' ? 'شروع پریود' : 'پایان پریود'}>
  <DateField bind:value={dateValue} label="کدام روز؟" past={1} future={0} quick={[{ label: 'امروز', days: 0 }, { label: 'دیروز', days: -1 }]} />
  {#snippet footer()}
    <button class="btn" disabled={!dateValue} onclick={confirmDate}>ثبت</button>
  {/snippet}
</Sheet>

<Sheet bind:open={settingsOpen} title="تنظیمات تقویم">
  {#if edit}
    <div class="stack">
      <div class="steppers">
        {#each [['cycle_len', 'طول چرخه', 20, 45], ['period_len', 'طول پریود', 2, 10], ['pms_days', 'روزهای PMS', 0, 10]] as [k, label, min, max]}
          <div class="stepper">
            <span class="tiny muted">{label}</span>
            <div class="row">
              <button type="button" class="icon-btn sm" onclick={() => (edit[k] = Math.min(max, edit[k] + 1))} aria-label="بیشتر"><Icon name="plus" size={16} /></button>
              <b class="num">{fa(edit[k])}</b>
              <button type="button" class="icon-btn sm" onclick={() => (edit[k] = Math.max(min, edit[k] - 1))} aria-label="کمتر">−</button>
            </div>
          </div>
        {/each}
      </div>
      <p class="tiny muted">وقتی چند پریود ثبت کرده باشی، طول چرخه و پریود از ثبت‌هایت محاسبه می‌شود.</p>
      <div class="field">
        <span>چیزهایی که حالت را بهتر می‌کند</span>
        <div class="chips wrap">
          {#each comforts as c}
            <button type="button" class="chip" class:on={edit.comforts.includes(c.key)} onclick={() => (edit.comforts = toggle(edit.comforts, c.key))}><Icon name={c.icon} size={15} /> {c.label}</button>
          {/each}
        </div>
      </div>
      {#if session.partner}
        <label class="switch-row card tinted">
          <span class="grow"><b>{session.partner.name} هم باخبر باشد</b><br /><span class="muted small">فقط روزهای پریود و PMS، نه علائم.</span></span>
          <span class="switch"><input type="checkbox" bind:checked={edit.share} /><i></i></span>
        </label>
      {/if}
      <label class="switch-row">
        <span class="grow"><b>تقویم فعال باشد</b><br /><span class="muted small">با خاموش کردن، پیش‌بینی و یادآوری متوقف می‌شود؛ ثبت‌ها می‌مانند.</span></span>
        <span class="switch"><input type="checkbox" bind:checked={edit.enabled} /><i></i></span>
      </label>
    </div>
  {/if}
  {#snippet footer()}
    <button class="btn" onclick={saveSettings}>ذخیره</button>
  {/snippet}
</Sheet>

<style>
  .h { font-size: 15px; }
  .ring-card { position: relative; display: grid; place-items: center; padding: 22px; }
  .ring { width: min(240px, 70vw); transform: rotate(0deg); }
  .track { fill: none; stroke: var(--surface-2); stroke-width: 18; }
  .seg { fill: none; stroke-width: 18; stroke-linecap: round; transform: rotate(-90deg); transform-origin: 100px 100px; }
  .seg.period { stroke: #d0646a; }
  .seg.pms { stroke: color-mix(in srgb, #8565c2 55%, var(--surface)); }
  .dot { fill: var(--surface); stroke: var(--ink); stroke-width: 4; }
  .ring-center { position: absolute; display: flex; flex-direction: column; align-items: center; gap: 2px; }
  .day { font-size: 44px; line-height: 1.1; color: var(--brand); }
  .info { display: flex; flex-direction: column; gap: 2px; }
  .info b { font-size: 16px; }
  .notice { display: flex; gap: 8px; align-items: flex-start; }
  .notice :global(svg) { flex: none; margin-top: 2px; color: var(--brand); }
  .steppers { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; }
  .stepper { display: flex; flex-direction: column; align-items: center; gap: 4px; padding: 10px 4px; border-radius: 14px; background: var(--surface-2); }
  .stepper b { min-width: 28px; text-align: center; font-size: 18px; }
  .stepper .icon-btn { font-size: 18px; font-weight: 800; }
  .partner { background: linear-gradient(135deg, var(--surface), color-mix(in srgb, #d0646a 8%, var(--surface))); }
</style>
