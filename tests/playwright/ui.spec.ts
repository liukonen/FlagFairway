import { test, expect } from '@playwright/test';

test('UI page loads with expected content', async ({ page }) => {
  await page.goto('/');
  await expect(page).toHaveTitle(/Feature Fairway/);
  await expect(page.locator('header h1')).toContainText('Flag Fairway');
  await expect(page.locator('#root')).toBeVisible();
});

test('UI static assets load', async ({ page }) => {
  const errors: string[] = [];
  page.on('pageerror', (err) => errors.push(String(err)));
  await page.goto('/');
  const bundleJs = await page.locator('script[src$="bundle.js"]').count();
  expect(bundleJs).toBeGreaterThan(0);
  await page.waitForTimeout(1000);
  expect(errors).toEqual([]);
});