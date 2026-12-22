<!-- SPDX-License-Identifier: Apache-2.0 -->
<!-- Copyright 2026 HoloMUSH Contributors -->

# Review release notes before tagging

**Date:** 2026-12-21
**Status:** Accepted
**Decision:** holomush-i5145
**Deciders:** HoloMUSH Contributors

## Context

The old release dispatch chose versions from commit subjects. A second process wrote the site article after publication. Readers and reviewers saw different accounts of the same release.

## Decision

Contributors write Changie fragments. An App opens one release PR from main. A human approves the final revision. The App tags the squash commit only if the complete tree matches a new batch. GoReleaser and the site read the same version file. The seed refers to v0.13.0 and cannot trigger publication.

This replaces the manual release dispatch, local tag creation and separate narrative process. Keep the Starlight history and the independent deployment approval.

## Consequences

App credentials and tag permissions are required. If verification fails, the next release waits. Conventional subjects remain a contribution rule. The [release guide](../../site/src/content/docs/contributing/how-to/releases.md) describes version selection and recovery.
