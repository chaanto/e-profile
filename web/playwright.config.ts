import { defineConfig } from '@playwright/test';

// The two spec files run side by side, each worker with its own database, plaguin and site.
export default defineConfig({
  testDir: 'e2e',
  globalSetup: './e2e/build.ts',
  workers: 2,
  timeout: 30_000,
  reporter: 'list',
  use: { video: 'on', viewport: { width: 1280, height: 860 }, locale: 'en-GB', timezoneId: 'Asia/Tokyo' },
});
