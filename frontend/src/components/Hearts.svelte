<script>
  import Icon from './Icon.svelte';

  let { value = $bindable(0), readonly = false, size = 28 } = $props();
  const labels = ['', 'نه چندان', 'معمولی', 'خوب', 'خیلی خوب', 'فوق‌العاده'];
</script>

<div class="hearts" role={readonly ? 'img' : 'radiogroup'} aria-label="امتیاز {value} از ۵">
  {#each [1, 2, 3, 4, 5] as n}
    {#if readonly}
      <span class:on={n <= value}><Icon name="heart" {size} weight={n <= value ? 'fill' : 'duotone'} /></span>
    {:else}
      <button type="button" role="radio" aria-checked={value === n} aria-label={labels[n]} class:on={n <= value} onclick={() => (value = n)}>
        <Icon name="heart" {size} weight={n <= value ? 'fill' : 'duotone'} />
      </button>
    {/if}
  {/each}
  {#if !readonly && value}<span class="lbl">{labels[value]}</span>{/if}
</div>

<style>
  .hearts { display: flex; align-items: center; gap: 2px; }
  button, span { border: 0; background: none; padding: 0 1px; line-height: 0; color: var(--line); cursor: pointer; transition: transform .15s var(--ease), color .15s; }
  span { cursor: default; }
  .on { color: var(--accent); }
  button:active { transform: scale(1.25); }
  .lbl { font-size: 13px; line-height: 1.6; color: var(--ink-2); font-weight: 700; margin-inline-start: 8px; }
</style>
