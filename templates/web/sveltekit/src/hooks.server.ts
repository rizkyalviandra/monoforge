import type { Handle } from '@sveltejs/kit/hooks';

// Forwards /api/* to the API so the browser stays same-origin (no CORS).
// API_URL is read per request, so it can change without rebuilding.
export const handle: Handle = async ({ event, resolve }) => {
  const { pathname, search } = event.url;
  if (pathname !== '/api' && !pathname.startsWith('/api/')) {
    return resolve(event);
  }

  const target = new URL(
    pathname.replace(/^\/api/, '') || '/',
    process.env.API_URL ?? 'http://localhost:8080',
  );
  target.search = search;

  const { method, headers } = event.request;
  const forwarded = new Headers(headers);
  forwarded.delete('host');
  const upstream = await fetch(target, {
    method,
    headers: forwarded,
    body: method === 'GET' || method === 'HEAD' ? null : await event.request.arrayBuffer(),
  });

  // fetch already decoded the body, so the original encoding headers no longer apply.
  const responseHeaders = new Headers(upstream.headers);
  responseHeaders.delete('content-encoding');
  responseHeaders.delete('content-length');
  return new Response(upstream.body, { status: upstream.status, headers: responseHeaders });
};
