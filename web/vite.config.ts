/// <reference types="vitest/config" />
import path from "node:path";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// `pnpm dev` serves the screen with hot reload and forwards API calls
// to a devberth started with `devberth serve --no-open` (port 5190).
export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: { alias: { "@": path.resolve(import.meta.dirname, "./src") } },
  server: {
    port: 5189,
    proxy: { "/api": { target: "http://127.0.0.1:5190", changeOrigin: true } },
  },
  build: { outDir: "dist", emptyOutDir: true, chunkSizeWarningLimit: 600 },
  // Screen tests render components in jsdom with data shaped like /api/state.
  test: { environment: "jsdom", include: ["src/**/*.test.tsx"] },
});
