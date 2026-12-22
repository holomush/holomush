---
title: "Verifying HoloMUSH Releases"
sidebar:
  order: 3
---

Fetch tags in a trusted checkout. Install the GitHub CLI and Docker Buildx. Authenticate to GitHub with read access to the repository, attestations and images. Run `mise install --locked` and replace `vX.Y.Z` with the published tag.

```bash
git fetch origin --tags
mise run release:verify -- vX.Y.Z
```

The command authenticates the checksum file against the release workflow and the exact tag. It compares all four downloaded archives to those hashes. It verifies provenance for each archive and the signed Linux image index against the tag commit. The output includes the commit and immutable image digest.

The v0.13.0 workflow signed the checksums from the main branch. Its identity differs from the required tag identity, so this deployment gate rejects v0.13.0. Older releases can also lack attestations. If verification fails, stop. Do not treat missing evidence as a successful result.

## Sandbox deployment

Use the provider console to read the host public key with `cat /etc/ssh/ssh_host_ed25519_key.pub`. Set `SANDBOX_SSH_HOST_KEY` to the public key in the secret scopes used by bootstrap and the prod environment. On a new host, rerun bootstrap after you record the key. If a key changes, stop and confirm the replacement in the console before you rotate the secret.

After approval, run `mise run release:deploy -- vX.Y.Z`. The workflow verifies the release before SSH. It snapshots PostgreSQL, checks out the verified commit, migrates, and checks both services against the same digest before it probes readiness. A failed snapshot stops deployment.

For rollback, confirm that the previous verified release supports the current schema. If it does, dispatch its tag. Otherwise follow the [sandbox restore procedure](/operating/how-to/sandbox/sandbox-restore/) before you restart the old release.
