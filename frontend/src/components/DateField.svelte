<script>
  // Jalali date picker built from native selects: familiar, accessible, and fast on phones.
  import { isoToJalali, jalaliToIso, jalaliMonths, jalaliMonthLength, todayIso } from '../lib/jalali.js';
  import { fa } from '../lib/format.js';

  let { value = $bindable(''), label = '', hint = '', past = 80, future = 3, optional = false, quick = [] } = $props();

  const [thisYear] = isoToJalali(todayIso());
  const years = $derived(Array.from({ length: past + future + 1 }, (_, i) => thisYear + future - i));

  const parts = $derived(value ? isoToJalali(value) : [0, 0, 0]);
  const days = $derived(Array.from({ length: parts[0] ? jalaliMonthLength(parts[0], parts[1] || 1) : 31 }, (_, i) => i + 1));

  function set(i, v) {
    const [ty, tm, td] = isoToJalali(todayIso());
    const p = value ? [...parts] : [ty, tm, td];
    p[i] = Number(v);
    if (!p[0] || !p[1] || !p[2]) return;
    p[2] = Math.min(p[2], jalaliMonthLength(p[0], p[1]));
    value = jalaliToIso(p[0], p[1], p[2]);
  }

  function shift(daysOffset) {
    const d = new Date();
    d.setDate(d.getDate() + daysOffset);
    value = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
  }
</script>

<div class="field">
  {#if label}<span>{label} {#if hint}<span class="hint">({hint})</span>{/if}</span>{/if}
  <div class="pick">
    <select class="select" aria-label="روز" value={parts[2] || ''} onchange={(e) => set(2, e.currentTarget.value)}>
      {#if !value}<option value="">روز</option>{/if}
      {#each days as d}<option value={d}>{fa(d)}</option>{/each}
    </select>
    <select class="select month" aria-label="ماه" value={parts[1] || ''} onchange={(e) => set(1, e.currentTarget.value)}>
      {#if !value}<option value="">ماه</option>{/if}
      {#each jalaliMonths as m, i}<option value={i + 1}>{m}</option>{/each}
    </select>
    <select class="select" aria-label="سال" value={parts[0] || ''} onchange={(e) => set(0, e.currentTarget.value)}>
      {#if !value}<option value="">سال</option>{/if}
      {#each years as y}<option value={y}>{fa(y)}</option>{/each}
    </select>
  </div>
  {#if quick.length || (optional && value)}
    <div class="chips">
      {#each quick as q}
        <button type="button" class="chip" onclick={() => shift(q.days)}>{q.label}</button>
      {/each}
      {#if optional && value}
        <button type="button" class="chip" onclick={() => (value = '')}>بدون تاریخ</button>
      {/if}
    </div>
  {/if}
</div>

<style>
  .pick { display: grid; grid-template-columns: 1fr 1.6fr 1.2fr; gap: 8px; }
  .select { padding-inline: 12px; text-align: center; text-align-last: center; cursor: pointer; }
  .chips { margin-top: 4px; }
  .chip { height: 32px; font-size: 12.5px; }
</style>
