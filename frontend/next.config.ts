import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  /* config options here */
  // The browser only talks to Next.js, so the session and CSRF cookies stay same-origin.
  // Read at build time for `next build`.
  rewrites: async () => [
    {
      source: "/api/:path*",
      destination: `${process.env.API_URL ?? "http://127.0.0.1:8080"}/api/:path*`,
    },
  ],
  cacheComponents: true,
  partialPrefetching: true,
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
