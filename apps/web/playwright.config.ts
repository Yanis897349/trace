import { defineConfig, devices } from "@playwright/test";

if (
  process.env.TRACE_TEST_BROWSER !== "1" ||
  !process.env.NEXT_PUBLIC_API_BASE_URL
) {
  throw new Error("Run pnpm test:e2e to start an isolated test API.");
}

const url = "http://127.0.0.1:3100";

export default defineConfig({
  testDir: "./tests/e2e",

  webServer: {
    command: "pnpm exec next dev --hostname 127.0.0.1 --port 3100",
    url,
    reuseExistingServer: false,
  },
  use: { baseURL: url, trace: "retain-on-failure" },
  projects: [
    { name: "desktop", use: { ...devices["Desktop Chrome"] } },
    { name: "mobile", use: { ...devices["Pixel 7"] } },
  ],
});
