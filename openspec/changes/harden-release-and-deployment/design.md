# Design

## Context

HoloMUSH uses a manual dispatch, a local Cog tag and a GitHub Release that creates the remote tag. The earlier release PR failed to trigger CI reliably. The existing GitHub App can authenticate release automation, subject to its installation permissions and tag rules. [codegraph-go](https://github.com/seanb4t/codegraph-go/blob/main/.changie.yaml) uses a reviewed release PR followed by a tag and a separate publication workflow.

The published [v0.13.0 release](https://github.com/holomush/holomush/releases/tag/v0.13.0) has four archives, two software bills of materials per archive, a checksum file and its Sigstore bundle. The configuration also declares two source inventories, but neither appears among those assets. `Taskfile.yaml:1454` builds a single target. The web step lives only in the workflow and the plugin build lives in a GoReleaser hook.

## Goals / Non-Goals

**Goals:**

Give contributors one place to describe a change and maintainers one release approval. Use one preparation path for snapshots and releases. Keep the existing published formats and tie every verification step to a revision or digest.

**Non-Goals:**

Do not automate milestone closure, change hosting providers, backfill every historical release, publish a test tag or perform a trial deployment. Keep the existing GitHub App and independent deployment approval. If that App cannot take the permissions the release needs, register its replacement from the committed manifest `.github/release-app.manifest.json`. Never configure a release App by hand in the settings form, so that its permissions stay under review.

## Decisions

Pin Changie through mise and Renovate. Use `changie init` to establish its files and `changie new` to author fragments. Provide a short mise entry point. Each fragment describes one observable change and any action readers need to take. Keep PR references optional. Use collision-resistant filenames so parallel changes of the same kind survive.

| Fragment kind | Automatic bump |
| --- | --- |
| Breaking | Minor before 1.0, major from 1.0 |
| Features | Minor |
| Fixes, Performance, Security, Dependencies | Patch |

Choose one primary kind per note. A breaking fix uses Breaking. Update the breaking rule at the explicit 1.0 transition. Keep undisclosed security details private. Routine dependency churn, tests, documentation and internal work need no fragment unless they change behavior.

1. Run read-only fragment validation in hk for staged fragments and in the existing PR lint path for the whole diff. Use trusted policy and treat PR data as input. For ambiguous code changes, require a fragment or an explicit, reviewable reason for no release impact. A reason cannot waive a user-visible change. Avoid a second permanent PR check.
2. At migration, confirm the latest published stable tag. Seed that version with Changie's own batch command and a pointer to the published history. At review time there were 53 commits between `v0.13.0` and `3fe08d0c`. Review the full gap at cutover for unreleased changes. Add only useful fragments. Compare `changie latest` with the published tag before enabling automation. The seed MUST NOT trigger a release.
3. On main updates, serialize regeneration of one App-owned branch from current main. If no fragments remain, skip batching and close any obsolete proposal. Otherwise use [Changie batch](https://changie.dev/cli/changie_batch/) with `auto` and `--allow-no-changes=false`, then `changie merge`. Commit the consumed fragments, version file and generated changelog together on the release branch. Only Changie writes the version files and changelog. Correct the source fragments and regenerate to change the output. Use deterministic formatting so a retry on another day yields the same content.
4. Open or refresh one PR with a conventional title via the App so [downstream workflows run](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow). Limit the issue exemption to the verified App, same-repository release branch and exact generated diff, including consumed fragment deletions. Keep ordinary issue rules for all other diffs. Require normal CI, up-to-date inputs and human approval of the final revision. Rebuild the candidate from the trusted base before tagging. Reject edits outside the expected batch.
5. After the squash merge, resolve the associated PR from the main push and validate its identity, approval and exact output against the merge parent. Tag the event commit with `changie latest` from that commit via the App. Never infer the release from a changelog path alone. If the tag exists at another commit, stop. If it matches, reuse it. Block another batch while a prior version awaits publication or verification.
6. Publish only on the matching version tag push. Validate the tag, release PR and commit before granting write access. Supply the reviewed version file with [GoReleaser's custom notes](https://changie.dev/integrations/goreleaser/) and keep normal tag validation. Use that file as input to the existing Starlight site build. Preserve existing articles and dotted version URLs. Expose new entries only after successful publication and verification. A failed site update can retry without republishing the release.

Remove `cog bump`, the manual release-cut wrapper, increment parsing, the GoReleaser commit-list filters and local-only tag creation. Retire the narrative skill, collector, publisher and redundant tests. Keep conventional subject validation in hk and PR CI, including `deps`. It has no influence on versions. Retain Cog only if the shared subject policy still needs its validator.

Record a successor decision for `holomush-jfb9x`, `holomush-4mmzy` and `holomush-76rsl`. Replace the retrospective notes process in `holomush-avxk7` and `holomush-3rmph`. Update the release side of `holomush-dgsts` while preserving independent manual deployment and the site history in `holomush-qoxsv`.

| Surface at review | Finding and action |
| --- | --- |
| `release.yaml:11–63` and `cog.toml` | Replace release dispatch with the reviewed merge and tag flow. Grant the App only the permissions each step needs. Mint tokens late and keep untrusted code out of write jobs. |
| `release.yaml:150–207` and `.goreleaser.yaml:11–39` | Replace floating GoReleaser and Buf setup with the shared toolchain. One preparation step builds the real web assets and both Linux plugin sets. Preserve public telemetry inputs. Remove mutating module tidy from packaging. Fail on tracked input changes. |
| `.goreleaser.yaml:47–108` | Preserve the observed archive matrix and both inventory formats. Remove unused source declarations after confirming the release contract. Validate exact names and membership before accepting artifacts. |
| `.goreleaser.yaml:109–181` and `Dockerfile` | Retain the runtime user, per-architecture plugins, Lua files and versioned and latest image indexes. Evaluate [GoReleaser's multi-platform builder](https://goreleaser.com/customization/dockers_v2/) against those outputs. Switch only with equivalent labels, signing and manifest handling. A no-publish run alone cannot prove image publication. |
| `release.yaml:302–313,332–360,396–425` | The archive guard accepts a single file. Verification authenticates the checksum file but does not compare the downloaded archives. Restrict the signer to the release workflow and exact version tag ref. Compare downloaded bytes to authenticated hashes, verify provenance for each archive and the exact image index, and reject unexpected or missing platforms. |
| `deploy.yaml:31–77,163–188` and `compose.prod.yaml:55,105` | The task wrapper restricts tag syntax, but direct dispatch reaches SSH without that guard. Reject malformed tags and unpublished releases before credentials or backups. Require verified release evidence. Keep the prod environment, enable flag, serialized backup, migration, restart and health probes. Pin the selected digest through deployment and compare the running core and gateway to it. |
| `bootstrap-sandbox.yaml:53–80,607` and `deploy.yaml:37–48` | Keep bootstrap separate. Align doctl versions, validate dispatch inputs and preserve dry-run behavior. Both workflows learn host keys at connection time. Use a trusted host identity from provisioning and document rotation before enforcing it. Never weaken SSH verification. |

Use a credential-free snapshot that builds all archives, emits inventories and compares the result to the platform matrix. Exercise the runtime image separately with local builds for both platforms. A snapshot MUST NOT invoke remote publication, signing or deployment. Keep the read-only release verifier reusable after an authorized publish and before deploy.

## Risks / Trade-offs

- A tag can outlive a failed publish. Rerun the original workflow for that tag. Compare existing assets and digests before resuming. Stop on conflicts. Never retag, overwrite published assets or re-enable the old release path in parallel.
- Remote publication can succeed before the later verification job fails. Block deployment until evidence matches. Retry read-only verification of the same revision before considering another release.
- Old tags may lack evidence required by the new policy. Establish a verified rollback target before enabling the gate. Preserve the current deployment on any preflight failure.
- Roll out preparation, verification and dispatch controls separately. Use synthetic inputs and local artifacts during development. Record any live steps that still need an authorized release window.
