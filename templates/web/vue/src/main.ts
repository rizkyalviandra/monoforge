import { VueQueryPlugin } from '@tanstack/vue-query';
import { createApp } from 'vue';

import App from './app/App.vue';
import './shared/styles/global.css';

createApp(App)
  .use(VueQueryPlugin, {
    queryClientConfig: { defaultOptions: { queries: { retry: 1, staleTime: 30_000 } } },
  })
  .mount('#root');
