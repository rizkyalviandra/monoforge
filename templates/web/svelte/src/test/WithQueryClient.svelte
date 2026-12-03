<script lang="ts">
  import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
  import type { Component } from 'svelte';

  // Test-only wrapper: renders a component inside a fresh, retry-free QueryClient.
  const { component: Child }: { component: Component } = $props();
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
</script>

<QueryClientProvider {client}>
  <Child />
</QueryClientProvider>
