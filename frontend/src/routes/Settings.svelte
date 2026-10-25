<script>
  import Icon from '../components/Icon.svelte';
  import Avatar from '../components/Avatar.svelte';
  import DateField from '../components/DateField.svelte';
  import InviteCard from '../components/InviteCard.svelte';
  import Sheet from '../components/Sheet.svelte';
  import Logo from '../components/Logo.svelte';
  import IconTile from '../components/IconTile.svelte';
  import ProBadge from '../components/ProBadge.svelte';
  import { api } from '../lib/api.js';
  import { session, setSession, back, navigate, clearCache, confirmDialog, toast, toastError, applyTheme, query, invalidate, isPro, openPaywall } from '../lib/state.svelte.js';
  import { avatars, themes, genders } from '../lib/constants.js';
  import { jDate, toman } from '../lib/format.js';

  let name = $state(session.me.name);
  let avatar = $state(session.me.avatar);
  let birthday = $state(session.me.birthday);
  let gender = $state(session.me.gender ?? '');
  let anniversary = $state(session.couple.anniversary);
  const profileDirty = $derived(name !== session.me.name || avatar !== session.me.avatar || birthday !== session.me.birthday || gender !== (session.me.gender ?? ''));

  let deleteOpen = $state(false);
  let password = $state('');

  async function saveProfile() {
    try {
      setSession(await api.patch('/me', { name, avatar, birthday, gender }));
      toast('ذخیره شد', { type: 'success' });
    } catch (e) {
      toastError(e);
    }
  }

  // Anniversary saves as soon as a full date is picked.
  $effect(() => {
    if (anniversary === session.couple.anniversary) return;
    api.patch('/couple', { anniversary }).then(setSession).then(() => toast('تاریخ آشنایی ذخیره شد', { type: 'success' })).catch(toastError);
  });

  async function setTheme(t) {
    if (t !== 'rose' && !isPro()) return openPaywall('themes');
    applyTheme(t);
    try {
      setSession(await api.patch('/couple', { theme: t }));
    } catch (e) {
      applyTheme(session.couple.theme);
      toastError(e);
    }
  }

  const billing = query('/billing');
  const pro = $derived(session.couple?.pro);
  const planTitle = (id) => (id === 'yearly' ? 'سالانه' : id === 'monthly' ? 'ماهانه' : id);

  async function cancelRenewal() {
    const ok = await confirmDialog({
      title: 'تمدید خودکار لغو شود؟',
      body: `پرو تا ${jDate(pro.until.slice(0, 10))} فعال می‌ماند و بعد از آن تمدید نمی‌شود.`,
      confirm: 'لغو تمدید',
      danger: true,
    });
    if (!ok) return;
    try {
      setSession(await api.post('/billing/cancel'));
      invalidate('/billing');
      toast('تمدید خودکار لغو شد');
    } catch (e) {
      toastError(e);
    }
  }

  async function leave() {
    const ok = await confirmDialog({
      title: 'قطع اتصال از پارتنر؟',
      body: 'یک فضای تازه برایت ساخته می‌شود و موارد خودت با تو می‌آیند. خاطراتی که پارتنرت ثبت کرده پیش او می‌ماند.',
      confirm: 'قطع اتصال',
      danger: true,
    });
    if (!ok) return;
    try {
      setSession(await api.post('/couple/leave'));
      clearCache();
      toast('اتصال قطع شد');
    } catch (e) {
      toastError(e);
    }
  }

  async function newCode() {
    try {
      setSession(await api.post('/couple/invite'));
      toast('کد دعوت جدید ساخته شد؛ کد قبلی دیگر کار نمی‌کند');
    } catch (e) {
      toastError(e);
    }
  }

  async function logout() {
    await api.post('/auth/logout').catch(() => {});
    setSession(null);
    clearCache();
    navigate('/welcome', { replace: true });
  }

  async function deleteAccount() {
    try {
      await api.del('/me', { password });
      setSession(null);
      clearCache();
      navigate('/welcome', { replace: true });
      toast('حساب و اطلاعاتت حذف شد');
    } catch (e) {
      toastError(e);
    }
  }
</script>

