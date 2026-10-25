<script>
  // Brushed infinity mark, redrawn as SVG from the Everpair logo so it stays crisp at any size.
  let { size = 64, animate = false } = $props();
  const d =
    'M94 30L93.72 33L92.89 35.88L91.57 38.52L89.83 40.82L87.76 42.75L85.46 44.25L83.01 45.33L80.48 46L77.96 46.31L75.47 46.28L73.06 45.96L70.74 45.4L68.53 44.63L66.44 43.69L64.45 42.62L62.57 41.43L60.79 40.16L59.08 38.81L57.46 37.41L55.89 35.98L54.38 34.51L52.9 33.02L51.44 31.51L50 30L48.56 28.49L47.1 26.98L45.62 25.49L44.11 24.02L42.54 22.59L40.92 21.19L39.21 19.84L37.43 18.57L35.55 17.38L33.56 16.31L31.47 15.37L29.26 14.6L26.94 14.04L24.53 13.72L22.04 13.69L19.52 14L16.99 14.67L14.54 15.75L12.24 17.25L10.17 19.18L8.43 21.48L7.11 24.12L6.28 27L6 30L6.28 33L7.11 35.88L8.43 38.52L10.17 40.82L12.24 42.75L14.54 44.25L16.99 45.33L19.52 46L22.04 46.31L24.53 46.28L26.94 45.96L29.26 45.4L31.47 44.63L33.56 43.69L35.55 42.62L37.43 41.43L39.21 40.16L40.92 38.81L42.54 37.41L44.11 35.98L45.62 34.51L47.1 33.02L48.56 31.51L50 30L51.44 28.49L52.9 26.98L54.38 25.49L55.89 24.02L57.46 22.59L59.08 21.19L60.79 19.84L62.57 18.57L64.45 17.38L66.44 16.31L68.53 15.37L70.74 14.6L73.06 14.04L75.47 13.72L77.96 13.69L80.48 14L83.01 14.67L85.46 15.75L87.76 17.25L89.83 19.18L91.57 21.48L92.89 24.12L93.72 27L94 30Z';
</script>

<svg class:animate width={size} height={size * 0.6} viewBox="0 0 100 60" role="img" aria-label="Everpair">
  <path {d} class="base" />
  <path {d} class="strand s1" />
  <path {d} class="strand s2" />
  <path {d} class="shine" />
</svg>

<style>
  svg { display: block; overflow: visible; }
  path { fill: none; stroke-linejoin: round; stroke-linecap: round; }
  .base { stroke: color-mix(in srgb, var(--brand) 82%, #3a2a27); stroke-width: 7; }
  .strand { stroke: color-mix(in srgb, var(--brand) 55%, #fff); stroke-width: 0.6; opacity: 0.55; }
  .s1 { transform: translate(0, -1.6px); }
  .s2 { transform: translate(0, 1.6px); opacity: 0.35; }
  .shine { stroke: #fff; stroke-width: 1.4; opacity: 0.18; transform: translate(0, -1px); }
  .animate path { stroke-dasharray: 320; stroke-dashoffset: 320; animation: draw 1.6s cubic-bezier(.6, .1, .2, 1) forwards; }
  .animate .strand, .animate .shine { animation-delay: .25s; }
  @keyframes draw { to { stroke-dashoffset: 0; } }
</style>
