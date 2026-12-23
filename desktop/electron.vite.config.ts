import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "electron-vite";
import path from "node:path";

const shared = path.resolve("src/shared");

export default defineConfig({
  main: {
    resolve: { alias: { "@shared": shared } },
    // Packaged files are only out/ and package.json, so production deps must be bundled.
    // Electron itself stays external: the runtime provides it.
    build: {
      externalizeDeps: false,
      rolldownOptions: { external: ["electron"] },
    },
  },
  // A sandboxed preload can only be one CommonJS file, so nothing in it may stay external.
  preload: {
    resolve: { alias: { "@shared": shared } },
    build: {
      externalizeDeps: false,
      rolldownOptions: { output: { format: "cjs", entryFileNames: "[name].cjs" } },
    },
  },
  renderer: {
    resolve: { alias: { "@": path.resolve("src/renderer/src"), "@shared": shared } },
    plugins: [react(), tailwindcss()],
  },
});
