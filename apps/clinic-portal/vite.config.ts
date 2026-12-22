import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  base: "./",
  build: { chunkSizeWarningLimit: 700 }, // one bundle (~620 kB, ~180 kB gzipped) is fine for a clinic portal
  test: { environment: "jsdom", globals: false, setupFiles: ["src/test/setup.ts"] },
});
