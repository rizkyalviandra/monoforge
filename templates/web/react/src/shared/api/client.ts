import createClient from 'openapi-fetch';

// schema.d.ts is generated from packages/contracts (task contracts:gen).
// Never edit it by hand.
import type { paths } from './schema';

// Resolve against the page origin: fetch's Request rejects relative URLs
// outside the browser (tests, SSR).
const baseUrl = new URL(import.meta.env.VITE_API_URL ?? '/api', globalThis.location.origin)
  .toString()
  .replace(/\/$/, '');

export const api = createClient<paths>({
  baseUrl,
  fetch: (request) => globalThis.fetch(request),
});
