<script>
  // Invite link landing: /join/CODE. Signed out → sign up straight into the couple; signed in → confirm.
  import Welcome from './Welcome.svelte';
  import Logo from '../components/Logo.svelte';
  import { api } from '../lib/api.js';
  import { session, setSession, navigate, toast, toastError, clearCache } from '../lib/state.svelte.js';

  let { params } = $props();
  const code = (params?.code || '').toUpperCase();
  let busy = $state(false);

  async function join() {
    busy = true;
    try {
      setSession(await api.post('/couple/join', { code }));
      clearCache();
      toast('به هم وصل شدید 💞', { type: 'success' });
      navigate('/', { replace: true });
    } catch (e) {
      toastError(e);
    } finally {
      busy = false;
    }
  }
</script>

{#if !session.me}
  <Welcome inviteCode={code} />
{:else}
  <div class="page bare">
    <div class="card stack center" style="margin-top: 12vh">
      <div style="display:grid;place-items:center"><Logo size={110} /></div>
      {#if session.partner}
        <h2>شما الان به {session.partner.name} وصل هستید</h2>
        <a class="btn block" href="/">بازگشت به خانه</a>
      {:else}
        <h2>اتصال به فضای مشترک</h2>
        <p class="ink-2">با کد <b class="num">{code}</b> به پارتنرتان وصل می‌شوید. علایق و خاطراتی که تا الان ثبت کرده‌اید هم با شما می‌آیند.</p>
        <button class="btn block" disabled={busy} onclick={join}>{busy ? 'در حال اتصال…' : 'اتصال'}</button>
        <a class="btn ghost block" href="/">بعداً</a>
      {/if}
    </div>
  </div>
{/if}
