<script>
  import Icon from './Icon.svelte';
  import { api } from '../lib/api.js';
  import { session, setSession, toast, toastError, clearCache } from '../lib/state.svelte.js';

  let haveCode = $state(false);
  let code = $state('');
  let busy = $state(false);

  const link = $derived(`${location.origin}/join/${session.couple?.invite_code}`);

  async function share() {
    const text = `${session.me.name} تو را به Everpair دعوت کرده؛ فضای خصوصی ما دو نفر 💞`;
    if (navigator.share) {
      try {
        await navigator.share({ title: 'Everpair', text, url: link });
        return;
      } catch (e) {
        if (e.name === 'AbortError') return;
      }
    }
    copy();
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(link);
      toast('لینک دعوت کپی شد', { type: 'success' });
    } catch {
      toast(link);
    }
  }

  async function join(e) {
    e.preventDefault();
    busy = true;
    try {
      setSession(await api.post('/couple/join', { code }));
      clearCache();
      toast('به هم وصل شدید 💞', { type: 'success' });
    } catch (err) {
      toastError(err);
    } finally {
      busy = false;
    }
  }
</script>

<div class="invite card">
  {#if !haveCode}
    <span class="label">کد دعوت شما</span>
    <div class="code num" dir="ltr">{session.couple?.invite_code}</div>
    <div class="row">
      <button class="btn grow" onclick={share}><Icon name="share" size={18} /> ارسال لینک دعوت</button>
      <button class="icon-btn" onclick={copy} aria-label="کپی لینک"><Icon name="copy" size={20} /></button>
    </div>
    <button class="btn ghost sm" onclick={() => (haveCode = true)}>پارتنرم من را دعوت کرده؛ کد دارم</button>
  {:else}
    <form class="stack-s" onsubmit={join}>
      <label class="field">
        <span>کد دعوتی که پارتنرت فرستاده</span>
        <input class="input ltr code-in" bind:value={code} maxlength="6" placeholder="ABC123" autocapitalize="characters" required />
      </label>
      <button class="btn" disabled={busy || code.trim().length < 6}>{busy ? 'در حال اتصال…' : 'اتصال'}</button>
      <button type="button" class="btn ghost sm" onclick={() => (haveCode = false)}>بازگشت</button>
    </form>
  {/if}
</div>

<style>
  .invite { display: flex; flex-direction: column; gap: 12px; text-align: center; }
  .code { font-size: 34px; font-weight: 800; letter-spacing: .3em; color: var(--brand); padding: 6px 0 2px; font-family: ui-monospace, 'SF Mono', Menlo, monospace; }
  .code-in { text-transform: uppercase; letter-spacing: .3em; text-align: center; font-weight: 800; font-size: 20px; }
</style>
