import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query';

// Queries run in the browser; the server renders their pending state.
export default defineNuxtPlugin((nuxtApp) => {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: 1, staleTime: 30_000 } },
  });
  nuxtApp.vueApp.use(VueQueryPlugin, { queryClient });
});
