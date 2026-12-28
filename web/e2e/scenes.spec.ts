// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

import { test, expect, db, getClientSessionId, registerAndEnterTerminal } from './helpers/fixtures';
import type { Page, BrowserContext } from '@playwright/test';

/**
 * Send a command via the terminal textarea. The caller is responsible for
 * waiting for any specific output.
 */
async function sendCommand(page: Page, command: string) {
  const input = page.locator('textarea');
  await input.fill(command);
  await input.press('Enter');
}

/**
 * Snapshot the current terminal event count. Used as a baseline before
 * sending a new command so subsequent waits only inspect events appended
 * after the command was sent. Without this, a transcript-style UI that
 * preserves prior events can produce false-positive matches on earlier
 * output.
 */
async function currentEventCount(page: Page): Promise<number> {
  return page.locator('[data-testid="event"]').count();
}

/**
 * Wait for a terminal event whose text matches `pattern` to appear at or
 * after `sinceIndex`, and return the captured substring (the regex match,
 * not the whole event text).
 *
 * Callers MUST capture `sinceIndex` via currentEventCount BEFORE sending
 * the command whose output they want to match. This isolates the wait
 * from any preceding events that may coincidentally match the pattern.
 */
async function waitForOutputMatching(
  page: Page,
  pattern: RegExp,
  sinceIndex: number,
  timeoutMs = 10000,
): Promise<string> {
  const events = page.locator('[data-testid="event"]');

  // Poll the locator until some event at index >= sinceIndex matches the
  // pattern. Using expect.poll lets Playwright's auto-waiting semantics
  // handle retry and timeout.
  let captured = '';
  await expect
    .poll(
      async () => {
        const count = await events.count();
        for (let i = sinceIndex; i < count; i++) {
          const text = (await events.nth(i).textContent()) ?? '';
          const match = text.match(pattern);
          if (match && match[0]) {
            captured = match[0];
            return true;
          }
        }
        return false;
      },
      { timeout: timeoutMs },
    )
    .toBe(true);

  if (!captured) {
    throw new Error(`poll passed but no value captured for pattern ${pattern}`);
  }
  return captured;
}

/**
 * Extract the scene ID from a "Scene created: <ULID>" terminal event.
 * Scene IDs are bare 26-char Crockford base32 ULIDs — holomush-y5inx eliminated
 * the legacy `scene-` prefix. The output line is `Scene created: <ULID>`; the
 * ULID is the first 26-char uppercase-alnum token in events after the command.
 */
async function extractSceneIdFromOutput(page: Page, sinceIndex: number): Promise<string> {
  return waitForOutputMatching(page, /[0-9A-Z]{26}/, sinceIndex);
}

test.describe('Scene lifecycle (Phase 2)', () => {
  test('create -> pause -> resume -> end with DB verification', async ({ page }) => {
    // Scene commands are registered-player-only (guests are denied at Layer-1
    // per holomush-5rh.23), so drive the lifecycle as a registered player.
    await registerAndEnterTerminal(page, 'sla');
    const sessionId = await getClientSessionId(page);
    expect(sessionId).toBeTruthy();
    const session = await db.getSessionById(sessionId!);
    expect(session).not.toBeNull();

    // Create a scene through the terminal. Capture the event count before
    // sending so the wait only inspects events appended after the command.
    let before = await currentEventCount(page);
    await sendCommand(page, 'scene create Phase 2 Lifecycle Test');
    const sceneId = await extractSceneIdFromOutput(page, before);
    expect(sceneId).toMatch(/^[0-9A-Z]{26}$/);

    // DB: scene exists with state='active', owner = current character
    let scene = await db.getSceneById(sceneId);
    expect(scene).not.toBeNull();
    expect(scene!.state).toBe('active');
    expect(scene!.owner_id).toBe(session!.character_id);
    expect(scene!.title).toBe('Phase 2 Lifecycle Test');
    expect(scene!.ended_at).toBeNull();

    // Pause
    before = await currentEventCount(page);
    await sendCommand(page, `scene pause ${sceneId}`);
    await waitForOutputMatching(page, /paused/, before);
    scene = await db.getSceneById(sceneId);
    expect(scene!.state).toBe('paused');

    // Resume
    before = await currentEventCount(page);
    await sendCommand(page, `scene resume ${sceneId}`);
    await waitForOutputMatching(page, /resumed/, before);
    scene = await db.getSceneById(sceneId);
    expect(scene!.state).toBe('active');

    // End
    before = await currentEventCount(page);
    await sendCommand(page, `scene end ${sceneId}`);
    await waitForOutputMatching(page, /ended/, before);
    scene = await db.getSceneById(sceneId);
    expect(scene!.state).toBe('ended');
    expect(scene!.ended_at).not.toBeNull();
  });

  test('scene set updates the title', async ({ page }) => {
    await registerAndEnterTerminal(page, 'slb');

    let before = await currentEventCount(page);
    await sendCommand(page, 'scene create Original Title');
    const sceneId = await extractSceneIdFromOutput(page, before);

    let scene = await db.getSceneById(sceneId);
    expect(scene!.title).toBe('Original Title');

    before = await currentEventCount(page);
    await sendCommand(page, `scene set ${sceneId} title=Renamed Title`);
    await waitForOutputMatching(page, /updated/, before);

    scene = await db.getSceneById(sceneId);
    expect(scene!.title).toBe('Renamed Title');
  });

  test('cannot end an already-ended scene', async ({ page }) => {
    await registerAndEnterTerminal(page, 'slc');

    let before = await currentEventCount(page);
    await sendCommand(page, 'scene create Will End Twice');
    const sceneId = await extractSceneIdFromOutput(page, before);

    before = await currentEventCount(page);
    await sendCommand(page, `scene end ${sceneId}`);
    await waitForOutputMatching(page, /ended/, before);

    // Second end attempt should produce an error event
    before = await currentEventCount(page);
    await sendCommand(page, `scene end ${sceneId}`);
    await waitForOutputMatching(page, /Failed to end scene/, before);
  });

  test('scene info shows scene metadata', async ({ page }) => {
    await registerAndEnterTerminal(page, 'sld');

    let before = await currentEventCount(page);
    await sendCommand(page, 'scene create Info Test Scene');
    const sceneId = await extractSceneIdFromOutput(page, before);

    before = await currentEventCount(page);
    await sendCommand(page, `scene info ${sceneId}`);
    // Both assertions look at events appended after the `scene info` command.
    await waitForOutputMatching(page, /Info Test Scene/, before);
    await waitForOutputMatching(page, /State: active/, before);
  });
});

