// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

import type { HandleClientError } from '@sveltejs/kit/hooks';
import { captureException } from '#lib/sentry.ts';

// SvelteKit catches component errors in an error boundary, so they do not reach
// the global handlers that the Sentry SDK installs. Report them from here.
// This hook also replaces the default one, which writes the error to the console.
export const handleError: HandleClientError = ({ kind, error }) => {
  if (kind !== 'unknown') return;
  console.error(error);
  captureException(error);
};
