// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

import { defineEnvVars } from '@sveltejs/kit/env';

// A variable without a schema is required. Every variable here is optional, and
// its consumer handles `undefined`, so the schema passes the value through.
const optional = (value: string | undefined) => value;

export const variables = defineEnvVars({
  PUBLIC_OTEL_ENDPOINT: { public: true, schema: optional },
  PUBLIC_SENTRY_DSN: { public: true, schema: optional },
  PUBLIC_SENTRY_ENVIRONMENT: { public: true, schema: optional },
  PUBLIC_SENTRY_RELEASE: { public: true, schema: optional },
  PUBLIC_SENTRY_TRACES_SAMPLE_RATE: { public: true, schema: optional },
});
