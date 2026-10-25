<script>
  import { session, route, loadSession, navigate, match } from './lib/state.svelte.js';
  import TabBar from './components/TabBar.svelte';
  import Overlays from './components/Overlays.svelte';
  import Paywall from './components/Paywall.svelte';
  import Logo from './components/Logo.svelte';

  import Welcome from './routes/Welcome.svelte';
  import Onboarding from './routes/Onboarding.svelte';
  import Home from './routes/Home.svelte';
  import Interests from './routes/Interests.svelte';
  import Surprise from './routes/Surprise.svelte';
  import Plan from './routes/Plan.svelte';
  import Memories from './routes/Memories.svelte';
  import MemoryDetail from './routes/MemoryDetail.svelte';
  import Play from './routes/Play.svelte';
  import KnowMe from './routes/KnowMe.svelte';
  import Questions from './routes/Questions.svelte';
  import Cards from './routes/Cards.svelte';
  import Settings from './routes/Settings.svelte';
  import Join from './routes/Join.svelte';
  import Mood from './routes/Mood.svelte';
  import History from './routes/History.svelte';
  import Cycle from './routes/Cycle.svelte';
  import Goals from './routes/Goals.svelte';
  import GoalDetail from './routes/GoalDetail.svelte';

  loadSession();

  // [pattern, component, showTabBar]
  const routes = [
    ['/', Home, true],
    ['/interests', Interests, true],
    ['/surprise', Surprise, false],
    ['/plan', Plan, true],
    ['/memories', Memories, true],
    ['/memories/:id', MemoryDetail, false],
    ['/play', Play, true],
    ['/play/know-me', KnowMe, false],
    ['/play/questions', Questions, false],
    ['/play/cards', Cards, false],
    ['/settings', Settings, false],
    ['/mood', Mood, false],
    ['/history', History, false],
    ['/cycle', Cycle, false],
    ['/goals', Goals, false],
    ['/goals/:id', GoalDetail, false],
    ['/onboarding', Onboarding, false],
    ['/join/:code', Join, false],
  ];

  const current = $derived.by(() => {
    for (const [pattern, component, tabs] of routes) {
      const params = match(pattern, route.path);
      if (params) return { component, params, tabs };
    }
    return { component: Home, params: {}, tabs: true };
  });

  // Auth gate: signed-out users only see the welcome screen and invite links.
  $effect(() => {
    if (!session.ready) return;
    const isPublic = route.path === '/welcome' || route.path.startsWith('/join/');
    if (!session.me && !isPublic) navigate('/welcome', { replace: true });
    if (session.me && route.path === '/welcome') navigate('/', { replace: true });
  });
</script>

{#if !session.ready}
  <div class="splash"><Logo size={120} animate /></div>
{:else if !session.me && route.path.startsWith('/join/')}
  <Join params={match('/join/:code', route.path)} />
{:else if !session.me}
  <Welcome />
{:else}
  {#key route.path}
    <current.component params={current.params} />
  {/key}
  {#if current.tabs}<TabBar />{/if}
  <Paywall />
{/if}

<Overlays />

<style>
  .splash { position: fixed; inset: 0; display: grid; place-items: center; }
</style>
