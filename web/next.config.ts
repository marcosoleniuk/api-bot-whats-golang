import type { NextConfig } from "next";

const isProd = process.env.NODE_ENV === "production";
// Em desenvolvimento (pnpm dev) as chamadas são repassadas para a API Go.
const devApi = (process.env.BOT_API_URL ?? "http://localhost:8080").replace(/\/+$/, "");

const nextConfig: NextConfig = {
  // Produção: site estático em out/, servido pela própria API Go (ADMIN_WEB_DIR).
  output: isProd ? "export" : undefined,
  // /sessoes -> /sessoes/index.html (simples de servir a partir do Go).
  trailingSlash: true,
  // Export estático não tem otimização de imagens; a logo já está redimensionada.
  images: { unoptimized: true },
  ...(isProd
    ? {}
    : {
        async rewrites() {
          return [
            { source: "/api/v1/:path*", destination: `${devApi}/api/v1/:path*` },
            { source: "/auth/:path*", destination: `${devApi}/auth/:path*` },
            { source: "/health", destination: `${devApi}/health` },
          ];
        },
      }),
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
