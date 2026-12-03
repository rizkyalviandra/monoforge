import { fileURLToPath } from 'node:url';

import vue from '@vitejs/plugin-vue';
import { defineConfig } from 'vitest/config';

// Components are tested as plain Vue (explicit imports, no Nuxt runtime),
// which keeps unit tests fast. Use @nuxt/test-utils when a test needs Nuxt.
export default defineConfig({
  plugins: [vue()],
  resolve: { alias: { '~': fileURLToPath(new URL('./app', import.meta.url)) } },
  test: {
    environment: 'jsdom',
    setupFiles: ['./test/setup.ts'],
    include: ['app/**/*.test.ts'],
    restoreMocks: true,
  },
});
