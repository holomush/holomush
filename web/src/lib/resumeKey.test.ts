// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { clearResumeKeys, loadResumeKey, saveResumeKey } from './resumeKey';

describe('resume key store', () => {
  beforeEach(() => {
    sessionStorage.clear();
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('keeps one resume key for each session and surface', () => {
    expect(loadResumeKey('S1', 'terminal')).toBe('');

    saveResumeKey('S1', 'terminal', 'KEY_TERMINAL');
    saveResumeKey('S1', 'workspace', 'KEY_WORKSPACE');
    saveResumeKey('S2', 'terminal', 'KEY_OTHER_SESSION');

    expect(loadResumeKey('S1', 'terminal')).toBe('KEY_TERMINAL');
    expect(loadResumeKey('S1', 'workspace')).toBe('KEY_WORKSPACE');
    expect(loadResumeKey('S2', 'terminal')).toBe('KEY_OTHER_SESSION');
    expect(sessionStorage.getItem('holomush-resume:S1:terminal')).toBe('KEY_TERMINAL');

    sessionStorage.setItem('holomush-session', 'kept');
    clearResumeKeys('S1');

    expect(loadResumeKey('S1', 'terminal')).toBe('');
    expect(loadResumeKey('S1', 'workspace')).toBe('');
    expect(loadResumeKey('S2', 'terminal')).toBe('KEY_OTHER_SESSION');

    clearResumeKeys();

    expect(loadResumeKey('S1', 'terminal')).toBe('');
    expect(loadResumeKey('S1', 'workspace')).toBe('');
    expect(loadResumeKey('S2', 'terminal')).toBe('');
    expect(sessionStorage.getItem('holomush-session')).toBe('kept');
  });

  it('clears no key when the session id is empty', () => {
    saveResumeKey('S1', 'terminal', 'KEY_TERMINAL');

    clearResumeKeys('');

    expect(loadResumeKey('S1', 'terminal')).toBe('KEY_TERMINAL');
  });

  it('returns no key when the storage cannot be read', () => {
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new DOMException('denied', 'SecurityError');
    });

    expect(loadResumeKey('S1', 'terminal')).toBe('');
  });

  it('does not throw when the storage cannot be written', () => {
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new DOMException('full', 'QuotaExceededError');
    });

    expect(() => saveResumeKey('S1', 'terminal', 'KEY_TERMINAL')).not.toThrow();
  });

  it('does not throw when the storage cannot be cleared', () => {
    vi.spyOn(Storage.prototype, 'key').mockImplementation(() => {
      throw new DOMException('denied', 'SecurityError');
    });

    expect(() => clearResumeKeys()).not.toThrow();
  });
});
