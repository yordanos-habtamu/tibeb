import type { NextConfig } from "next";

function normalizeOrigin(raw: string | undefined): string {
  const trimmed = (raw || "").trim().replace(/\/+$/, "");
  if (!trimmed) return "http://localhost:8080";
  if (/^https?:\/\//i.test(trimmed)) return trimmed;
  return `https://${trimmed}`;
}

const backendOrigin = normalizeOrigin(process.env.BACKEND_ORIGIN);

const nextConfig: NextConfig = {
  images: {
    unoptimized: true,
  },
  experimental: {
    // Allow Render free-tier backend + Neon DB cold starts to complete without 504s
    proxyTimeout: 60_000,
  },
  async rewrites() {
    return [
      {
        source: "/api/v1/:path*",
        destination: `${backendOrigin}/api/v1/:path*`,
      },
      {
        source: "/uploads/:path*",
        destination: `${backendOrigin}/uploads/:path*`,
      },
    ];
  },
};

export default nextConfig;
