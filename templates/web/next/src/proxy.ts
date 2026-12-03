import { NextResponse, type NextRequest } from 'next/server';

// Forwards /api/* to the API so the browser stays same-origin (no CORS).
// Runs per request, so API_URL is read at runtime, not baked in at build.
export function proxy(request: NextRequest) {
  const apiUrl = process.env.API_URL ?? 'http://localhost:8080';
  const target = new URL(request.nextUrl.pathname.replace(/^\/api/, '') || '/', apiUrl);
  target.search = request.nextUrl.search;
  return NextResponse.rewrite(target);
}

export const config = {
  matcher: '/api/:path*',
};
