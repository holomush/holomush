---
title: Prepare a release
---

## Write a note

When a change affects players, operators or plugin authors, run `mise run change`. Describe one observable effect and any action the reader must take. Commit the new fragment with the change. For a noninteractive example, run `mise run change -- -k Fixes -b "Closing a session now stops its event stream."`

| Kind | When to use it | Version change |
| --- | --- | --- |
| Breaking | An incompatible change, including an incompatible fix | Minor before 1.0, major after that |
| Features | A new capability | Minor |
| Fixes | A correction to existing behavior | Patch |
| Performance | A change in speed or resource use | Patch |
| Security | A disclosed security fix | Patch |
| Dependencies | An upgrade with a user-visible effect | Patch |

Routine dependency updates, tests and documentation need no note. Changes to deployment workflows, packaging and production images also need a note. For internal changes to product code or operations, explain `No release impact: <reason>` in the PR body. Reviewers must reject this exception if users need to know about the change.

Run `mise run release:preview`. Changie chooses the largest version change. Before the first stable release, change the Breaking rule to major and review the explicit 1.0 transition separately.

## Review and publish

The repository App needs Contents and Pull requests write access and permission to create release tags. Configure `RELEASE_APP_ID` and `RELEASE_APP_PRIVATE_KEY`. Set `RELEASE_APP_LOGIN` to its exact login including `[bot]` only after the seed matches the latest published tag and branch rules require current CI and human review.

Main updates and successful publications refresh one PR on `automation/release`. Correct mistakes in source fragments on main. The App regenerates the version file and changelog. Review the final revision, then squash merge it. The workflow compares the complete Git tree with a fresh Changie batch and tags only the approved commit. The tag triggers signing, publication and verification. Deployment needs separate approval.

## Register a replacement App

Keep the existing App while it can take the permissions above. If you must replace it, register the new App from `.github/release-app.manifest.json`. Do not fill in the settings form by hand. A test compares the manifest with the permissions that the Prepare release workflow requests, so a change to either one shows in review.

1. Write the registration form, then open the file in a browser where you are signed in as an organization owner:

   ```bash
   jq -r '@html "<form method=\"post\" action=\"https://github.com/organizations/holomush/settings/apps/new\"><input type=\"hidden\" name=\"manifest\" value=\"\(tojson)\"><button>Register</button></form>"' \
     .github/release-app.manifest.json > "$TMPDIR/register-release-app.html"
   ```

2. Select Register, then create the App. GitHub sends the browser to `http://127.0.0.1:8721/?code=...`. Nothing listens at that address. Copy the code from the address bar.
3. Exchange the code within one hour, and store the result as secrets without printing the key:

   ```bash
   gh api -X POST "app-manifests/$CODE/conversions" > "$TMPDIR/release-app.json"
   jq -r .id "$TMPDIR/release-app.json" | gh secret set RELEASE_APP_ID -R holomush/holomush
   jq -r .pem "$TMPDIR/release-app.json" | gh secret set RELEASE_APP_PRIVATE_KEY -R holomush/holomush
   jq -r '.slug + "[bot]"' "$TMPDIR/release-app.json"
   rm -f "$TMPDIR/release-app.json" "$TMPDIR/register-release-app.html"
   ```

4. Install the App on this repository only. Add it to the bypass list of the tag rule. Set `RELEASE_APP_LOGIN` to the login that step 3 printed, under the conditions above.

No App was registered from this manifest yet. Treat the first registration as a rehearsal and read the permissions that GitHub shows before you create the App.

## Rehearse and recover

Run `mise run release:check` and `mise run release:snapshot`. The snapshot builds the client, Linux plugins, four archives and two inventories per archive. It skips image publication and signing.

If a tag points to a different commit, stop and investigate. If the release already exists, rerun only failed attestation or verification jobs. Do not move a tag or publish a second copy. If publication stopped halfway, inspect the existing assets and image before recovery. A successful release run must exist before another batch. Use the Prepare release dispatch on main to resume after recovery.

See [release verification](/operating/how-to/deploy/verifying-releases/) for commands and sandbox safeguards.
