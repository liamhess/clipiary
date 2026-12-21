import { defineConfig } from "vitest/config";
import react, { reactCompilerPreset } from "@vitejs/plugin-react";
import babel from "@rolldown/plugin-babel";
import tailwindcss from "@tailwindcss/vite";

declare const process: { env: Record<string, string | undefined> }; // no @types/node

export default defineConfig({
  plugins: [react(), babel({ presets: [reactCompilerPreset()] }), tailwindcss()],
  // headless/E2E mode talks to the Go backend via WebSocket (see src/transport)
  server: {
    proxy: {
      "/cl-ws": { target: `ws://127.0.0.1:${process.env.CL_BACKEND_PORT ?? 7788}`, ws: true },
      // app icons and copied images (internal/app/paste.go Assets)
      "/cl-icon": `http://127.0.0.1:${process.env.CL_BACKEND_PORT ?? 7788}`,
      "/cl-image": `http://127.0.0.1:${process.env.CL_BACKEND_PORT ?? 7788}`,
    },
  },
  cacheDir: process.env.CL_VITE_CACHE,
  test: { environment: "node", include: ["src/**/*.test.ts"] },
});
