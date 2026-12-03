// Forwards /api/** to the API so the browser stays same-origin (no CORS).
// API_URL is read per request, so it can change without rebuilding.
export default defineEventHandler((event) => {
  const apiUrl = process.env.API_URL ?? 'http://localhost:8080';
  const path = event.path.replace(/^\/api/, '') || '/';
  return proxyRequest(event, new URL(path, apiUrl).toString());
});
