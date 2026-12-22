# Tasks

## 1. Introduce reviewed change fragments

- [x] 1.1 Record the successor release decision and document the six kinds, impact exceptions, first stable release transition and separate deployment approval. Reconcile the earlier decisions named in the design and walk through a feature, a fix and a maintenance-only PR.
- [x] 1.2 Pin Changie through mise, generate its locks and initialize its configuration with the CLI. Set the bump rules and deterministic output. Demonstrate the project policy on a mixed batch and compare two independently generated candidates from identical inputs.
- [x] 1.3 Seed the latest published version through Changie with automation disabled. Review changes since that tag and add missing release-worthy fragments. Compare the baseline with the remote tag and exercise a seed-only merge locally. It MUST NOT publish.
- [x] 1.4 Add the contributor command, staged hk validation and PR fragment policy. First show a missing note passes undetected. Then exercise mixed docs and product changes, an invalid fragment, a justified internal change and a routine dependency update. Preserve the index and working tree.

## 2. Prepare a single release PR

- [ ] 2.1 Implement and document the local release preview and App-owned candidate generation. Exercise empty, mixed and concurrent inputs in a disposable repository. Empty input MUST produce no PR. A new feature MUST update the pending fix PR to a minor release without losing either note.
- [ ] 2.2 Integrate normal title, issue and CI checks. Prove the exact generated change qualifies, while a forged branch, unrelated file or missing approval does not. Confirm App permissions and identify any live event still awaiting verification.
- [x] 2.3 Rehearse the merge-to-tag operation against local refs before enabling it. Exercise a stale batch, later main commit, matching retry and conflicting tag. Only the reviewed squash commit can receive the tag. No live tag push is part of this task.

## 3. Rehearse packaging without publication

- [x] 3.1 Capture the published asset names and reproduce the old snapshot limitation in a clean checkout. Exercise an incomplete archive set before fixing the release acceptance logic. Record exactly which missing assets escaped detection.
- [x] 3.2 Share the web and plugin build with the release workflow and remove source mutations. Pin the packaging tools. Run `mise run release:check` and `mise run release:snapshot` without publishing credentials. Confirm all four archives, both inventories per archive, checksums, real UI and clean tracked inputs.
- [x] 3.3 Build both Linux image contexts locally. Inspect architecture, labels, runtime user and plugin paths. Consolidate Docker definitions only if the resulting outputs and signing subjects agree. Document the limits of local verification.

## 4. Control publication and verification

- [ ] 4.1 Switch publication to validated release tags and serialize runs. Turn off the old dispatch in the same cutover. Exercise unrelated tags, partial publication and retry with local substitutes. Confirm no second release or deployment occurs.
- [x] 4.2 Feed the approved version notes into GoReleaser and the site. Remove the old narrative pipeline, version parser, redundant Cog scenarios and release-cut wrapper. Build the site, resolve old and new release URLs and inspect a local release preview. Keep the conventional title check independent.
- [x] 4.3 Add a reusable release verifier. Prove that missing assets, changed bytes, the wrong signer, a different commit and a changed image digest each fail. Exercise a known complete matching set as a positive control.
- [x] 4.4 Update the release guide with snapshot, verification and recovery commands. Run the read-only steps against existing evidence. Distinguish missing historical evidence from a successful verification.

## 5. Protect deployment and bootstrap

- [x] 5.1 Validate tag, published release and verified digest before SSH. Exercise direct dispatch inputs using a recording substitute. Invalid, unpublished and unverified releases MUST leave the host untouched.
- [x] 5.2 Bind both services to the selected digest and retain snapshot, migration and readiness safeguards. Exercise an old gateway, failed backup and failed readiness probe with local substitutes. Confirm each blocks success.
- [ ] 5.3 Align doctl and host trust between bootstrap and deploy. Document provisioning, host rotation and rollback. Exercise dry-run and wrong-host cases without cloud writes or live access.
- [x] 5.4 Run `mise run lint:actions`, the proposal commands and the relevant project suites. Review release, deployment and bootstrap permissions. Record what remains unproven until an authorized live run.
