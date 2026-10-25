<script>
  // Phosphor duotone icons: rounded, soft and minimal. weight="fill" is used for active states.
  import { icons, aliases } from '../lib/icons.js';

  let { name, size = 22, weight = 'duotone', class: cls = '' } = $props();

  // Icons with a direction that must mirror in RTL.
  const mirrored = new Set(['logout', 'sign-out']);

  const inner = $derived.by(() => {
    const set = icons[name] ?? icons[aliases[name]];
    const raw = set?.[weight] ?? set?.duotone ?? '';
    return raw.replace(/^<svg[^>]*>/, '').replace(/<\/svg>\s*$/, '');
  });
</script>

<svg
  class={cls}
  class:mirror={mirrored.has(name)}
  width={size}
  height={size}
  viewBox="0 0 256 256"
  fill="currentColor"
  aria-hidden="true">{@html inner}</svg>

<style>
  svg { flex: none; display: inline-block; vertical-align: middle; }
  .mirror { transform: scaleX(-1); }
</style>
