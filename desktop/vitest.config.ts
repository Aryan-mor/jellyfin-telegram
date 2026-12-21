import path from "node:path";
import { defineConfig } from "vitest/config";

export default defineConfig({
  resolve: {
    alias: { "@": path.resolve("src/renderer/src"), "@shared": path.resolve("src/shared") },
  },
  test: {
    projects: [
      {
        test: {
          name: "main",
          environment: "node",
          include: ["src/{main,shared}/**/*.test.ts"],
        },
      },
      {
        test: {
          name: "window",
          environment: "jsdom",
          include: ["src/renderer/**/*.test.{ts,tsx}"],
        },
      },
    ],
  },
});