/**
 * Create a scene via terminal command and return its ID.
 * Uses the same extractSceneIdFromOutput helper already defined in this file.
 */
async function createSceneViaTerminal(page: Page, title: string): Promise<string> {
  const before = await currentEventCount(page);
  await sendCommand(page, `scene create ${title}`);
  return extractSceneIdFromOutput(page, before);
}

test.describe('Scene focus routing (Phase 5, holomush-dble7)', () => {
  // Reproduction for holomush-dble7: `scene focus`/`scene grid` are the only
  // commands that hard-require req.ConnectionID (the per-stream connection_id
  // the web client captures from the STREAM_OPENED ControlFrame and echoes on
  // SendCommand). If the live stream is up but the command carries an empty
  // connection_id, the plugin rejects with "requires a live connection"
  // (plugins/core-scenes/commands.go:1146 for focus, :1092 for grid). The
  // scene creator is auto-joined as the owner of the scene it creates, so
  // membership is satisfied and the ONLY thing that can produce that message is
  // an empty connection_id reaching the handler.
  test('scene focus on a joined scene succeeds (does not report no live connection)', async ({
    page,
  }) => {
    await registerAndEnterTerminal(page, 'sfa');

    let before = await currentEventCount(page);
    await sendCommand(page, 'scene create Focus Routing Test');
    const sceneId = await extractSceneIdFromOutput(page, before);
    expect(sceneId).toMatch(/^[0-9A-Z]{26}$/);

    // Focus-substrate membership is established by `scene join` (JoinFocus),
    // not by `scene create` (DB row only) — so join before focusing, which is
    // the real user flow. Both `scene join` and `scene focus` now accept the
    // `#`-prefixed display form interchangeably with a bare ULID (holomush-ehbnk);
    // joining with the `#` form here used to yield "scene not found: #<id>" and
    // is now a regression guard for that parity fix.
    before = await currentEventCount(page);
    await sendCommand(page, `scene join #${sceneId}`);
    await waitForOutputMatching(page, /Joined scene/, before);

    before = await currentEventCount(page);
    await sendCommand(page, `scene focus #${sceneId}`);
    // The dble7 bug surfaced here: an empty connection_id yielded
    // "`scene focus` requires a live connection." instead of the success line.
    await waitForOutputMatching(
      page,
      new RegExp(`now focused on Scene ${sceneId}`),
      before,
    );
  });

  test('scene grid succeeds (does not report no live connection)', async ({ page }) => {
    await registerAndEnterTerminal(page, 'sfb');

    // No scene needed — `scene grid` only requires a live per-connection id.
    const before = await currentEventCount(page);
    await sendCommand(page, 'scene grid');
    await waitForOutputMatching(page, /Focused on the grid\./, before);
  });
});

// ── Scenes workspace suite (E9.5, holomush-5rh.8.19) ─────────────────────────
//
// A11y path taken: no axe/AxeBuilder dependency found in web/package.json or
// web/e2e/. Scenario 8 therefore asserts STRUCTURAL roles added in task .8.18:
//   - role="log" with aria-live="polite" exists in the workspace
//   - nav landmark (scene list) present
//   - main landmark present
//   - role="listbox" (roving-tabindex list) present

