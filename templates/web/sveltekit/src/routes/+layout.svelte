<script lang="ts">
  import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
  import type { Snippet } from 'svelte';

  import { browser } from '$app/env';
  import '#lib/shared/styles/global.css';

  const { children }: { children: Snippet } = $props();

  // Queries run in the browser; the server renders their pending state.
  const queryClient = new QueryClient({
    defaultOptions: { queries: { enabled: browser, retry: 1, staleTime: 30_000 } },
  });
</script>

<QueryClientProvider client={queryClient}>
  {@render children()}
</QueryClientProvider>
