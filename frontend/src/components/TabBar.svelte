<script>
  import Icon from './Icon.svelte';
  import { route } from '../lib/state.svelte.js';

  const tabs = [
    { href: '/', icon: 'home', label: 'خانه' },
    { href: '/interests', icon: 'heart', label: 'علایق' },
    { href: '/plan', icon: 'calendar', label: 'برنامه' },
    { href: '/memories', icon: 'image', label: 'خاطرات' },
    { href: '/play', icon: 'play', label: 'بازی' },
  ];

  const active = (href) => (href === '/' ? route.path === '/' : route.path.startsWith(href));
</script>

<nav aria-label="ناوبری اصلی">
  {#each tabs as t}
    <a href={t.href} class:on={active(t.href)} aria-current={active(t.href) ? 'page' : undefined}>
      <span class="pill"><Icon name={t.icon} size={22} weight={active(t.href) ? 'fill' : 'duotone'} /></span>
      <span class="label">{t.label}</span>
    </a>
  {/each}
</nav>

<style>
  nav {
    position: fixed; z-index: 40; bottom: 0; inset-inline: 0;
    height: calc(var(--tabbar-h) + var(--safe-b)); padding: 6px 8px var(--safe-b);
    display: grid; grid-template-columns: repeat(5, 1fr);
    background: color-mix(in srgb, var(--surface) 86%, transparent);
    backdrop-filter: saturate(1.6) blur(18px);
    -webkit-backdrop-filter: saturate(1.6) blur(18px);
    border-top: 1px solid color-mix(in srgb, var(--line) 70%, transparent);
  }
  a {
    display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 2px;
    color: var(--muted); font-size: 11.5px; font-weight: 700;
    transition: color .2s;
  }
  .pill { width: 52px; height: 30px; border-radius: 99px; display: grid; place-items: center; transition: background .25s var(--ease), transform .2s var(--ease); }
  a.on { color: var(--brand); }
  a.on .pill { background: var(--brand-soft); }
  a:active .pill { transform: scale(.9); }
  @media (min-width: 720px) {
    nav { max-width: 520px; margin: 0 auto 14px; border-radius: 24px; border: 1px solid var(--line); box-shadow: var(--shadow-l); height: var(--tabbar-h); padding-bottom: 6px; }
  }
</style>
