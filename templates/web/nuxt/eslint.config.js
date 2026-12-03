// @ts-check
import prettier from 'eslint-config-prettier';
import pluginVueA11y from 'eslint-plugin-vuejs-accessibility';

import withNuxt from './.nuxt/eslint.config.mjs';

export default withNuxt(...pluginVueA11y.configs['flat/recommended'], prettier).prepend({
  ignores: ['coverage', 'playwright-report', 'test-results', 'app/shared/api/schema.d.ts'],
});
