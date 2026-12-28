// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

import { test, expect, db } from './helpers/fixtures';

// Content bootstrap on first boot may take a few extra seconds.
const CONTENT_TIMEOUT = 15000;

test('the page carries the script policy that the response header omits', async ({ page }) => {
  await page.goto('/');
  const policy = await page
    .locator('meta[http-equiv="content-security-policy"]')
    .getAttribute('content');
  expect(policy).toContain("default-src 'self'");
  expect(policy).toMatch(/script-src 'self' 'sha256-[^']+'(;|$)/);
  expect(policy).toContain("connect-src 'self' ws: wss:");
});

test.describe('Landing Page — Content from DB', () => {
  test('hero and pitch content matches content_items in database', async ({ page }) => {
    await page.goto('/');
    await expect(page.getByTestId('hero-title')).toBeVisible({ timeout: CONTENT_TIMEOUT });

    await expect(page.getByTestId('connect')).toBeVisible();
    await expect(page.getByTestId('pitch')).toBeVisible();

    // DB: content_items table has entries for the landing page
    const items = await db.getContentItemsByPrefix('landing.');
    expect(items.length, 'Expected landing.* content items in DB').toBeGreaterThan(0);

    // Hero content: single landing.hero item, title/tagline in metadata
    const hero = items.find((i) => i.key === 'landing.hero');
    expect(hero, 'Expected landing.hero content item in DB').toBeDefined();
    const heroMeta = hero!.metadata as Record<string, string>;

    const displayedTitle = await page.getByTestId('hero-title').textContent();
    expect(displayedTitle?.trim()).toBe(heroMeta.title);

    const displayedTagline = await page.getByTestId('hero-tagline').textContent();
    expect(displayedTagline?.trim()).toBe(heroMeta.tagline);

    // Pitch content: landing.pitch item, rendered from markdown body
    const pitch = items.find((i) => i.key === 'landing.pitch');
    expect(pitch, 'Expected landing.pitch content item in DB').toBeDefined();
    const displayedPitch = await page.getByTestId('pitch').textContent();
    // Strip markdown heading syntax (# Title) to get plain text for comparison.
    // The browser renders markdown → HTML, so headings become <h1>, etc.
    const plainBody = pitch!.body.replace(/^#+\s+.*\n/gm, '').trim();
    expect(displayedPitch).toContain(plainBody.slice(0, 40));
  });

  test('feature card titles and count match content_items in database', async ({ page }) => {
    await page.goto('/');
    const grid = page.getByTestId('feature-grid');
    await expect(grid).toBeVisible({ timeout: CONTENT_TIMEOUT });

    // DB: landing.features.* items — each has metadata.title and body
    const featureItems = await db.getContentItemsByPrefix('landing.features.');
    expect(featureItems.length, 'Expected landing.features.* content items in DB').toBeGreaterThan(0);

    const ordered = featureItems.sort((a, b) =>
      Number(a.metadata.order ?? 99) - Number(b.metadata.order ?? 99),
    );
    await expect(grid.locator('[data-slot="card-title"]')).toHaveText(
      ordered.map((item) => String(item.metadata.title ?? item.key)),
    );
    const bodies = grid.locator('[data-slot="card-content"]');
    await expect(bodies).toHaveCount(ordered.length);
    for (const body of await bodies.all()) {
      await expect(body).toBeVisible();
      await expect(body).toHaveText(/\S/);
    }
  });
});

test.describe('Landing Page — Navigation', () => {
  test('login link navigates to /login', async ({ page }) => {
    await page.goto('/');
    await page.getByTestId('login-link').click();
    await expect(page).toHaveURL(/\/login/);
  });

  test('register link navigates to /register', async ({ page }) => {
    await page.goto('/');
    await page.getByTestId('register-link').click();
    await expect(page).toHaveURL(/\/register/);
  });

  test('guest button triggers auth and navigates to /terminal', async ({ page }) => {
    await page.goto('/');
    await page.getByTestId('guest-button').click();
    await expect(page).toHaveURL(/\/terminal/, { timeout: 15000 });
    await expect(page.locator('.terminal-layout')).toBeVisible({ timeout: 15000 });
  });

  test('all anchor hrefs resolve without 404', async ({ page }) => {
    await page.goto('/');

    const hrefs = await page.evaluate(() => {
      const anchors = Array.from(document.querySelectorAll('a[href]'));
      return [
        ...new Set(
          anchors
            .map((a) => (a as HTMLAnchorElement).href)
            .filter((href) => href && !href.startsWith('mailto:') && !href.startsWith('tel:')),
        ),
      ];
    });

    for (const href of hrefs) {
      const response = await page.request.get(href);
      expect(
        response.status(),
        `Expected ${href} to not return 404, got ${response.status()}`,
      ).not.toBe(404);
    }
  });
});

test.describe('Landing Page — Theme', () => {
  test('dark theme is applied by default (background is dark)', async ({ browser }) => {
    const context = await browser.newContext({ colorScheme: 'dark' });
    const page = await context.newPage();
    await page.goto('/');
    const landing = page.getByTestId('landing');
    await expect(landing).toBeVisible();

    const bg = await landing.evaluate((el) => {
      return window.getComputedStyle(el).backgroundColor;
    });

    // Parse rgb(r, g, b) and verify average channel is below 128 (dark).
    const match = bg.match(/\d+/g);
    expect(match, `Could not parse background color: ${bg}`).not.toBeNull();
    const [r, g, b] = match!.map(Number);
    const brightness = (r + g + b) / 3;
    expect(brightness, `Expected dark background, got: ${bg}`).toBeLessThan(128);
  });
});

test.describe('Landing Page — Graceful Degradation', () => {
  test('page renders without crash when server returns empty content', async ({ page }) => {
    // Collect page errors before navigation so load-time errors are captured.
    const errors: string[] = [];
    page.on('pageerror', (err) => errors.push(err.message));

    // Intercept the content API and return an empty list.
    await page.route('**/holomush.web.v1.WebService/ListContent', async (route) => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ items: [] }),
      });
    });

    await page.goto('/');

    // The hero with fallback text must still render.
    await expect(page.getByTestId('hero-title')).toBeVisible();
    await expect(page.getByTestId('hero-tagline')).toBeVisible();

    // No JS error should have been thrown.
    expect(errors).toHaveLength(0);
  });
});
