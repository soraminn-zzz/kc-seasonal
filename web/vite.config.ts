import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// In development, /api and /images go to the Go server.
const target = process.env.API_TARGET ?? "http://127.0.0.1:8081";

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    // File change events do not always reach the container from the bind
    // mount (WSL + Docker Desktop), so poll for changes.
    watch: { usePolling: true, interval: 300 },
    proxy: {
      "/api": target,
      "/images": target,
    },
  },
});
