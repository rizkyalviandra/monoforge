import createClient from 'openapi-fetch';

// schema.d.ts is generated from packages/contracts (task contracts:gen).
// Never edit it by hand.
import type { paths } from './schema';

// A phone cannot reach your machine's "localhost": set EXPO_PUBLIC_API_URL to
// your computer's LAN address (Android emulator: http://10.0.2.2:8080).
const baseUrl = process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8080';

export const api = createClient<paths>({
  baseUrl,
  fetch: (request) => globalThis.fetch(request),
});
