# Design

## Context

On [main at 3fe08d0c](https://github.com/holomush/holomush/actions/runs/50947056746), Test and Integration Test each report one failure.
`TestToolingDoesNotMandateLocalIntE2E` searches for a phrase, then fails at `test/meta/tooling_no_mandatory_int_test.go:59` because `.claude/skills/openspec` points to a directory. Vuln fails independently.

## Goals / Non-Goals

**Goals:**

Remove work with no observable product or operator outcome. Reduce the cost of a change to a test name, tool or command. Keep useful tests in the suite nearest to the code they exercise.

**Non-Goals:**

Coverage thresholds, permission checks, generated artifacts and the public site remain in scope for validation. This change MUST NOT rewrite historical plans, introduce a test inventory service or gate on the number of deleted tests.

## Decisions

Review each assertion by asking which HoloMUSH defect would make it fail. Do this once in the change review. An automated ban on reading files would also catch valid tests of content loading.

| Evidence at the base revision | Disposition |
| --- | --- |
| `test/meta/tooling_no_mandatory_int_test.go:20`, `world_model_doc_claim_test.go:80`, `internal/access/spec_amendments_test.go:21` and `internal/eventbus/doc_consistency_test.go:42` | Delete the prose assertions. Review wording with the code. Do not patch the directory walker. |
| `test/meta/proto_doc_comments_test.go:213` reads itself for function names. Store, telemetry, history, scene and session suites also inspect named tests or citations. | Remove the self-inspection, coverage matrices, fixture counts and tests of helpers. Keep actual domain assertions and the project's proto lint rule. |
| `test/meta/ci_required_jobs_test.go:17` matches two job names in text. `pr_prep_fast_lane_test.go:30` and `codegen_stale_diff_gate_test.go:60` inspect command text. | Drop source matching. Exercise routing, failure propagation and generated drift at the command boundary. Use the live required results for rollout evidence. |
| `scripts/tests/cog-release.bats:29` and `:52` mix project release policy with parser examples. | Keep one disposable rehearsal for the current tag-only release until Changie replaces it. Then exercise the approved merge-to-tag behavior. Remove upstream syntax and default behavior cases. |
| `scripts/tests/docs-ia.bats:27` and `docs-quality.bats:28` pin a fixture size or wrap a prose audit. | Delete those obligations and unused scripts. Build the site once and run its link validation. |
| `web/src/lib/comm/seam-guard.test.ts` and `web/src/lib/stores/themeStore.test.ts` inspect source. | Prefer the existing rendered interaction that fails for the same defect. If it is missing, demonstrate a failure before removing the only coverage. |

Also inspect test-only packages, agent scripts, Python, plugins and frontend suites outside this sample. Keep behavior tests for emitted data, access decisions and migrations. Keep architecture rules that constrain production dependencies. Run each formatter or external linter once where it owns the rule.

The registry lists the old matrices as obligations, including `INV-SCENE-13` and `INV-SCENE-21`. Retire those citation obligations explicitly with their provenance. Retain historical IDs referenced by scanned specs. Update refs, ownership, binding evidence and the origin of any changed requirement together. Regenerate the rendered registry. A missing proof MUST remain pending. Keep the OpenSpec orphan rule as a structured ID constraint. Move any necessary registry validation out of test-only helpers into the existing registry tooling so tests do not inspect other tests.

## Risks / Trade-offs

- A mixed file may contain the only regression case. Split it before deletion and reproduce a genuine fault against the surviving case.
- Old guards may call one another. Remove unused callers, imports, fixture data and tasks in the same patch. Compare production coverage using the same inputs on both revisions.
- Delete in reversible groups by concern. If a group loses a real signal, restore that group and isolate the behavior first.
