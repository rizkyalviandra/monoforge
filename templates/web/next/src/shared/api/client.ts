import createClient from 'openapi-fetch';

// schema.d.ts is generated from packages/contracts (task contracts:gen).
// Never edit it by hand.
import type { paths } from './schema';

// Queries run in the browser. During server rendering there is no location,
// so a placeholder origin keeps module evaluation from throwing; fetch's
// Request rejects relative URLs, so the base URL must be absolute.
const origin = typeof window === 'undefined' ? 'http://localhost' : window.location.origin;
const baseUrl = new URL(process.env.NEXT_PUBLIC_API_URL ?? '/api', origin)
  .toString()
  .replace(/\/$/, '');

export const api = createClient<paths>({
  baseUrl,
  fetch: (request) => globalThis.fetch(request),
});
