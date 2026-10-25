import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

export default defineConfig({
  plugins: [svelte()],
  server: {
    port: 5173,
    proxy: { '/api': process.env.API_URL || 'http://localhost:8081' },
  },
  build: {
    target: 'es2020',
    cssMinify: true,
    reportCompressedSize: true,
    rollupOptions: {
      output: { manualChunks: undefined },
    },
  },
});
