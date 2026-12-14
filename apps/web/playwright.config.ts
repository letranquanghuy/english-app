import { defineConfig } from "@playwright/test";

const port = 5174;

// Screenshots of the main screens at a phone size, light and dark, with the
// API mocked (no backend needed): `pnpm screenshots`. Images go to screenshots/.
export default defineConfig({
  testDir: "e2e",
  outputDir: "test-results",
  use: {
    baseURL: `http://localhost:${port}`,
    viewport: { width: 390, height: 844 },
    deviceScaleFactor: 2,
    // Optional: a Chromium already on the machine instead of `playwright install`.
    launchOptions: { executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH },
  },
  projects: [
    { name: "light", use: { colorScheme: "light" } },
    { name: "dark", use: { colorScheme: "dark" } },
  ],
  webServer: {
    command: `pnpm exec vite --port ${port} --strictPort`,
    url: `http://localhost:${port}`,
    reuseExistingServer: !process.env.CI,
  },
});
