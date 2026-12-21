import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";

// The production build is embedded into the Go binary (web/embed.go).
export default defineConfig({
  plugins: [react()],
  build: {
    outDir: "static/app",
    emptyOutDir: true,
    sourcemap: false,
    assetsDir: "assets",
    // xterm.js alone is ~400 kB; the app is served from the LAN/tailnet.
    chunkSizeWarningLimit: 1200,
    rollupOptions: {
      output: {
        // One named chunk for the terminal, loaded only on terminal screens.
        manualChunks: (id: string) => (/node_modules\/@xterm\/(xterm|addon-fit)\//.test(id) ? "terminal" : undefined),
      },
    },
  },
  server: {
    proxy: {
      "/api": "http://127.0.0.1:8080",
      "/ws": { target: "ws://127.0.0.1:8080", ws: true },
    },
  },
  test: {
    environment: "jsdom",
    include: ["src/**/*.test.ts", "src/**/*.test.tsx"],
  },
});
