<!--
  SPDX-License-Identifier: Apache-2.0
  Copyright 2026 HoloMUSH Contributors
-->
<script lang="ts">
  import { createClient } from '@connectrpc/connect';
  import { WebService } from '#lib/connect/holomush/web/v1/web_pb.ts';
  import { transport } from '#lib/transport.ts';
  import { setCharacterSession, setPlayerProfile, clearAuth } from '#lib/stores/authStore.ts';
  import { isStaleSession } from '#lib/util/stale.ts';
  import { goto } from '$app/navigation';
  import { Button } from '#lib/components/ui/button/index.ts';
  import * as Card from '#lib/components/ui/card/index.ts';
  import { Input } from '#lib/components/ui/input/index.ts';
  import { Label } from '#lib/components/ui/label/index.ts';
  import { Separator } from '#lib/components/ui/separator/index.ts';
  import { Checkbox } from '#lib/components/ui/checkbox/index.ts';

  let {
    data,
  }: {
    data: {
      authenticated: boolean;
      playerName?: string;
      characters?: { characterId: string; characterName?: string }[];
    };
  } = $props();

  const client = createClient(WebService, transport);

  let username = $state('');
  let password = $state('');
  let error = $state('');
  let busy = $state(false);
  let rememberMe = $state(false);

  async function isAlreadySignedIn(): Promise<boolean> {
    try {
      await client.webCheckSession({});
      return true;
    } catch {
      return false;
    }
  }

  async function handleLogin() {
    if (!username || !password) {
      error = 'Username and password are required.';
      return;
    }
    error = '';
    busy = true;
    try {
      if (await isAlreadySignedIn()) {
        location.reload();
        return;
      }
      const resp = await client.webAuthenticatePlayer({ username, password, rememberMe });
      if (resp.success) {
        const autoCharId = resp.defaultCharacterId || (resp.characters.length === 1 ? resp.characters[0].characterId : '');
        if (autoCharId) {
          const selectResp = await client.webSelectCharacter({
            characterId: autoCharId,
          });
          if (selectResp.success) {
            setCharacterSession(selectResp.sessionId, selectResp.characterName);
            goto('/terminal');
            return;
          }
        }
        goto('/characters');
      } else if (resp.errorCode === 'ALREADY_AUTHENTICATED') {
        location.reload();
      } else {
        error = resp.errorMessage || 'Login failed.';
      }
    } catch (e) {
      error = e instanceof Error ? e.message : 'Login failed.';
    } finally {
      busy = false;
    }
  }

  async function handleGuest() {
    error = '';
    busy = true;
    try {
      if (await isAlreadySignedIn()) {
        // Spec §4.4.4 pre-gate — load() should already have rendered the
        // authenticated branch. Reload to pick it up.
        location.reload();
        return;
      }
      const resp = await client.webCreateGuest({});
      if (resp.success) {
        // Match +page.ts/(authed)/+layout.ts: round-trip webCheckSession so
        // setPlayerProfile gets playerId/isGuest/characters (WebCreateGuest
        // doesn't return playerId or isGuest). If the round-trip throws on a
        // connection that just succeeded webCreateGuest (transient blip),
        // fall back to a minimal profile built from resp so the user proceeds
        // — leaving them on /login with an error while the server has already
        // minted the guest cookie is the worse failure mode. (authed)/+layout.ts
        // re-runs webCheckSession and overwrites with the full profile on the
        // next load.
        try {
          const session = await client.webCheckSession({});
          setPlayerProfile({
            playerId: session.playerId,
            playerName: session.playerName,
            isGuest: session.isGuest,
            characters: session.characters.map((c) => ({
              characterId: c.characterId,
              name: c.characterName,
            })),
            roles: session.roles,
          });
        } catch (checkErr) {
          console.warn('webCheckSession after webCreateGuest failed; using fallback profile', checkErr);
          setPlayerProfile({
            playerId: '',
            playerName: resp.currentPlayerName || 'Guest',
            isGuest: true,
            characters: resp.characters.map((c) => ({
              characterId: c.characterId,
              name: c.characterName,
            })),
            // No session response, so no roles hint and no Admin rail entry.
            // Fail-closed and correct: the RPCs deny regardless.
            roles: [],
          });
        }
        const charId = resp.defaultCharacterId || resp.characters[0]?.characterId;
        if (charId) {
          const selectResp = await client.webSelectCharacter({ characterId: charId });
          if (selectResp.success) {
            setCharacterSession(selectResp.sessionId, selectResp.characterName);
            goto('/terminal');
            return;
          }
        }
        goto('/characters');
      } else if (resp.errorCode === 'ALREADY_AUTHENTICATED') {
        // Server-side backstop fired — same handling as the pre-gate.
        location.reload();
      } else {
        error = resp.errorMessage || 'Guest login failed.';
      }
    } catch (e) {
      error = e instanceof Error ? e.message : 'Guest login failed.';
    } finally {
      busy = false;
    }
  }

  async function handleContinue() {
    busy = true;
    error = '';
    try {
      const chars = data.characters ?? [];
      if (chars.length === 0) {
        goto('/characters');
        return;
      }
      if (chars.length === 1) {
        const selectResp = await client.webSelectCharacter({ characterId: chars[0].characterId });
        if (selectResp.success) {
          setCharacterSession(selectResp.sessionId, selectResp.characterName);
          goto('/terminal');
          return;
        }
        error = selectResp.errorMessage || 'Could not resume session.';
        return;
      }
      goto('/characters');
    } catch (e) {
      // Cookie expired or revoked between page load and Continue click —
      // self-recover instead of stranding the user on the authenticated UI.
      if (isStaleSession(e)) {
        clearAuth();
        await goto('/');
        return;
      }
      error = e instanceof Error ? e.message : 'Could not resume session.';
    } finally {
      busy = false;
    }
  }

  async function handleLogout() {
    busy = true;
    error = '';
    try {
      await client.webLogout({});
    } catch (e) {
      // Stale-session errors mean the cookie was already invalid server-side
      // — treat as success and continue to clear local state. Other errors
      // (network, etc.) leave the server cookie intact, so clearing local
      // state and reloading would let the cookie immediately re-authenticate
      // the user; surface the error and bail instead.
      if (!isStaleSession(e)) {
        error = e instanceof Error ? e.message : 'Logout failed.';
        busy = false;
        return;
      }
    }
    clearAuth();
    busy = false;
    // Reload so the load() function re-runs and re-renders the form branch.
    location.reload();
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter') handleLogin();
  }
