<!--
  ~ SPDX-License-Identifier: Apache-2.0
  ~ Copyright 2026 HoloMUSH Contributors
-->

# Pick a PR template

Most PRs need a typed template. Pick the one that matches your change:

| PR Type | When to use | Template link |
|---------|-------------|---------------|
| **Fix** | Correcting a bug, crash, or behavior that doesn't match documentation | [Use fix template](?expand=1&template=fix.md) |
| **Enhancement** | Improving an existing feature — better output, expanded edge cases, performance | [Use enhancement template](?expand=1&template=enhancement.md) |
| **Feature** | Adding something new — command, event type, plugin capability, RPC, or client surface | [Use feature template](?expand=1&template=feature.md) |
| **Chore** | Internal maintenance — refactoring, test quality, tech debt | [Use chore template](?expand=1&template=chore.md) |

If you are reading this in the PR body you opened, you are on the default template. Pick
one above, or read on if your change is exempt.

---

## Not sure which type applies?

- If it **corrects broken behavior** → Fix
- If it **improves existing behavior** without adding new commands, events, or concepts → Enhancement
- If it **adds something that doesn't exist today** → Feature
- If it **changes no user-facing behavior at all** (refactor, test quality, tech debt) → Chore
- If you are not sure → open a [Discussion](https://github.com/holomush/holomush/discussions) first

---

## Reminder: issues must be approved before PRs

The linked issue needs the matching label before you open the PR — `confirmed-bug` for a
fix, `approved-enhancement`, `approved-feature`, or `approved-chore`. A PR that arrives
without a linked, approved issue is closed without review.

The `Issue Gate` check enforces this on every non-draft PR. On a violation it applies the
`gate-violation` label, comments with the specific reason, and goes red — blocking merge.
It never closes the PR; closing stays a maintainer decision.

**No draft PRs.** Open a PR only when the code is complete, `mise run pr-prep` is green, and
the correct template is used.

---

## Exemptions

See the [path policy](https://github.com/holomush/holomush/blob/main/CONTRIBUTING.md#exempt-by-file-path).
For an exempt change, replace the template with a summary and the reason for the exemption.

Add a Changie fragment for a user-visible change. For an internal change to product code,
include `No release impact: <reason>` in the description.

### Cross-cutting PRs

For a PR where no typed template fits the *shape* of the change, add this line with a real
reason and use the closest template:

`<!-- pr-template-exempt: your reason here -->`

The marker explains a template mismatch only. It is informational, it does not waive the
issue-first gate, and a maintainer may reject the claim.

See [CONTRIBUTING.md](https://github.com/holomush/holomush/blob/main/CONTRIBUTING.md) for
the full process.
