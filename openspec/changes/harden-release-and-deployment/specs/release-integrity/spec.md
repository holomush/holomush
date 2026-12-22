# Spec Delta

## Purpose

Turn reviewed change descriptions into versioned releases and tie deployment to a verified build.

## ADDED Requirements

### Requirement: Contributors describe release-worthy changes

A change to observable product behavior, compatibility, security or operations MUST carry a reviewed change fragment. Documentation, tests, CI, routine dependency updates and internal maintenance with no such impact MAY omit one. A mixed change MUST follow the rule for the behavior it affects.

#### Scenario: A feature includes documentation

- **WHEN** a PR changes a player command and updates its guide without a fragment
- **THEN** validation reports the missing fragment even though the PR includes documentation

#### Scenario: Maintenance has no release impact

- **WHEN** a PR only changes test helpers or updates a build dependency without an observable effect
- **THEN** the PR can pass without a fragment and creates no release work

### Requirement: One review determines the release

Unreleased fragments on main MUST produce at most one open release PR. Its version MUST use the highest applicable bump from the last published version. Features and pre-1.0 breaking changes require a minor bump. Breaking changes from 1.0 require a major bump. Fixes, performance, security and release-worthy dependencies require a patch. An empty set MUST NOT create a release.

#### Scenario: A feature follows a fix before approval

- **WHEN** a fix is pending and a feature merges before the release PR
- **THEN** the same PR updates to a minor bump with both notes and requires review of the updated contents

#### Scenario: A release proposal is stale

- **WHEN** the release PR omits a pending fragment or its generated output disagrees with the reviewed inputs
- **THEN** release validation fails and no tag is created

### Requirement: Only a merged release PR authorizes publication

Merging the approved release PR into protected main MUST tag that exact merge revision once. Ordinary merges, the initial history import and unrelated tags MUST NOT publish. The changelog, release body and site MUST use the same approved notes. Recovery MUST preserve the original tag and MUST NOT deploy.

#### Scenario: Main advances before tagging

- **WHEN** another change merges after the reviewed release and before the tag job runs
- **THEN** the tag still identifies the release merge, excluding the later commit

#### Scenario: A job retries

- **WHEN** a tag already identifies the correct release merge
- **THEN** the retry reuses the tag without duplicate publication
- **AND** a tag pointing elsewhere stops the release without moving the tag

### Requirement: Snapshot from a clean tree

A local snapshot MUST prepare the real web bundle and binary plugins from clean inputs, build the release archive matrix and produce checksums and software bills of materials without publishing, signing with production credentials or changing tracked inputs.

#### Scenario: No build output exists

- **WHEN** a contributor runs the snapshot in a clean checkout without release credentials
- **THEN** the output includes Linux and macOS archives for amd64 and arm64, checksums and both inventory formats for each archive
- **AND** no remote tag, image or release is created

### Requirement: Publication and verification identify the same revision

Publication MUST run only for a validated release tag and serialize releases. The build, notes and verification MUST identify that tag and revision. Verification MUST reject incomplete assets, mismatched hashes, unexpected signing identities and provenance for another revision or image digest.

#### Scenario: An archive is missing

- **WHEN** a release contains only three of the four required platform archives
- **THEN** verification fails even if every available archive has a valid checksum

#### Scenario: A tag changes after publication

- **WHEN** the version tag in the registry resolves to a different image index from the one attested
- **THEN** verification fails

### Requirement: Deployment requires an explicit verified release

Deployment MUST require its own manual dispatch, an enabled environment, a valid `vMAJOR.MINOR.PATCH` release and a verified image. Invalid input MUST stop before any remote mutation. Deployment MUST retain backup, migration and health checks.

#### Scenario: The tag is malformed or unpublished

- **WHEN** someone dispatches deployment directly with an invalid tag or a tag without a published release
- **THEN** the workflow stops before contacting the deployment host

#### Scenario: The gateway still runs the previous version

- **WHEN** the core starts with the selected release but the gateway still runs the old image
- **THEN** deployment reports failure
