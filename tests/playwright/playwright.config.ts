import { defineConfig } from '@playwright/test';

export default defineConfig({
  testDir: './',
  timeout: 30000,
  expect: {
    timeout: 5000,
  },
  // Run tests in files in parallel
  fullyParallel: true,
  // Fail the build if test fails
  failFast: true,
  // Re-use recently used browsers
  workers: process.env.CI ? 1 : undefined,
  reporter: process.env.CI ? [['dot']] : [['list'], ['dot']],
  // Shared settings for all tests
  use: {
    headless: true,
    viewport: { width: 1280, height: 720 },
    baseURL: 'http://127.0.0.1:18411',
    trace: 'on-first-retry',
  },
});