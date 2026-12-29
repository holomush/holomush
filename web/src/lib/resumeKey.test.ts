// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

import { beforeEach, describe, expect, it } from 'vitest';
import { clearResumeKeys, loadResumeKey, saveResumeKey } from './resumeKey';

describe('resume key store', () => {
  beforeEach(() => {
    sessionStorage.clear();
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
});
