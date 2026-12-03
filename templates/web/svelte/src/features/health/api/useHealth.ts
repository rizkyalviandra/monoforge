import { createQuery } from '@tanstack/svelte-query';

import { api } from '../../../shared/api/client';

export const healthQueryKey = ['health'] as const;

export function useHealth() {
  return createQuery(() => ({
    queryKey: healthQueryKey,
    queryFn: async ({ signal }) => {
      const { data, error } = await api.GET('/healthz', { signal });
      if (error) {
        throw new Error(error.title);
      }
      return data;
    },
  }));
}
