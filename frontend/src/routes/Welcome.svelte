<script>
  import Logo from '../components/Logo.svelte';
  import { api } from '../lib/api.js';
  import { setSession, navigate } from '../lib/state.svelte.js';
  import IconTile from '../components/IconTile.svelte';

  let { inviteCode = '', inviterName = '' } = $props();

  let mode = $state(inviteCode ? 'signup' : 'welcome');
  let name = $state('');
  let email = $state('');
  let password = $state('');
  let showPass = $state(false);
  let busy = $state(false);
  let error = $state('');

  async function submit(e) {
    e.preventDefault();
    error = '';
    busy = true;
    try {
      const data =
        mode === 'signup'
          ? await api.post('/auth/signup', { name, email, password, invite_code: inviteCode })
          : await api.post('/auth/login', { email, password });
      setSession(data);
      navigate(mode === 'signup' ? '/onboarding' : '/', { replace: true });
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }
</script>

<div class="welcome">
  <div class="hero">
    <div class="glow"></div>
    <Logo size={150} animate />
    <h1>Everpair</h1>
    {#if inviterName}
      <p class="tagline"><b>{inviterName}</b> شما را به فضای مشترکتان دعوت کرده است</p>
    {:else}
      <p class="tagline">فضای خصوصی شما دو نفر؛<br />برای شناختن هم، سورپرایز کردن و ساختن خاطره.</p>
    {/if}
  </div>

  <div class="panel">
    {#if mode === 'welcome'}
      <div class="stack fade-in">
        <ul class="perks">
          <li><IconTile icon="heart" tone="rose" size={38} /> علایق هم را یک‌جا داشته باشید</li>
          <li><IconTile icon="gift" tone="peach" size={38} /> پیشنهاد سورپرایز متناسب با سلیقه پارتنر</li>
          <li><IconTile icon="camera" tone="sky" size={38} /> دفتر خاطرات مشترک از دیت‌هایتان</li>
        </ul>
        <button class="btn block" onclick={() => (mode = 'signup')}>شروع کنیم</button>
        <button class="btn ghost block" onclick={() => (mode = 'login')}>حساب دارم، ورود</button>
      </div>
    {:else}
      <form class="stack fade-in" onsubmit={submit}>
        <div class="segmented" role="tablist">
          <button type="button" class:on={mode === 'signup'} onclick={() => (mode = 'signup')}>ثبت‌نام</button>
          <button type="button" class:on={mode === 'login'} onclick={() => (mode = 'login')}>ورود</button>
        </div>
        {#if mode === 'signup'}
          <label class="field">
            <span>اسم شما</span>
            <input class="input" bind:value={name} autocomplete="given-name" placeholder="مثلاً سارا" required maxlength="40" />
          </label>
        {/if}
        <label class="field">
          <span>ایمیل</span>
          <input class="input ltr" type="email" bind:value={email} autocomplete="email" inputmode="email" placeholder="you@example.com" required />
        </label>
        <label class="field">
          <span>رمز عبور</span>
          <div class="pass">
            <input
              class="input ltr"
              type={showPass ? 'text' : 'password'}
              bind:value={password}
              autocomplete={mode === 'signup' ? 'new-password' : 'current-password'}
              minlength={mode === 'signup' ? 8 : undefined}
              placeholder={mode === 'signup' ? 'حداقل ۸ کاراکتر' : ''}
              required
            />
            <button type="button" class="toggle" onclick={() => (showPass = !showPass)}>{showPass ? 'پنهان' : 'نمایش'}</button>
          </div>
        </label>
        {#if error}<p class="error-text" role="alert">{error}</p>{/if}
        <button class="btn block" disabled={busy}>{busy ? 'یک لحظه…' : mode === 'signup' ? 'ساختن فضای ما' : 'ورود'}</button>
        {#if mode === 'signup'}
          <p class="muted tiny center">اطلاعات شما خصوصی است و فقط با پارتنرتان، آن هم به انتخاب خودتان، به اشتراک گذاشته می‌شود.</p>
        {/if}
      </form>
    {/if}
  </div>
</div>

<style>
  .welcome { min-height: 100dvh; display: flex; flex-direction: column; max-width: 480px; margin: 0 auto; padding: calc(20px + var(--safe-t)) 22px calc(24px + var(--safe-b)); }
  .hero { flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: center; text-align: center; gap: 10px; position: relative; min-height: 300px; }
  .glow { position: absolute; width: 280px; height: 280px; border-radius: 50%; background: radial-gradient(circle, var(--brand-tint) 0%, transparent 70%); opacity: .55; filter: blur(10px); z-index: -1; }
  h1 { font-size: 34px; letter-spacing: .02em; font-weight: 800; color: var(--brand); margin-top: 8px; }
  .tagline { color: var(--ink-2); font-size: 16px; line-height: 1.9; }
  .panel { background: var(--surface); border-radius: var(--radius-l); padding: 22px; box-shadow: var(--shadow-l); }
  .perks { list-style: none; padding: 0; margin: 0 0 6px; display: flex; flex-direction: column; gap: 12px; }
  .perks li { display: flex; align-items: center; gap: 12px; font-weight: 600; color: var(--ink-2); }
  .pass { position: relative; }
  .pass .input { padding-inline-start: 70px; }
  .toggle { position: absolute; left: 8px; top: 50%; transform: translateY(-50%); border: 0; background: var(--surface-2); color: var(--ink-2); border-radius: 10px; padding: 4px 10px; font-size: 12px; font-weight: 700; cursor: pointer; }
</style>
