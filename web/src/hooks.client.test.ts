// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { HandleClientError } from '@sveltejs/kit/hooks';

const { captureException } = vi.hoisted(() => ({ captureException: vi.fn() }));
vi.mock('#lib/sentry.ts', () => ({ captureException }));

import { handleError } from './hooks.client';

const event = {} as Parameters<HandleClientError>[0]['event'];

describe('client handleError', () => {
  let consoleError: ReturnType<typeof vi.spyOn>;

  beforeEach(() => {
    consoleError = vi.spyOn(console, 'error').mockImplementation(() => undefined);
  });

  afterEach(() => {
    consoleError.mockRestore();
    captureException.mockReset();
  });

  it('logs and captures an unexpected error', () => {
    const error = new Error('render failed');
    handleError({ kind: 'unknown', error, event });
    expect(consoleError).toHaveBeenCalledWith(error);
    expect(captureException).toHaveBeenCalledWith(error);
  });

  it.each(['app', 'framework'] as const)('does not report an expected %s error', (kind) => {
    handleError({ kind, error: { status: 404, message: 'Not Found' }, event });
    expect(consoleError).not.toHaveBeenCalled();
    expect(captureException).not.toHaveBeenCalled();
  });
});