</script>

<div class="flex items-center justify-center min-h-[calc(100vh-36px)]" data-testid="login-page">
  {#if data.authenticated}
    <Card.Root class="w-full max-w-[360px]">
      <Card.Header>
        <Card.Title class="text-center">Already Signed In</Card.Title>
      </Card.Header>
      <Card.Content class="space-y-4">
        {#if error}
          <div class="rounded-md border border-destructive bg-destructive/10 p-3 text-sm text-destructive" data-testid="login-error">{error}</div>
        {/if}
        <p class="text-sm text-center">
          Signed in as <strong>{data.playerName}</strong>
        </p>
      </Card.Content>
      <Card.Footer class="flex-col gap-4">
        <Button class="w-full" disabled={busy} onclick={handleContinue} data-testid="continue-button">
          Continue
        </Button>
        <Button
          variant="outline"
          class="w-full"
          disabled={busy}
          onclick={handleLogout}
          data-testid="logout-button"
        >
          Sign out
        </Button>
      </Card.Footer>
    </Card.Root>
  {:else}
    <Card.Root class="w-full max-w-[360px]">
      <Card.Header>
        <Card.Title class="text-center">Sign In</Card.Title>
      </Card.Header>
      <form onsubmit={(e) => { e.preventDefault(); handleLogin(); }}>
        <Card.Content class="space-y-4">
          {#if error}
            <div class="rounded-md border border-destructive bg-destructive/10 p-3 text-sm text-destructive" data-testid="login-error">{error}</div>
          {/if}

          <div class="space-y-2">
            <Label for="username">Username</Label>
            <Input
              id="username"
              name="username"
              type="text"
              bind:value={username}
              placeholder="username"
              autocomplete="username"
              onkeydown={handleKeydown}
            />
          </div>

          <div class="space-y-2">
            <Label for="password">Password</Label>
            <Input
              id="password"
              name="password"
              type="password"
              bind:value={password}
              placeholder="••••••••"
              autocomplete="current-password"
              onkeydown={handleKeydown}
            />
          </div>

          <div class="flex items-center justify-between">
            <label class="flex items-center gap-2 text-sm cursor-pointer">
              <Checkbox bind:checked={rememberMe} name="rememberMe" />
              <span>Remember me</span>
            </label>
            <a href="/reset" class="text-sm text-muted-foreground hover:text-primary">Forgot password?</a>
          </div>
        </Card.Content>
        <Card.Footer class="flex-col gap-4">
          <Button type="submit" class="w-full" disabled={busy}>
            {busy ? 'Signing in...' : 'Sign In'}
          </Button>
          <p class="text-sm text-muted-foreground text-center">
            New here? <a href="/register" class="text-primary hover:underline">Create an account</a>
          </p>
          <div class="flex items-center gap-2 w-full">
            <Separator class="flex-1" />
            <span class="text-xs text-muted-foreground">or</span>
            <Separator class="flex-1" />
          </div>
          <Button type="button" variant="outline" class="w-full" disabled={busy} onclick={handleGuest}>
            Try as Guest →
          </Button>
        </Card.Footer>
      </form>
    </Card.Root>
  {/if}
</div>