test.describe('Scenes workspace (E9.5)', () => {
  // ── S1: Browse board — open scene listed; title filter narrows ──────────────
  //
  // Creates an active (visibility=open) scene, navigates to /scenes/browse,
  // confirms the scene appears, then uses the title-search input to narrow the
  // list to just that scene — and confirms it persists, while entering a
  // non-matching string hides it.
  //
  // Note on tag filtering: `scene set` does not expose the `tags` field and
  // `handleCreate` treats the full arg string as the title — there is no terminal
  // command surface for setting tags. Tag-filter behaviour is therefore tested
  // via the title-search input which is also part of TagFilter and exercises the
  // same narrowing path (`filteredScenes` derived from `titleQuery`).
  test('browse board lists seeded open scene and title filter narrows results', async ({ page }) => {
    await registerAndEnterTerminal(page, 'brw');

    // Unique title for deterministic filtering.
    const ts = Date.now();
    const title = `BrowseTest${ts}`;
    const sceneId = await createSceneViaTerminal(page, title);
    expect(sceneId).toMatch(/^[0-9A-Z]{26}$/);

    // DB: scene is active (visibility defaults to open).
    const scene = await db.getSceneById(sceneId);
    expect(scene?.state).toBe('active');

    // Navigate to browse board.
    await page.goto('/scenes/browse');
    await expect(page.getByRole('list', { name: 'Scene list' })).toBeVisible({ timeout: 10000 });

    // Our scene must appear in the unfiltered list.
    await expect(page.getByRole('listitem').filter({ hasText: title })).toBeVisible({
      timeout: 10000,
    });

    // Apply the title-search filter with the exact title — scene stays visible.
    const searchInput = page.getByRole('searchbox', { name: 'Filter scenes by title' });
    await searchInput.fill(title);
    await expect(page.getByRole('listitem').filter({ hasText: title })).toBeVisible({
      timeout: 5000,
    });

    // Change filter to something that doesn't match — scene disappears.
    await searchInput.fill('__nomatch__e2e__');
    await expect(page.getByRole('listitem').filter({ hasText: title })).not.toBeVisible({
      timeout: 5000,
    });
  });

  // ── S2: Watch flow — workspace shows scene, log visible, composer present ──
  //
  // The creator of a scene is automatically joined as the owner (participant,
  // not observer). Navigating to /scenes?watch=<id> selects that scene in the
  // workspace. The log region and composer textarea must be present.
  test('workspace shows selected scene with log region and composer for the owner', async ({
    page,
  }) => {
    await registerAndEnterTerminal(page, 'wch');

    const title = `WatchTest ${Date.now()}`;
    const sceneId = await createSceneViaTerminal(page, title);

    // Navigate to workspace with the scene pre-selected via query param.
    await page.goto(`/scenes?watch=${sceneId}`);

    // Workspace container must load.
    await expect(page.locator('[data-testid="scenes-workspace"]')).toBeVisible({ timeout: 15000 });

    // The scene title appears in the center-pane title bar (a <header> inside
    // <main> — not the page-level banner; use a text-based locator).
    await expect(page.locator('.font-semibold').filter({ hasText: title })).toBeVisible({
      timeout: 10000,
    });

    // Log region (role=log, aria-label="scene log") must be visible.
    await expect(page.getByRole('log', { name: 'scene log' })).toBeVisible({ timeout: 10000 });

    // Owner is a participant — composer textarea is present and enabled (not the
    // Join CTA that observers see).
    await expect(page.locator('textarea[name="scene-composer"]')).toBeVisible({ timeout: 10000 });
    await expect(page.locator('textarea[name="scene-composer"]')).toBeEnabled();
  });

  // ── Mute toggle round-trips across reload (Plan 05, round-3 Concern 1) ───────
  //
  // A structural GUI write via the typed WebMuteScene RPC (never the command
  // path). Muting a scene from the workspace rail, then RELOADING, must show the
  // toggle still muted — proving the persisted read-back (ListMyScenes carries
  // CharacterSceneInfo.muted), not just an in-session flag.
  test('mute toggle persists across a reload (typed WebMuteScene read-back)', async ({ page }) => {
    await registerAndEnterTerminal(page, 'mut');

    const title = `MuteTest ${Date.now()}`;
    const sceneId = await createSceneViaTerminal(page, title);

    await page.goto(`/scenes?watch=${sceneId}`);
    await expect(page.locator('[data-testid="scenes-workspace"]')).toBeVisible({ timeout: 15000 });

    const toggle = page.getByTestId('scene-mute-toggle');
    await expect(toggle).toBeVisible({ timeout: 10000 });
    // Starts unmuted.
    await expect(toggle).toHaveAttribute('aria-pressed', 'false');

    // Mute via the typed RPC.
    await toggle.click();
    await expect(toggle).toHaveAttribute('aria-pressed', 'true', { timeout: 10000 });

    // Reload the workspace — the mute state must survive from the persisted
    // ListMyScenes read-back (not just the in-session optimistic update).
    await page.goto(`/scenes?watch=${sceneId}`);
    await expect(page.locator('[data-testid="scenes-workspace"]')).toBeVisible({ timeout: 15000 });
    const toggleAfter = page.getByTestId('scene-mute-toggle');
    await expect(toggleAfter).toBeVisible({ timeout: 10000 });
    await expect(toggleAfter).toHaveAttribute('aria-pressed', 'true', { timeout: 10000 });
  });

  // ── S2b: Navigate-on-select from a sub-route ────────────────────────────────
  //
  // Regression guard for holomush-5rh.30: now that the scene-list sidebar is
  // persistent on every /scenes/* route (ScenesShell), selecting a My Scenes item
  // while on a SUB-route (/scenes/browse) must both select the scene AND navigate
  // back to /scenes — handleSceneSelect's goto('/scenes') — so the live center
  // (log + composer) renders. Without it the user is stranded on the sub-route
  // with an active-but-invisible scene. The creator is auto-joined as owner, so
  // the seeded scene appears in the sidebar's "My Scenes" listbox.
  test('selecting a My Scenes item from a sub-route returns to /scenes and shows the scene', async ({
    page,
  }) => {
    await registerAndEnterTerminal(page, 'nvs');

    const title = `NavSelect ${Date.now()}`;
    const sceneId = await createSceneViaTerminal(page, title);
    expect(sceneId).toMatch(/^[0-9A-Z]{26}$/);

    // Land on a sub-route — the persistent sidebar lists "My Scenes".
    await page.goto('/scenes/browse');
    await expect(page.locator('[data-testid="scenes-workspace"]')).toBeVisible({ timeout: 15000 });

    // Click the seeded scene in the sidebar's My Scenes listbox (NOT the browse
    // board list, which uses role="list"/role="listitem").
    const item = page
      .getByRole('listbox', { name: 'My scenes' })
      .getByRole('option')
      .filter({ hasText: title });
    await expect(item).toBeVisible({ timeout: 10000 });
    await item.click();

    // handleSceneSelect navigates back to /scenes and renders the scene's center.
    await expect(page).toHaveURL(/\/scenes$/, { timeout: 10000 });
    await expect(page.locator('.font-semibold').filter({ hasText: title })).toBeVisible({
      timeout: 10000,
    });
    await expect(page.getByRole('log', { name: 'scene log' })).toBeVisible({ timeout: 10000 });
  });

  // ── S2c: Deep-link selection via in-layout client-side navigation ───────────
  //
  // Regression guard for the PR #4520 review finding: SceneBoardRow's "Join"
  // (and "Watch") do a client-side goto('/scenes?join=…') from the browse board.
  // Because ScenesShell lives in the scenes LAYOUT and persists across /scenes/*,
  // it must consume those params REACTIVELY ($effect on page.url) — reading them only
  // in onMount skipped selection on this in-layout navigation, leaving the user on
  // the board with the scene unselected.
  test('Join from the browse board selects the scene via in-layout navigation', async ({
    page,
  }) => {
    await registerAndEnterTerminal(page, 'dlk');

    const title = `DeepLink ${Date.now()}`;
    const sceneId = await createSceneViaTerminal(page, title);
    expect(sceneId).toMatch(/^[0-9A-Z]{26}$/);

    // The seeded open+active scene is listed on the board with a Join action.
    await page.goto('/scenes/browse');
    const joinBtn = page.getByRole('button', { name: `Join scene ${title}` });
    await expect(joinBtn).toBeVisible({ timeout: 15000 });
    await joinBtn.click();

    // Client-side goto('/scenes?join=…') → ScenesShell's reactive effect selects the
    // scene and replaceState's the URL to /scenes, rendering the live center.
    await expect(page).toHaveURL(/\/scenes$/, { timeout: 10000 });
    await expect(page.locator('.font-semibold').filter({ hasText: title })).toBeVisible({
      timeout: 10000,
    });
    await expect(page.getByRole('log', { name: 'scene log' })).toBeVisible({ timeout: 10000 });
  });

  // ── S3: Participate — pose appears live in the scene log ─────────────────
  //
  // Owner enters the workspace, types a pose in the composer, clicks Pose,
  // and verifies the full end-to-end flow:
  //   1. Draft clears (button goes disabled again) — send() succeeded.
  //   2. No client-side error is shown.
  //   3. The PoseCard for the submitted text appears in the scene log — the
  //      encrypted scene_pose event was emitted, decrypted by the server, and
  //      pushed to the browser stream. Requires E2E KEK provisioning
  //      (holomush-5rh.8.27) so sensitive events can be emitted and decrypted.
  //
  // The end-to-end flow (SetSceneFocus → JoinFocus → pose routes to scene_log)
  // is also proven by the integration test in
  // test/integration/scenes/set_scene_focus_participation_test.go (holomush-5rh.8.26).
  test('workspace composer submits pose and pose card appears live in the scene log', async ({ page }) => {
    await registerAndEnterTerminal(page, 'prt');

    const title = `PoseTest ${Date.now()}`;
    const sceneId = await createSceneViaTerminal(page, title);

    await page.goto(`/scenes?watch=${sceneId}`);
    await expect(page.locator('[data-testid="scenes-workspace"]')).toBeVisible({ timeout: 15000 });
    await expect(page.locator('.font-semibold').filter({ hasText: title })).toBeVisible({
      timeout: 10000,
    });

    // Wait for composer to be ready.
    const composer = page.locator('textarea[name="scene-composer"]');
    await expect(composer).toBeVisible({ timeout: 15000 });
    await expect(composer).toBeEnabled();

    // Write and submit a pose.
    const poseText = `PoseE2E-${Date.now()}`;
    await composer.fill(poseText);
    // Wait for Svelte's reactive draftText to reflect the filled value so the
    // Send Pose button (disabled when draftText is empty) becomes enabled.
    const sendPoseBtn = page.getByRole('button', { name: 'Send pose' });
    await expect(sendPoseBtn).toBeEnabled({ timeout: 5000 });
    await sendPoseBtn.click();

    // 1. Successful send() invocation clears the draft → button goes disabled.
    await expect(sendPoseBtn).toBeDisabled({ timeout: 5000 });

    // 2. No client-side errorMsg paragraph should be rendered.
    await expect(page.locator('p.text-destructive')).not.toBeVisible();

    // 3. The pose card must appear in the scene log. The log region is
    //    role="log" aria-label="scene log"; each entry renders as <article>
    //    containing a <p> with the pose text. Playwright auto-waits here;
    //    the 15s timeout covers JetStream fan-out + decrypt + WebSocket push.
    const sceneLog = page.getByRole('log', { name: 'scene log' });
    await expect(sceneLog.locator('article').filter({ hasText: poseText })).toBeVisible({
      timeout: 15000,
    });
  });

  // ── S4: Terminal isolation — workspace focus doesn't disturb terminal ──────
  //
  // Opens terminal in tab 1 (registered player), workspace in tab 2 (same
  // browser context = shared auth cookie). After the workspace loads, the
  // terminal tab must still receive `say` events — the workspace's alt-session
  // stream must not interfere with the terminal's own stream.
  test('workspace open in a second tab does not disturb the terminal stream', async ({
    browser,
  }) => {
    // This multi-tab spec chains many sequential waits — registerAndEnterTerminal
    // (~40s of ceilings), scene create (~10s), token1 (~10s), tab-2 workspace
    // toBeVisible (20s) and the 30s WebGetScene focus-drain wait, then the token2
    // poll. Their worst-case ceilings sum past even the CI-scaled suite per-test
    // budget (60s), so give this test its own headroom — otherwise a slow CI
    // runner kills it mid-chain with a generic timeout. Happy path finishes in
    // seconds; this only bounds the pathological-slow case (holomush-mwmzt).
    test.setTimeout(150000);

    const ctx: BrowserContext = await browser.newContext();
    try {
      // ── Tab 1: register and enter terminal ──
      const terminalPage = await ctx.newPage();
      // Failure diagnostics. This spec failed 2/2 on the Playwright 1.62 -> 1.64
      // image bump (Chromium 151 -> 156) with only "predicate timeout" to go on,
      // and the trace artifact is not always reachable from where the failure is
      // triaged. Record what the terminal tab saw so the job log alone can tell a
      // dropped stream, a rejected SendCommand or a never-delivered event apart.
      const tab1Console: string[] = [];
      terminalPage.on('console', (msg) => {
        if (msg.type() === 'error' || msg.type() === 'warning') {
          tab1Console.push(`[${msg.type()}] ${msg.text()}`);
        }
      });
      terminalPage.on('pageerror', (err) => tab1Console.push(`[pageerror] ${err.message}`));
      terminalPage.on('requestfailed', (req) =>
        tab1Console.push(`[requestfailed] ${req.url()} ${req.failure()?.errorText ?? ''}`),
      );
      const tab1Streams: string[] = [];
      terminalPage.on('response', (r) => {
        if (r.url().includes('/StreamEvents')) {
          tab1Streams.push(`${new Date().toISOString()} ${r.status()} ${r.url()}`);
        }
      });
      await registerAndEnterTerminal(terminalPage, 'iso');

      // Create a scene from the terminal so the workspace has something to load.
      const title = `IsoTest ${Date.now()}`;
      const sceneId = await createSceneViaTerminal(terminalPage, title);

      // Confirm the terminal stream is live before opening the workspace.
      const token1 = `iso-before-${Date.now()}`;
      const sayBefore = await currentEventCount(terminalPage);
      await sendCommand(terminalPage, `say ${token1}`);
      await waitForOutputMatching(terminalPage, new RegExp(token1), sayBefore);

      // ── Tab 2: workspace tab (same auth context → shared player cookie) ──
      //
      // The terminal's token2 (below) MUST be measured AFTER tab 2's scene-focus
      // setup has fully drained, not during it. The page's onMount fires
      // workspaceStore.select() un-awaited, which drives WebSetSceneFocus
      // (→ JoinFocus + DEK EnsureParticipant) and then WebGetScene last; while
      // that burst runs it contends with the terminal's
      // say→location→JetStream→WS delivery path, and under peak two-context CI
      // load that contention pushed the old time-boxed token2 poll past even a
      // 150s budget (holomush-mwmzt). `scenes-workspace` is the page's root div
      // (present at first paint), so toBeVisible is NOT a load signal — gate on
      // the RPC chain instead. Awaiting the trailing WebGetScene response (the
      // last call in select(), so it transitively proves WebSetSceneFocus
      // returned) closes the contention window deterministically rather than
      // racing it on a timer.
      const workspacePage = await ctx.newPage();
      const focusBurstDone = workspacePage.waitForResponse(
        (r) => r.url().includes('/WebGetScene') && r.request().method() === 'POST',
        { timeout: 30000 },
      );
      await workspacePage.goto(`/scenes?watch=${sceneId}`);
      await expect(
        workspacePage.locator('[data-testid="scenes-workspace"]'),
      ).toBeVisible({ timeout: 20000 });
      await focusBurstDone; // tab 2's alt-session scene-focus setup has drained

      // ── Assert terminal tab still receives events after workspace is live ──
      await terminalPage.bringToFront();
      const token2 = `iso-after-${Date.now()}`;
      const sayAfter = await currentEventCount(terminalPage);
      const sendCommandResponse = terminalPage.waitForResponse(
        (r) => r.url().includes('/SendCommand') && r.request().method() === 'POST',
        { timeout: 30000 },
      );
      const sayAtMs = Date.now();
      await sendCommand(terminalPage, `say ${token2}`);
      // This asserts the real invariant: the terminal (grid focus) KEEPS its
      // location subscription after the comms_hub connection focuses a scene.
      // That per-connection isolation is pinned deterministically by
      // INV-SCENE-23 (test/integration/scenes/multi_connection_visibility_test.go)
      // and TestSendToConnection_TargetsOneConnectionOnly
      // (internal/grpc/stream_registry_test.go), so the EVENT is guaranteed to
      // arrive — the only question is latency.
      //
      // token2's poll gets a CI-scaled ceiling, NOT the default 10s. The mwmzt
      // focus-burst-drain (the `await focusBurstDone` above) closes the
      // CLIENT-side RPC contention, but two residual latency sources survive it
      // on a loaded runner: (1) tab 1 was backgrounded while tab 2 was front, so
      // its WebSocket processing was browser-throttled until bringToFront()
      // above, and (2) JoinFocus / DEK EnsureParticipant trigger SERVER-side
      // focus settling that continues briefly after the RPCs return. Under peak
      // two-context CI load these push token2's say→JetStream→WS→render past 10s
      // (holomush-hjk6x: this spec passed on #4492's E2E gate but flaked twice on
      // #4493's, a Go-only diff — pure load variance). 30s on CI matches this
      // test's other budgets (the 30s WebGetScene wait, the 150s test ceiling);
      // a genuine delivery regression never arrives, so 30s still fails it.
      try {
        await waitForOutputMatching(
          terminalPage,
          new RegExp(token2),
          sayAfter,
          process.env.CI ? 30000 : 10000,
        );
      } catch (err) {
        // Dump the terminal tab's view of the world before rethrowing. Everything
        // here is best-effort: a diagnostic that throws would mask the failure.
        const diag: Record<string, unknown> = { token2, sayAfter };
        try {
          diag.browser = browser.version();
          diag.sendCommand = await sendCommandResponse.then(
            async (r) => ({
              status: r.status(),
              // The Connect transport posts JSON, so the request body shows the
              // connection_id the terminal tab actually routed the say through.
              request: r.request().postData(),
              body: await r.text().catch(() => '<unreadable>'),
            }),
            (e: unknown) => `no response: ${e instanceof Error ? e.message : String(e)}`,
          );
          diag.visibility = await terminalPage.evaluate(() => ({
            visibilityState: document.visibilityState,
            hasFocus: document.hasFocus(),
          }));
          diag.connPill = await terminalPage
            .locator('[data-testid="conn-pill"]')
            .getAttribute('data-status');
          const events = terminalPage.locator('[data-testid="event"]');
          const count = await events.count();
          diag.eventCount = count;
          diag.eventsSinceSay = await events.allTextContents().then((all) => all.slice(sayAfter));
          diag.workspaceEvents = await workspacePage
            .locator('[data-testid="event"]')
            .allTextContents()
            .then((all) => all.filter((t) => t.includes(token2)));
          // The scene log renders PoseCard/OocLine, not [data-testid="event"];
          // a say redirected into the scene shows up in the workspace text.
          diag.workspaceShowsToken2 = await workspacePage
            .locator('[data-testid="scenes-workspace"]')
            .innerText()
            .then((t) => t.includes(token2));
          // Server-side truth: which connection carried a scene FocusKey, what
          // the session's PresentingFocus was, and which subject the say landed
          // on in the audit tier (a plaintext location say is found by token; an
          // encrypted scene say is not, but leaves a fresh scene-subject row).
          const terminalSessionId = await getClientSessionId(terminalPage);
          diag.terminalSessionId = terminalSessionId;
          diag.sessionFocusState = terminalSessionId
            ? await db.getSessionFocusState(terminalSessionId)
            : null;
          diag.auditRowsWithToken2 = await db.findAuditEventsContaining(token2);
          diag.sceneAuditRowsSinceSay = await db.getAuditEventsSince(`.scene.${sceneId}`, sayAtMs);
          diag.tab1Streams = tab1Streams;
          diag.tab1Console = tab1Console;
        } catch (diagErr) {
          diag.diagnosticsError = diagErr instanceof Error ? diagErr.message : String(diagErr);
        }
        console.log(`[iso-diag] ${JSON.stringify(diag, null, 2)}`);
        throw err;
      }

      // Terminal page shows no scenes-workspace UI.
      await expect(
        terminalPage.locator('[data-testid="scenes-workspace"]'),
      ).not.toBeVisible();
    } finally {
      await ctx.close();
    }
  });

  // ── S5: Export — ended scene → md + jsonl downloads with correct filenames ─
  //
  // The scene read page (`/scenes/[id]`) exposes two download buttons. For an
  // ended scene where the caller is a participant, it uses the exportScene RPC
  // path. Playwright's `waitForEvent('download')` captures the triggered download
  // without relying on browser navigation — no sleep needed.
  //
  // Note: only create + end are exercised here (no pose step). The scene creator
  // is automatically a participant, so exportScene is accessible. An empty log
  // still produces a valid downloadable file (sentinel content); the buttons'
  // existence and the filename pattern are what this test asserts.
  test('scene read page triggers md and jsonl downloads with correct filenames', async ({
    page,
  }) => {
    await registerAndEnterTerminal(page, 'exp');

    // Create then immediately end the scene.
    const title = `ExportTest ${Date.now()}`;
    const sceneId = await createSceneViaTerminal(page, title);

    const endBefore = await currentEventCount(page);
    await sendCommand(page, `scene end ${sceneId}`);
    await waitForOutputMatching(page, /ended/, endBefore);

    // DB: confirm ended.
    await expect(async () => {
      const s = await db.getSceneById(sceneId);
      expect(s?.state).toBe('ended');
    }).toPass({ timeout: 5000 });

    // Navigate to the scene read page.
    await page.goto(`/scenes/${sceneId}`);
    await expect(page.getByRole('heading').filter({ hasText: title })).toBeVisible({
      timeout: 15000,
    });

    // Slug mirrors the app's slugify(): lowercase, non-alphanum runs → '-'.
    const slug = title.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');

    // ── Download JSONL ──
    const [downloadJsonl] = await Promise.all([
      page.waitForEvent('download'),
      page.getByRole('button', { name: 'Download scene as JSONL' }).click(),
    ]);
    expect(downloadJsonl.suggestedFilename()).toBe(`${slug}.jsonl`);

    // ── Download Markdown ──
    const [downloadMd] = await Promise.all([
      page.waitForEvent('download'),
      page.getByRole('button', { name: 'Download scene as Markdown' }).click(),
    ]);
    expect(downloadMd.suggestedFilename()).toBe(`${slug}.md`);
  });

  // ── S6: Guest guard — guest login → /scenes redirects to /terminal ────────
  //
  // The scenes +layout.ts calls webCheckSession and throws redirect(302,
  // '/terminal') when session.isGuest is true. This is the client-side
  // convenience guard for INV-SCENE-64.
  test('guest player navigating to /scenes is redirected to /terminal', async ({ page }) => {
    // Enter as a guest via the landing page (this guard test must stay a guest).
    await page.goto('/');
    await page.getByRole('main').getByRole('button', { name: 'Try as Guest' }).click();
    await expect(page).toHaveURL(/\/terminal/, { timeout: 10000 });
    await expect(page.locator('.terminal-layout')).toBeVisible({ timeout: 10000 });

    // Direct navigation to /scenes must redirect back to /terminal.
    await page.goto('/scenes');
    await expect(page).toHaveURL(/\/terminal/, { timeout: 10000 });

    // Scenes workspace must NOT render.
    await expect(page.locator('[data-testid="scenes-workspace"]')).not.toBeVisible();
  });

  // ── S7: Mobile viewport — sheets open/close; log readable ────────────────
  //
  // At 390×844 the workspace hides the desktop three-pane layout and shows a
  // mobile header bar with two trigger buttons. Each triggers a shadcn Sheet
  // (role=dialog). The log region must remain reachable in the center pane.
  test('mobile viewport sheet triggers open dialogs and log is readable', async ({ page }) => {
    await registerAndEnterTerminal(page, 'mob');
    const title = `MobileTest ${Date.now()}`;
    const sceneId = await createSceneViaTerminal(page, title);

    // Set mobile viewport before navigating so layout renders at mobile size.
    await page.setViewportSize({ width: 390, height: 844 });

    await page.goto(`/scenes?watch=${sceneId}`);
    await expect(page.locator('[data-testid="scenes-workspace"]')).toBeVisible({ timeout: 15000 });

    // Wait for the scene to be selected (title visible in mobile header text).
    await expect(page.locator('text=' + title).first()).toBeVisible({ timeout: 10000 });

    // ── Scene list sheet ──
    const listTrigger = page.getByRole('button', { name: 'Open scene list' });
    await expect(listTrigger).toBeVisible();
    await listTrigger.click();

    // Sheet (role=dialog) opens.
    const listDialog = page.getByRole('dialog').first();
    await expect(listDialog).toBeVisible({ timeout: 5000 });

    // The sheet contains the scene list nav.
    await expect(listDialog.getByRole('navigation', { name: 'Scene list' })).toBeVisible();

    // Dismiss with Escape.
    await page.keyboard.press('Escape');
    await expect(listDialog).not.toBeVisible({ timeout: 5000 });

    // ── Context rail sheet ──
    const contextTrigger = page.getByRole('button', { name: 'Open scene context' });
    await expect(contextTrigger).toBeVisible();
    await contextTrigger.click();

    const contextDialog = page.getByRole('dialog').first();
    await expect(contextDialog).toBeVisible({ timeout: 5000 });

    await page.keyboard.press('Escape');
    await expect(contextDialog).not.toBeVisible({ timeout: 5000 });

    // ── Log region readable ──
    await expect(page.getByRole('log', { name: 'scene log' })).toBeVisible({ timeout: 5000 });
  });

  // ── S8: A11y — structural roles on /scenes ───────────────────────────────
  //
  // A11y path: NO axe/AxeBuilder dependency found in web/package.json or
  // web/e2e/ (confirmed by `rg -ln "axe|AxeBuilder" web/e2e/ web/package.json`
  // returning no matches). Asserting STRUCTURAL roles added in task .8.18:
  //   • role="log" with aria-live="polite" in the center pane
  //   • nav landmark (scene list sidebar)
  //   • main landmark (center pane)
  //   • role="listbox" (roving-tabindex scene list)
  //   • role="option" items within the listbox (when a scene is present)
  test('structural a11y roles are present on the scenes workspace', async ({ page }) => {
    await registerAndEnterTerminal(page, 'a11y');
    const title = `A11yTest ${Date.now()}`;
    const sceneId = await createSceneViaTerminal(page, title);

    await page.goto(`/scenes?watch=${sceneId}`);
    await expect(page.locator('[data-testid="scenes-workspace"]')).toBeVisible({ timeout: 15000 });

    // Wait for the scene to be selected (title visible).
    await expect(page.locator('.font-semibold').filter({ hasText: title })).toBeVisible({
      timeout: 10000,
    });

    // role="log" with aria-live="polite" — the scene log region (center pane).
    const logEl = page.getByRole('log', { name: 'scene log' });
    await expect(logEl).toBeVisible();
    await expect(logEl).toHaveAttribute('aria-live', 'polite');

    // nav landmark — scene list sidebar. Both desktop and mobile navs are in the
    // DOM; at least one must be attached (desktop is hidden md:flex but in DOM).
    const navs = page.getByRole('navigation', { name: 'Scene list' });
    await expect(navs.first()).toBeAttached();

    // main landmark — center pane. The workspace has two <main> elements (the
    // scene-info panel and the center pane); use .first() to avoid strict-mode
    // violation while still asserting at least one main landmark is visible.
    await expect(page.getByRole('main').first()).toBeVisible();

    // role="listbox" — roving-tabindex scene list. Both desktop/mobile share the
    // same listbox role; at least one must be attached.
    const listboxes = page.getByRole('listbox', { name: 'My scenes' });
    await expect(listboxes.first()).toBeAttached();

    // role="option" within the listbox — our scene is listed as an option.
    const options = page.getByRole('option');
    await expect(options.first()).toBeAttached();
  });

  test('registered player creates a scene from the web GUI with no telnet', async ({ page }) => {
    // Register a fresh (non-guest) player via the existing onboarding helper
    // (web/e2e/scenes.spec.ts:217). "No telnet" means the SCENE is created via the
    // GUI below — never a typed `scene create` command; normal registration is fine.
    await registerAndEnterTerminal(page, 'cweb');

    await page.goto('/scenes');

    // Empty workspace → create affordance is present.
    const newSceneBtn = page.getByRole('button', { name: 'New scene' }).first();
    await expect(newSceneBtn).toBeVisible({ timeout: 10000 });
    await newSceneBtn.click();

    const title = `Web Made ${Date.now()}`;
    await page.getByLabel('Title').fill(title);
    await page.getByRole('button', { name: 'Create scene' }).click();

    // The new scene appears in My Scenes and becomes the focused scene.
    await expect(page.getByRole('listbox', { name: 'My scenes' }).getByText(title)).toBeVisible({ timeout: 10000 });
    await expect(page.getByRole('log', { name: 'scene log' })).toBeVisible({ timeout: 10000 });
  });
});
