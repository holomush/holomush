// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 HoloMUSH Contributors

import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';

vi.mock('$app/env', () => ({ browser: true }));
vi.mock('$app/env/public', () => ({
  PUBLIC_SENTRY_DSN: 'https://key@o1.ingest.sentry.io/1',
  PUBLIC_SENTRY_ENVIRONMENT: 'test',
  PUBLIC_SENTRY_RELEASE: 'test',
  PUBLIC_SENTRY_TRACES_SAMPLE_RATE: '1',
}));

import * as Sentry from '@sentry/svelte';
import { captureException, initSentry } from './sentry';

// The SDK is real and only the network is stubbed, so these tests read the
// envelopes that go to the relay. Under Node the SDK leaves the
// `ingest_settings` of logs out, so only events show the IP setting here.
describe('initSentry', () => {
  const sent: { url: string; body: string }[] = [];

  beforeAll(async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: unknown, init?: RequestInit) => {
        const body = init?.body;
        sent.push({
          url: String(url),
          body: typeof body === 'string' ? body : new TextDecoder().decode(body as Uint8Array),
        });
        return new Response('{}');
      }),
    );
    window.history.replaceState({}, '', '/scenes?watch=1&x-user=bob');
    await initSentry();
    captureException(new Error('boom-error'));
    console.warn('boom-warning');
    // The page load ends by itself after an idle second. End it now.
    Sentry.getActiveSpan()?.end();
    await Sentry.flush(2000);
  });

  afterAll(async () => {
    await Sentry.close();
    vi.unstubAllGlobals();
    window.history.replaceState({}, '', '/');
  });

  const envelopeWith = (text: string) => sent.find((e) => e.body.includes(text));

  it('sends every envelope to the relay with the DSN that the relay checks', () => {
    expect(sent.length).toBeGreaterThan(0);
    for (const { url, body } of sent) {
      expect(url).toContain('/api/sentry-relay');
      expect(JSON.parse(body.split('\n')[0]).dsn).toBe('https://key@o1.ingest.sentry.io/1');
    }
  });

  it.each(['boom-error', 'boom-warning', 'process.startup'])('reports %s', (text) => {
    expect(envelopeWith(text)).toBeDefined();
  });

  it('sends the page load as one transaction named by its path', () => {
    const transaction = envelopeWith('"type":"transaction"');
    expect(transaction?.body).toContain('process.startup');
    expect(transaction?.body).toContain('"transaction":"/scenes"');
    expect(envelopeWith('"type":"span"')).toBeUndefined();
  });

  it('filters an identifying query parameter and keeps the others', () => {
    const bodies = sent.map((e) => e.body).join('\n');
    expect(bodies).toContain('watch=1');
    expect(bodies).not.toContain('bob');
  });

  it('never asks Sentry to record the IP address of a player', () => {
    const bodies = sent.map((e) => e.body).join('\n');
    expect(bodies).toContain('"infer_ip":"never"');
    expect(bodies).not.toContain('"infer_ip":"auto"');
    expect(bodies).not.toContain('{{auto}}');
  });
});
