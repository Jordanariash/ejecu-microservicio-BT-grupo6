import { defineConfig } from "vitest/config"

export default defineConfig({
  test: {
    environment: "jsdom",
    coverage: {
      exclude: ["src/mocks/**", "public/**", "src/main.tsx"],
    },
  },
})
