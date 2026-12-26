<!--
  ~ SPDX-License-Identifier: Apache-2.0
  ~ Copyright 2026 HoloMUSH Contributors
-->

# Contributing to HoloMUSH

Thanks for your interest in contributing. HoloMUSH is open source (Apache-2.0) and takes
code, documentation, bug reports, and ideas.

One thing to know before you start: **work begins with an issue, not a pull request.**
Open an issue, wait for a maintainer to sign off, then write the code. It is a real
constraint and we hold everyone to it, including maintainers. It exists so nobody spends a
weekend on a change that was never going to land. A PR that shows up without an approved
issue gets closed, and that is a bad outcome for you, so please start with the issue. An
automated `Issue Gate` check gets there first: it labels such a PR `gate-violation`,
comments with the reason, and goes red so the PR cannot be merged. It never closes the PR
— that stays a maintainer decision.
Details in [The Issue-First Rule](#the-issue-first-rule--no-exceptions).

A caution about the backlog: nearly all of the 200+ open issues were filed by the
maintainer as working notes, so they assume a lot of context and are not curated for
newcomers. If you want to help and do not have something specific in mind, open a
[Discussion](https://github.com/holomush/holomush/discussions) and ask — that is a faster
route in than reading the issue list.

## Prerequisites

- [mise](https://mise.jdx.dev/) installs the pinned toolchain and runs project commands.
- bash 4.1 or later as the first `bash` on `PATH`. The system bash of macOS is 3.2, so
  install a current one there. `mise run setup` checks this.
- Docker — required. Some unit tests stand up a Postgres container, and the integration
  and E2E suites need the full stack. The Compose file provides PostgreSQL, so you do not
  need to install it separately.

## Types of contributions

HoloMUSH accepts four types of contributions. Each has a different process and a
different bar for acceptance. **Read this section before opening anything.**

Anything that is not one of the four — a question, a half-formed idea, a "would you be
open to…" — starts as a [Discussion](https://github.com/holomush/holomush/discussions).
Blank issues are disabled, so the five templates are the only way in.

### Fix (bug report)

A fix corrects something that is broken, crashes, produces wrong output, or behaves
contrary to documented behavior.

**Process:**

1. Open a [Bug Report issue](https://github.com/holomush/holomush/issues/new?template=bug_report.yml) — fill it out completely.
2. Wait for a maintainer to confirm it is a bug (label: `confirmed-bug`). For obvious, reproducible bugs this is typically fast.
3. Fix it. Write a test that fails without the fix and passes with it.
4. Open a PR using the [Fix PR template](.github/PULL_REQUEST_TEMPLATE/fix.md) — link the confirmed issue with `Fixes #NNN`.

**Why these get declined:** not reproducible, works-as-designed, duplicate of an existing issue.

---

### Enhancement

An enhancement improves an existing feature — better output, faster execution, cleaner
UX, expanded edge-case handling. It does **not** add new commands, event types, RPCs,
or concepts.

**The bar:** enhancements need a scoped written proposal approved by a maintainer before
any code is written. A PR for an enhancement is closed without review if the linked issue
does not carry the `approved-enhancement` label. The `Issue Gate` check marks such a PR
`gate-violation` and blocks merge with a red check before any human gets to it.

**Process:**

1. Open an [Enhancement issue](https://github.com/holomush/holomush/issues/new?template=enhancement.yml) with the full proposal. The template requires: the problem being solved, the concrete benefit, the scope of changes, and alternatives considered.
2. **Wait for maintainer approval.** A maintainer must label the issue `approved-enhancement` before you write a single line of code.
3. Write the code. Keep the scope exactly as approved. If scope creep occurs, comment on the issue and get re-approval before continuing.
4. Open a PR using the [Enhancement PR template](.github/PULL_REQUEST_TEMPLATE/enhancement.md) — link the approved issue with `Closes #NNN`.

**Why these get declined:** issue not labeled `approved-enhancement`, scope exceeds what was approved, no written proposal, duplicates existing behavior.

---

### Feature

A feature adds something new — a command, event type, plugin capability, RPC, or client
surface. Features have the highest bar because they add permanent maintenance burden.

**The bar:** features require a complete written specification approved by a maintainer
before any code is written. A PR for a feature is closed without review if the linked
issue does not carry the `approved-feature` label. Maintainers do not fill in an
incomplete spec; they close it. Both of those are human decisions, and the `Issue Gate`
check precedes both: it applies `gate-violation` and blocks merge with a red check. The
automation flags and blocks; only a maintainer closes.

**Process:**

1. **Discuss first** — check [Discussions](https://github.com/holomush/holomush/discussions) to see if the idea has been raised. If it was raised and declined, don't open a new issue.
2. Open a [Feature Request issue](https://github.com/holomush/holomush/issues/new?template=feature_request.yml) with the complete spec. The template requires: the problem being solved and for whom, what is being added, full scope of affected files and systems, user stories, acceptance criteria, breaking-change assessment, and maintenance burden.
3. **Wait for maintainer approval.** A maintainer must label the issue `approved-feature` before you write a single line of code. Approval is not guaranteed — many valid ideas are declined because they conflict with the project's architecture.
4. Write the code. Implement exactly the approved spec. Scope changes require re-approval.
5. Open a PR using the [Feature PR template](.github/PULL_REQUEST_TEMPLATE/feature.md) — link the approved issue with `Closes #NNN`.

**Why these get declined:** issue not labeled `approved-feature`, spec is incomplete, scope exceeds what was approved, maintenance burden too high.

---

### Chore / maintenance

Internal work that improves project health without changing user-facing behavior —
refactoring, test quality, tech debt, and the tooling around them.

**The bar:** lower than a feature or enhancement — a chore needs a triaged issue, not a
design review. But it still needs one, because "no user-facing change" is a claim a
maintainer should agree with before you invest the work.

**Already exempt?** Dependency-only updates confined to the listed dependency paths,
repo-config-only changes under `.github/**`, and documentation-only changes bypass the
issue-first gate entirely (see [Exempt by file path](#exempt-by-file-path)) — open those PRs
directly, with no chore intake. File a chore issue for them only if you want the work
tracked. Maintenance that touches product code — refactoring, test quality, tech debt — does
need intake, and so do `mise.toml` and `scripts/**` — except a **lockfile** under
`scripts/` matching the dependency-only shapes, which is exempt.

**Process:**

1. Open a [Chore issue](https://github.com/holomush/holomush/issues/new?template=chore.yml) describing the current state, proposed work, and what "done" means.
2. **Wait for maintainer triage.** A maintainer applies `approved-chore` once the scope is agreed.
3. Open a PR using the [Chore PR template](.github/PULL_REQUEST_TEMPLATE/chore.md) — link the approved issue with `Closes #NNN`.

If the work turns out to change user-facing behavior, it is not a chore — refile it as an
enhancement or a feature.

**Why these get declined:** issue not labeled `approved-chore`, the change alters user-facing behavior, scope exceeds what was triaged.

Documentation content problems use the
[Documentation Issue template](https://github.com/holomush/holomush/issues/new?template=docs_issue.yml).

---

## The Issue-First Rule — No Exceptions

> **No code before approval.**

- For **fixes**: open the issue, get `confirmed-bug`, then fix it.
- For **enhancements**: open the issue, get `approved-enhancement`, then code.
- For **features**: open the issue, get `approved-feature`, then code.
- For **chores**: open the issue, get `approved-chore`, then code.

PRs that arrive without a properly-labeled linked issue are closed. The `Issue Gate` check
gets there first: it applies the `gate-violation` label, comments with the specific reason,
and goes red so the PR cannot be merged — it never closes the PR itself. The point is to
keep you from spending a weekend on something that was never going to be merged, and to
keep maintainers from reviewing code for a change nobody agreed to.

This rule binds everyone, including maintainers and AI-agent-driven work.

### Exempt by file path

The [path lists](scripts/paths/) define documentation, dependency and repository exemptions.
The [matcher](scripts/gate.py) evaluates every changed path, including both sides of a rename.
Changes to a GitHub CODEOWNERS file always need an issue. Under `scripts/` only listed
lockfiles qualify. A release PR qualifies only when the repository App owns it and the
entire Git tree matches the batch regenerated from its base.

### Release notes

Run `mise run change` for each user-visible change. Stage the fragment with the code.
For an internal change to product code, explain `No release impact: <reason>` in the PR body.
See the [release guide](site/src/content/docs/contributing/how-to/releases.md) for examples.

### Labels used by the gate

| Label | Meaning |
| --- | --- |
| `needs-triage` | Filed, awaiting maintainer triage (applied automatically by the bug, chore, and docs templates) |
| `needs-review` | Proposal filed, awaiting maintainer review (applied automatically by the feature and enhancement templates) |
| `confirmed-bug` | Maintainer confirmed this is a real bug — a fix PR may be opened |
| `approved-feature` | Feature spec approved — implementation may begin |
| `approved-enhancement` | Enhancement proposal approved — implementation may begin |
| `approved-chore` | Chore triaged and accepted — implementation may begin |
| `gate-violation` | Applied by the `Issue Gate` check to a PR that is not path-exempt and has no linked, approved issue. The check also comments with the reason and goes red, blocking merge; it never closes the PR. Removed automatically once the PR is fixed |

Each issue template also applies a type label on filing: `bug`, `enhancement`,
`feature-request`, `type: chore`, or `documentation`.

## Your first pull request

HoloMUSH uses a standard GitHub fork-and-pull-request workflow. The only addition is the
issue-first step.

```bash
# 1. Open (or find) an issue and wait for the approval label — see above.

# 2. Fork the repo on GitHub, then clone YOUR fork
git clone https://github.com/<your-username>/holomush.git
cd holomush

# 3. Review the tool definitions, then install the tools and hooks.
mise trust
mise install --locked
mise run setup

# 4. Create a branch
git checkout -b fix/1234-exit-list-truncated

# 5. Make your change test-first, then run the local gate
mise run pr-prep        # lint, format, unit tests, build — the gate that matters

# 6. Push to your fork and open a pull request using a typed template
git push -u origin fix/1234-exit-list-truncated
```

All PRs target `main` and are squash-merged. CI runs the full suite — lint, unit,
integration, and E2E — on any PR that touches code. Documentation-only PRs skip it; a
stand-in job reports the required checks so they can still merge.

**No draft PRs.** Open a PR only when the code is complete, `mise run pr-prep` is green, and
the correct typed template is used.

**Never use `[ci skip]` / `[skip ci]`** in any commit on a branch with an open PR — it
suppresses the required status checks for that commit, leaving the PR blocked with nothing
visibly failing.

## What we expect

A few conventions keep the codebase coherent. Rather than restating them here
(where they'd drift), see the canonical docs:

- **[Pull Request Guide](https://holomush.dev/contributing/how-to/pr-guide/)** —
  review and merge process; conventional-commit titles.
- **[Coding standards](https://holomush.dev/contributing/reference/coding-standards/)** —
  style, error handling, test naming, and the coverage bar.
- **[Integration tests](https://holomush.dev/contributing/how-to/integration-tests/)** —
  how the Docker-backed integration suite works.
- **[System architecture](https://holomush.dev/contributing/explanation/architecture/)** —
  how the pieces fit together.
- **[Plugin guide](https://holomush.dev/extending/tutorials/plugin-guide/)** —
  writing Lua and binary plugins.

The `mise run pr-prep` gate covers most of this automatically before you open a PR.

Tests are written **before** the implementation. PR titles follow
[Conventional Commits](https://www.conventionalcommits.org/) (`type(scope): description`)
and are enforced by a required CI check.

## How we develop

HoloMUSH is developed heavily with AI coding agents, using native `git` worktrees for
per-session isolation. That is why you'll see a `CLAUDE.md`, a `.claude/` directory, and
agent-authored commits — they are part of the maintainer workflow, not requirements for
you. You need none of that tooling: standard `git`, GitHub Issues, and GitHub pull
requests are all you need.

The issue-first rule above, however, is not optional for anyone.

## Code of Conduct

This project adheres to a [Code of Conduct](CODE_OF_CONDUCT.md). By
participating, you are expected to uphold it.

## License

By contributing, you agree that your contributions will be licensed under the
[Apache 2.0 License](LICENSE).
