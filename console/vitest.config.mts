import { defineConfig } from "vitest/config";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.dirname(fileURLToPath(import.meta.url));

export default defineConfig({
  resolve: { alias: { "@": root } },
  test: { setupFiles: ["./vitest.setup.ts"], environment: "node", include: ["**/*.test.ts", "**/*.test.tsx"], exclude: ["node_modules", ".next"] },
});
