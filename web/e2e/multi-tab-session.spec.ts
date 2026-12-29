// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

import { test, expect, getClientSessionId, registerAndEnterTerminal } from './helpers/fixtures';
import type { Page } from '@playwright/test';

// Repro from spec §1.1: with a single browser context (shared cookie jar
// across tabs, just like a real browser), tab 1 enters the terminal as a
// guest, tab 2 then opens "/" — historically this would either re-create
// guest state and break tab 1's session, or surface the guest CTA on tab
// 2 even though tab 1 is already authenticated.
//
// After the multi-tab session isolation work, tab 2 must land on the
// authenticated landing branch (Continue button visible, Try as Guest
// hidden), and tab 1 must remain able to send commands without errors.
test('multi-tab guest creation no longer breaks tab 1', async ({ browser }) => {
  // Single browser context = shared cookie jar across tabs.
  const ctx = await browser.newContext();
  try {
    // Tab 1: guest login → terminal.
    const tab1 = await ctx.newPage();
    await tab1.goto('/');
    await tab1.getByTestId('guest-button').click();
    await expect(tab1).toHaveURL(/\/terminal$/, { timeout: 15_000 });
    await expect(tab1.locator('.terminal-layout')).toBeVisible({ timeout: 15_000 });

    // Tab 2: opens "/" in the same context — should see the authenticated
    // landing branch, NOT the guest CTA.
    const tab2 = await ctx.newPage();
    await tab2.goto('/');
    await expect(tab2.getByTestId('continue-button')).toBeVisible({ timeout: 15_000 });
    await expect(tab2.getByTestId('guest-button')).not.toBeVisible();

    // Tab 1 still able to send. Mirrors the terminal.spec.ts pattern: type
    // a `say` with a unique token into the textarea, press Enter, and assert
    // the matching event appears in the stream.
    await tab1.bringToFront();
    const token = `tab1-${Date.now()}`;
    const input = tab1.locator('textarea');
    await input.fill(`say ${token}`);
    await input.press('Enter');
    await expect(
      tab1.locator('[data-testid="event"]').filter({ hasText: token }),
    ).toBeVisible({ timeout: 10_000 });
  } finally {
    // Always close the extra context — without try/finally, an assertion
    // failure mid-test would leak the context to subsequent specs.
    await ctx.close();
  }
});

// Reads the resume keys that this tab stores, by their sessionStorage name.
async function storedResumeKeys(page: Page): Promise<Record<string, string>> {
  return page.evaluate(() => {
    const out: Record<string, string> = {};
    for (let i = 0; i < sessionStorage.length; i++) {
      const name = sessionStorage.key(i);
      if (name?.startsWith('holomush-resume:')) out[name] = sessionStorage.getItem(name) ?? '';
    }
    return out;
  });
}

// The resume key names the event consumer of a stream in core. A reload makes
// a new stream, and it must present the stored key so that core reopens the
// same consumer. The workspace stream of the tab must have a key of its own,
// because two streams that share a consumer each receive only some events.
test('terminal presents its resume key again after a reload', async ({ page }) => {
  await registerAndEnterTerminal(page, 'rkey');
  const sessionId = await getClientSessionId(page);
  expect(sessionId).toBeTruthy();
  const terminalName = `holomush-resume:${sessionId}:terminal`;

  // The terminal saves the key of the resume-key frame.
  await expect.poll(async () => (await storedResumeKeys(page))[terminalName]).toMatch(/^[0-9A-Z]{26}$/);
  const terminalKey = (await storedResumeKeys(page))[terminalName];

  // The Connect transport posts JSON, so the request body shows the key.
  const streamRequest = page.waitForRequest(
    (r) => r.url().includes('/StreamEvents') && (r.postData() ?? '').includes(sessionId!),
  );
  await page.reload();
  expect((await streamRequest).postData()).toContain(`"resumeKey":"${terminalKey}"`);

  // The workspace opens its own stream, and stores another key.
  await page.goto('/scenes');
  await expect
    .poll(async () =>
      Object.entries(await storedResumeKeys(page)).filter(([name]) => name.endsWith(':workspace')),
    )
    .toHaveLength(1);
  const workspaceKey = Object.entries(await storedResumeKeys(page)).find(([name]) =>
    name.endsWith(':workspace'),
  )![1];
  expect(workspaceKey).toMatch(/^[0-9A-Z]{26}$/);
  expect(workspaceKey).not.toBe(terminalKey);
});
