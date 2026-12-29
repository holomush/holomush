// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

/**
 * The resume key of an event stream names its durable event consumer in core.
 * A stream that presents its key again, after a reload or a reconnect, resumes
 * after its last acknowledged event. The key lives in sessionStorage, so a new
 * tab has its own, and it ends with the tab. A duplicated tab copies the key,
 * and core then gives it a new one. A storage error loses only the resume:
 * the stream then starts as a new connection.
 */

/** The part of the client that owns a stream. Each one has its own key. */
export type ResumeSurface = 'terminal' | 'workspace';

const PREFIX = 'holomush-resume:';

function storageKey(sessionId: string, surface: ResumeSurface): string {
  return `${PREFIX}${sessionId}:${surface}`;
}

/** Returns the stored key, or an empty string when the surface has none. */
export function loadResumeKey(sessionId: string, surface: ResumeSurface): string {
  try {
    return sessionStorage.getItem(storageKey(sessionId, surface)) ?? '';
  } catch {
    return '';
  }
}

/** Stores the key that the server reported as the one in effect. */
export function saveResumeKey(sessionId: string, surface: ResumeSurface, key: string): void {
  if (!key) return;
  try {
    sessionStorage.setItem(storageKey(sessionId, surface), key);
  } catch {
    // The stream goes on without a stored key.
  }
}

/** Removes the stored resume keys of one session, or of each session when none is given. */
export function clearResumeKeys(sessionId?: string): void {
  if (sessionId === '') return;
  const prefix = sessionId === undefined ? PREFIX : `${PREFIX}${sessionId}:`;
  try {
    const keys: string[] = [];
    for (let i = 0; i < sessionStorage.length; i++) {
      const key = sessionStorage.key(i);
      if (key?.startsWith(prefix)) keys.push(key);
    }
    for (const key of keys) sessionStorage.removeItem(key);
  } catch {
    // The keys stay until the tab closes.
  }
}