<div class="page bare">
  <div class="page-head">
    <button class="icon-btn" onclick={() => back('/')} aria-label="بازگشت"><Icon name="back" /></button>
    <h1 class="grow">تنظیمات</h1>
  </div>

  <div class="stack">
    <section class="card stack">
      <div class="row">
        <Avatar user={{ name, avatar }} size={56} />
        <div class="grow"><b>{session.me.name}</b><div class="muted small ltr-text">{session.me.email}</div></div>
      </div>
      <div class="avatars">
        {#each avatars as a}<button class="av" class:on={avatar === a} onclick={() => (avatar = a)} aria-label={a}><Icon name={a} size={22} /></button>{/each}
      </div>
      <label class="field"><span>نام</span><input class="input" bind:value={name} maxlength="40" /></label>
      <DateField bind:value={birthday} label="تاریخ تولد" optional past={90} future={0} />
      <div class="field">
        <span>جنسیت <span class="hint">(اختیاری؛ برای امکاناتی مثل تقویم چرخه)</span></span>
        <div class="segmented">
          {#each genders as g}
            <button type="button" class:on={gender === g.key} onclick={() => (gender = gender === g.key ? '' : g.key)}><Icon name={g.icon} size={16} /> {g.label}</button>
          {/each}
        </div>
      </div>
      {#if gender === 'female' && session.me.gender === 'female'}
        <a class="btn line sm" href="/cycle"><Icon name="calendar-dots" size={16} /> تقویم چرخه و PMS</a>
      {/if}
      {#if profileDirty}<button class="btn fade-in" onclick={saveProfile}>ذخیره پروفایل</button>{/if}
    </section>

    <section class="card stack">
      <h2 class="h"><Icon name="users" size={18} /> فضای مشترک</h2>
      {#if session.partner}
        <div class="row">
          <Avatar user={session.partner} size={44} />
          <div class="grow"><b>{session.partner.name}</b><div class="muted small">به هم وصل هستید</div></div>
        </div>
      {:else}
        <InviteCard />
        <button class="btn ghost sm" onclick={newCode}>ساختن کد دعوت جدید</button>
      {/if}
      <DateField bind:value={anniversary} label="تاریخ آشنایی یا شروع رابطه" hint="برای شمارنده روزها و سالگرد" optional past={60} future={0} />
    </section>

    <section class="card stack-s sub" class:active={pro?.active}>
      <h2 class="h"><Icon name="crown-simple" size={18} /> اشتراک</h2>
      {#if pro?.active}
        <div class="row">
          <IconTile icon="crown-simple" tone="butter" size={48} />
          <div class="grow">
            <b class="row" style="gap: 6px">Everpair پرو <ProBadge label="فعال" /></b>
            <span class="small muted">طرح {planTitle(pro.plan)}، {pro.auto_renew ? 'تمدید خودکار در' : 'فعال تا'} {jDate(pro.until.slice(0, 10))}</span>
          </div>
        </div>
        <p class="small ink-2">برای هر دو نفر{session.partner ? ` (تو و ${session.partner.name})` : ''} فعال است.</p>
        <div class="row">
          <button class="btn soft sm grow" onclick={() => openPaywall()}>تمدید یا تغییر طرح</button>
          {#if pro.auto_renew}<button class="btn ghost sm" onclick={cancelRenewal}>لغو تمدید خودکار</button>{/if}
        </div>
      {:else}
        <div class="row">
          <IconTile icon="crown-simple" tone="butter" size={48} />
          <div class="grow">
            <b>نسخه رایگان</b>
            <span class="small muted" style="display:block">دستیار کامل، تاریخچه، روند ۳۰ روزه حال، همه بازی‌ها و تم‌ها با پرو.</span>
          </div>
        </div>
        <button class="btn" onclick={() => openPaywall()}><Icon name="crown-simple" size={18} weight="fill" /> ارتقا به پرو</button>
      {/if}
      {#if billing.data?.payments?.length}
        <details class="receipts">
          <summary class="small bold"><Icon name="receipt" size={16} /> پرداخت‌ها</summary>
          <div class="list">
            {#each billing.data.payments as p (p.id)}
              <div class="list-item small">
                <span class="grow">
                  <b>{planTitle(p.plan)}</b> <span class="muted">({p.paid_by})</span><br />
                  <span class="tiny muted num" dir="ltr">{p.ref}</span>
                </span>
                <span class="end">
                  <b class="num">{toman(p.amount)}</b><br />
                  <span class="tiny muted">{jDate(p.created_at.slice(0, 10))}{p.provider === 'mock' ? '، آزمایشی' : ''}</span>
                </span>
              </div>
            {/each}
          </div>
        </details>
      {/if}
    </section>

    <section class="card stack-s">
      <h2 class="h"><Icon name="palette" size={18} /> تم فضای مشترک</h2>
      <p class="muted small">برای هر دو نفر اعمال می‌شود.</p>
      <div class="themes">
        {#each themes as t}
          <button class="theme" class:on={session.couple.theme === t.key} onclick={() => setTheme(t.key)} aria-label={t.label}>
            <span class="swatch" style:background={t.color}>
              <i style:background={t.ink}></i>
              {#if t.key !== 'rose' && !isPro()}<span class="lock"><Icon name="crown-simple" size={12} weight="fill" /></span>{/if}
            </span>
            <span class="tiny">{t.label}</span>
          </button>
        {/each}
      </div>
    </section>

    <section class="card stack-s">
      <h2 class="h"><Icon name="shield" size={18} /> حریم خصوصی</h2>
      <ul class="privacy small ink-2">
        <li>علایقی که «فقط برای خودم» علامت می‌زنی و یادداشت‌های سورپرایز، هیچ‌وقت به پارتنرت نشان داده نمی‌شوند.</li>
        <li>عکس‌ها فقط برای شما دو نفر قابل دیدن هستند.</li>
        <li>پیشنهادها فقط از اطلاعاتی ساخته می‌شوند که خودتان ثبت کرده‌اید.</li>
      </ul>
      <a class="btn line" href="/api/me/export" download><Icon name="download" size={18} /> دریافت نسخه‌ای از اطلاعاتم</a>
    </section>

    <section class="stack-s">
      {#if session.partner}<button class="btn line" onclick={leave}>قطع اتصال از {session.partner.name}</button>{/if}
      <button class="btn soft" onclick={logout}><Icon name="logout" size={18} /> خروج از حساب</button>
      <button class="btn ghost danger-text" onclick={() => (deleteOpen = true)}>حذف حساب</button>
    </section>

    <div class="about">
      <Logo size={48} />
      <span class="tiny muted">Everpair، نسخه ۱.۰</span>
    </div>
  </div>
</div>

<Sheet bind:open={deleteOpen} title="حذف حساب">
  <div class="stack">
    <p class="ink-2">همه علایق، یادداشت‌ها، عکس‌ها و خاطراتی که ثبت کرده‌ای برای همیشه حذف می‌شوند. این کار برگشت‌پذیر نیست.</p>
    <label class="field"><span>برای تأیید، رمز عبورت را وارد کن</span><input class="input ltr" type="password" bind:value={password} autocomplete="current-password" /></label>
  </div>
  {#snippet footer()}
    <button class="btn danger" disabled={!password} onclick={deleteAccount}>حذف همیشگی</button>
  {/snippet}
</Sheet>

<style>
  .h { font-size: 16px; display: flex; align-items: center; gap: 8px; }
  .ltr-text { direction: ltr; text-align: right; }
  .avatars { display: grid; grid-template-columns: repeat(8, 1fr); gap: 6px; }
  .av { aspect-ratio: 1; border-radius: 12px; border: 2px solid transparent; background: var(--surface-2); color: var(--ink-2); display: grid; place-items: center; cursor: pointer; }
  .av.on { border-color: var(--brand); background: var(--brand-soft); color: var(--brand); }
  .themes { display: grid; grid-template-columns: repeat(5, 1fr); gap: 8px; }
  .theme { display: flex; flex-direction: column; align-items: center; gap: 6px; border: 0; background: none; cursor: pointer; color: var(--ink-2); font-weight: 700; }
  .swatch { width: 52px; height: 52px; border-radius: 18px; display: grid; place-items: center; border: 3px solid transparent; transition: transform .15s; }
  .swatch i { width: 18px; height: 18px; border-radius: 50%; }
  .swatch { position: relative; }
  .lock { position: absolute; bottom: -4px; inset-inline-end: -4px; width: 20px; height: 20px; border-radius: 50%; display: grid; place-items: center; background: #b48a1c; color: #fff; box-shadow: 0 0 0 2px var(--surface); }
  .sub.active { background: linear-gradient(135deg, color-mix(in srgb, #b48a1c 10%, var(--surface)), var(--surface)); }
  .receipts summary { cursor: pointer; display: flex; align-items: center; gap: 6px; list-style: none; color: var(--ink-2); }
  .end { text-align: end; }
  .theme.on .swatch { border-color: var(--ink); transform: scale(1.06); }
  .privacy { margin: 0; padding-inline-start: 18px; display: flex; flex-direction: column; gap: 6px; }
  .danger-text { color: var(--bad); }
  .about { display: flex; flex-direction: column; align-items: center; gap: 6px; padding: 16px 0 8px; opacity: .8; }
  @media (max-width: 380px) { .avatars { grid-template-columns: repeat(6, 1fr); } }
</style>
