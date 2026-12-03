import type { NextConfig } from 'next';

// /api/* is forwarded to the API by src/proxy.ts at request time, so API_URL
// can change per environment without rebuilding.
const nextConfig: NextConfig = {
  reactStrictMode: true,
  poweredByHeader: false,
};

export default nextConfig;
