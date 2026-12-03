import createClient from 'openapi-fetch';

// schema.d.ts is generated from packages/contracts (task contracts:gen).
// Never edit it by hand.
import type { paths } from './schema';

// /api is same-origin and forwarded to the API by src/hooks.server.ts.
// fetch's Request rejects relative URLs, so resolve against the page origin;
// during server rendering a placeholder keeps module evaluation from throwing.
const origin = typeof window === 'undefined' ? 'http://localhost' : window.location.origin;

export const api = createClient<paths>({
  baseUrl: new URL('/api', origin).toString(),
  fetch: (request) => globalThis.fetch(request),
});
