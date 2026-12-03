import createClient from 'openapi-fetch';

// schema.d.ts is generated from packages/contracts (task contracts:gen).
// Never edit it by hand.
import type { paths } from './schema';

// /api is same-origin and forwarded to the API by server/routes/api.
// fetch's Request rejects relative URLs, so resolve against the page origin;
// on the server a placeholder keeps module evaluation from throwing.
const origin = typeof window === 'undefined' ? 'http://localhost' : window.location.origin;

export const api = createClient<paths>({
  baseUrl: new URL('/api', origin).toString(),
  fetch: (request) => globalThis.fetch(request),
});
