import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// `pnpm dev` serves the screen with hot reload and forwards API calls
// to a devberth started with `devberth serve --no-open` (port 5190).
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5189,
    proxy: { "/api": { target: "http://127.0.0.1:5190", changeOrigin: true } },
  },
  build: { outDir: "dist", emptyOutDir: true, chunkSizeWarningLimit: 400 },
});
