<script>
  // Upgrade sheet: pick a plan, pay with one tap. In mock billing mode the payment completes
  // immediately and nothing is charged; the sheet says so clearly.
  import Sheet from './Sheet.svelte';
  import Icon from './Icon.svelte';
  import IconTile from './IconTile.svelte';
  import { api } from '../lib/api.js';
  import { session, paywall, setSession, invalidate, toastError } from '../lib/state.svelte.js';
  import { proFeatures } from '../lib/constants.js';
  import { toman, jDate } from '../lib/format.js';

  const plans = [
    { id: 'yearly', title: 'سالانه', price: 1_430_000, monthly: 119_000, badge: '۲۰٪ صرفه‌جویی' },
    { id: 'monthly', title: 'ماهانه', price: 149_000, monthly: 149_000 },
  ];

  let plan = $state('yearly');
  let step = $state('plans'); // plans | paying | done
  const chosen = $derived(plans.find((p) => p.id === plan));
  // The feature that triggered the sheet is listed first.
  const features = $derived([...proFeatures].sort((a, b) => (b.feature === paywall.feature) - (a.feature === paywall.feature)));

  $effect(() => {
    if (paywall.open) step = 'plans';
  });

  async function pay() {
    step = 'paying';
    try {
      const [data] = await Promise.all([api.post('/billing/checkout', { plan }), new Promise((r) => setTimeout(r, 1100))]);
      setSession(data);
      invalidate('/');
      step = 'done';
    } catch (e) {
      step = 'plans';
      toastError(e);
    }
  }
</script>

<Sheet bind:open={paywall.open} title={step === 'done' ? '' : 'Everpair پرو'}>
  {#if step === 'done'}
    <div class="done fade-in">
      <IconTile icon="crown-simple" tone="butter" size={84} radius={30} />
      <h2>به Everpair پرو خوش آمدید</h2>
      <p class="ink-2">پرو برای هر دو نفر{session.partner ? ` (تو و ${session.partner.name})` : ''} فعال شد.</p>
      {#if session.couple?.pro?.until}
        <p class="muted small">اعتبار تا {jDate(session.couple.pro.until.slice(0, 10))}</p>
      {/if}
    </div>
  {:else if step === 'paying'}
    <div class="paying">
      <span class="spin"><Icon name="circle-notch" size={44} /></span>
      <b>در حال پرداخت {toman(chosen.price)}…</b>
      <span class="muted small">درگاه پرداخت آزمایشی</span>
    </div>
  {:else}
    <div class="stack">
      <div class="hero">
        <IconTile icon="crown-simple" tone="butter" size={56} radius={20} />
        <div>
          <b>همه امکانات، برای هر دو نفر</b>
          <p class="small ink-2">یک اشتراک، برای تو و {session.partner?.name ?? 'پارتنرت'}.</p>
        </div>
      </div>


      <div class="plans" role="radiogroup" aria-label="انتخاب طرح">
        {#each plans as p (p.id)}
          <button type="button" role="radio" aria-checked={plan === p.id} class="plan" class:on={plan === p.id} onclick={() => (plan = p.id)}>
            {#if p.badge}<span class="badge">{p.badge}</span>{/if}
            <span class="radio"><i></i></span>
            <span class="grow">
              <b>{p.title}</b>
              <span class="small muted">ماهی {toman(p.monthly, { compact: true })} تومان</span>
            </span>
            <b class="price num">{toman(p.price)}</b>
          </button>
        {/each}
      </div>

      <ul class="features" aria-label="امکانات پرو">
        {#each features as f (f.feature)}
          <li class:hl={f.feature === paywall.feature}>
            <IconTile icon={f.icon} tone={f.feature === paywall.feature ? 'butter' : 'brand'} size={36} radius={12} />
            <span><b>{f.title}</b><span class="small muted">{f.text}</span></span>
          </li>
        {/each}
      </ul>
    </div>
  {/if}

  {#snippet footer()}
    {#if step === 'done'}
      <button class="btn" onclick={() => (paywall.open = false)}>شروع استفاده</button>
    {:else if step === 'plans'}
      <div class="pay-wrap">
        <button class="btn block" onclick={pay}><Icon name="credit-card" size={18} /> پرداخت {toman(chosen.price)}</button>
        <span class="tiny muted center">پرداخت آزمایشی است و هیچ مبلغی کسر نمی‌شود. هر زمان می‌توانی تمدید خودکار را لغو کنی.</span>
      </div>
    {/if}
  {/snippet}
</Sheet>

<style>
  .hero { display: flex; gap: 14px; align-items: center; padding: 14px; border-radius: var(--radius); background: linear-gradient(135deg, color-mix(in srgb, #b48a1c 12%, var(--surface)), var(--surface-2)); }
  .features { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 10px; }
  .features li { display: flex; gap: 12px; align-items: center; padding: 4px; border-radius: 14px; }
  .features li.hl { background: color-mix(in srgb, #b48a1c 10%, var(--surface)); }
  .features li > span { display: flex; flex-direction: column; line-height: 1.6; }
  .features b { font-size: 14px; }
  .plans { display: flex; flex-direction: column; gap: 10px; }
  .plan {
    position: relative; display: flex; align-items: center; gap: 12px; padding: 14px; text-align: start;
    border: 2px solid var(--line); border-radius: 18px; background: var(--surface); cursor: pointer; transition: border-color .15s;
  }
  .plan.on { border-color: var(--brand); background: color-mix(in srgb, var(--brand) 5%, var(--surface)); }
  .plan .grow { display: flex; flex-direction: column; }
  .price { font-size: 15px; }
  .radio { width: 22px; height: 22px; border-radius: 50%; border: 2px solid var(--line); display: grid; place-items: center; flex: none; }
  .plan.on .radio { border-color: var(--brand); }
  .plan.on .radio i { width: 10px; height: 10px; border-radius: 50%; background: var(--brand); }
  .badge { position: absolute; top: -10px; inset-inline-start: 16px; background: #b48a1c; color: #fff; font-size: 11px; font-weight: 800; padding: 1px 10px; border-radius: 99px; }
  .pay-wrap { display: flex; flex-direction: column; gap: 8px; width: 100%; }
  .paying, .done { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 10px; text-align: center; min-height: 260px; }
  .spin { display: inline-flex; color: var(--brand); animation: spin 0.9s linear infinite; }
  @keyframes spin { to { transform: rotate(360deg); } }
</style>
