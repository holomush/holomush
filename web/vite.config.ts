import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vitest/config';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			adapter: adapter({
				pages: 'build',
				assets: 'build',
				fallback: 'index.html'
			}),
			// SvelteKit 3 polls for a new deployment once per hour by default. No app
			// code reads `updated`, so the timer is off. SvelteKit still checks on tab
			// focus and after a failed navigation.
			version: { pollInterval: 0 },
			// Content-Security-Policy for the prerendered SPA.
			//
			// adapter-static emits frozen HTML at build time, so a per-request nonce
			// is impossible — that leaves hashes. In `hash` mode SvelteKit computes the
			// sha256 of its own inline hydration bootstrap <script> during prerender and
			// injects a <meta http-equiv="content-security-policy"> tag carrying those
			// hashes. This meta tag is the authoritative script-src/style-src/connect-src
			// policy for the document.
			//
			// Header-only directives (frame-ancestors, base-uri, object-src) stay on the
			// Go SecurityHeadersMiddleware — browsers ignore frame-ancestors in a <meta>
			// tag, so it can only be enforced via the response header. The Go header is
			// deliberately split to NOT set default-src/script-src; otherwise both
			// policies would enforce and the header's same-origin script-src would block
			// the hashed inline bootstrap (two CSPs intersect — a script must satisfy
			// every active policy). See internal/web/security_headers.go.
			csp: {
				mode: 'hash',
				directives: {
					'default-src': ['self'],
					'script-src': ['self'],
					'style-src': ['self', 'unsafe-inline'],
					'img-src': ['self', 'data:'],
					'connect-src': ['self', 'ws:', 'wss:']
				}
			}
		})
	],
	test: {
		globals: false,
		// Shared across both projects (inherited via `extends: true`).
		environment: 'jsdom',
		setupFiles: ['./src/test-setup.ts'],
		// Two projects: server-side logic tests (`*.test.ts`) run as before,
		// while Svelte component tests (`*.svelte.test.ts`) resolve the
		// `browser` entry points so `mount` works under jsdom (per the Svelte
		// testing docs).
		projects: [
			{
				extends: true,
				test: {
					name: 'server',
					include: ['src/**/*.test.ts'],
					exclude: ['src/**/*.svelte.test.ts']
				}
			},
			{
				extends: true,
				resolve: { conditions: ['browser'] },
				test: {
					name: 'client',
					include: ['src/**/*.svelte.test.ts'],
					// Both entries are required: a project-level `setupFiles` REPLACES
					// the inherited one rather than appending to it, so dropping the
					// shared file here would silently un-polyfill localStorage.
					// The client-only addition drains bits-ui's deferred body-scroll-lock
					// cleanup, which otherwise outlives the jsdom environment and fails
					// the run with an unhandled `document is not defined`.
					setupFiles: ['./src/test-setup.ts', './src/test-setup.client.ts']
				}
			}
		]
	}
});
