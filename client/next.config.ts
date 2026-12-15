import type { NextConfig } from "next";

// The browser reaches the Go API through /api on this app's own origin, so the
// session cookie is first-party and the API needs no CORS. API_URL is read when
// `next dev` starts and baked in by `next build`.
const apiUrl = (process.env.API_URL || "http://localhost:8080").replace(/\/+$/, "");

const nextConfig: NextConfig = {
  allowedDevOrigins: ["http://localhost:3000", "172.27.2.166"],
  output: "standalone",
  async rewrites() {
    return [
      {
        source: "/api/:path*",
        destination: `${apiUrl}/:path*`,
      },
    ];
  },
};

export default nextConfig;
