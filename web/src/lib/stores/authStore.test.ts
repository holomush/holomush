// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

import { describe, it, expect, beforeEach } from 'vitest';
import {
  authState,
  setPlayerProfile,
  setCharacterSession,
  clearAuth,
  clearCharacterSession,
} from './authStore';
import { loadResumeKey, saveResumeKey } from '#lib/resumeKey.ts';
import { get } from 'svelte/store';

describe('authStore.setPlayerProfile', () => {
  beforeEach(() => {
    sessionStorage.clear();
    clearAuth();
  });

  it('stores playerId, playerName, isGuest, characters', () => {
    setPlayerProfile({
      playerId: '01KQ2Y5ETK5957724MGZ2H2TDB',
      playerName: 'Jasper Iodine',
      isGuest: true,
      characters: [{ characterId: '01KQ', name: 'Jasper Iodine' }],
      roles: [],
    });
    const s = get(authState);
    expect(s.playerId).toBe('01KQ2Y5ETK5957724MGZ2H2TDB');
    expect(s.playerName).toBe('Jasper Iodine');
    expect(s.isGuest).toBe(true);
    expect(s.characters).toHaveLength(1);
    expect(s.isPlayerAuthenticated).toBe(true);
  });

  it('stores the roles nav hint the session response carried', () => {
    setPlayerProfile({
      playerId: '01KQ',
      playerName: 'X',
      isGuest: false,
      characters: [],
      roles: ['admin', 'moderator'],
    });
    expect(get(authState).roles).toEqual(['admin', 'moderator']);
  });

  it('clearAuth resets all profile fields', () => {
    setPlayerProfile({
      playerId: '01KQ',
      playerName: 'X',
      isGuest: false,
      characters: [],
      roles: [],
    });
    clearAuth();
    const s = get(authState);
    expect(s.playerId).toBeNull();
    expect(s.playerName).toBeNull();
    expect(s.isGuest).toBe(false);
    expect(s.characters).toEqual([]);
    expect(s.isPlayerAuthenticated).toBe(false);
  });

  it('clearAuth resets roles, so a stale admin hint cannot outlive the session in one tab', () => {
    setPlayerProfile({
      playerId: '01KQ',
      playerName: 'X',
      isGuest: false,
      characters: [],
      roles: ['admin'],
    });
    clearAuth();
    expect(get(authState).roles).toEqual([]);
  });
});

describe('authStore.clearCharacterSession', () => {
  beforeEach(() => {
    sessionStorage.clear();
    clearAuth();
  });

  it('removes the resume keys of the session that ended and keeps the keys of another session', () => {
    setCharacterSession('S_ENDED', 'Ada');
    saveResumeKey('S_ENDED', 'terminal', 'KEY_ENDED');
    saveResumeKey('S_LIVE', 'workspace', 'KEY_LIVE');

    clearCharacterSession();

    expect(loadResumeKey('S_ENDED', 'terminal')).toBe('');
    expect(loadResumeKey('S_LIVE', 'workspace')).toBe('KEY_LIVE');
    expect(get(authState).sessionId).toBeNull();
  });

  it('clearAuth removes the resume keys of each session', () => {
    saveResumeKey('S_LIVE', 'workspace', 'KEY_LIVE');

    clearAuth();

    expect(loadResumeKey('S_LIVE', 'workspace')).toBe('');
  });
});
