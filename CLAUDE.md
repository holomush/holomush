<!--
  ~ SPDX-License-Identifier: Apache-2.0
  ~ Copyright 2026 HoloMUSH Contributors
-->

# HoloMUSH Development Guide

Instructions for AI coding assistants that work on HoloMUSH.

> `AGENTS.md` is a relative symlink to this file. Always edit `CLAUDE.md`. `mise run lint:docs-symmetry` checks the symlink.

HoloMUSH is a MUSH platform: a Go core with an event-oriented architecture, two protocols (telnet and web), a plugin system (Lua and binary), PostgreSQL for all data, and a SvelteKit web client. The architecture map is [architecture.md](site/src/content/docs/contributing/explanation/architecture.md).

This file holds only the rules that apply in every session. A rule for one kind of file is in `.claude/rules/`. It loads when you touch a matching file. The contributing pages in `site/src/content/docs/contributing/` own the procedures.

## Rules for every session

| Requirement | Description |
| --- | --- |
| **MUST NOT** commit to `main` | `main` is protected. All work is on a feature branch and reaches `main` through a squash-merged pull request with green CI. |
| **MUST NOT** edit in the primary checkout | It is for reading only. Before the first edit, run `mise run workspace:new -- <name>` and `cd` to the path it prints. Guide: [sessions](site/src/content/docs/contributing/how-to/sessions.md). |
| **MUST** use `mise run` | For every build, test, lint and format command. Never run `go build`, `go test` or `golangci-lint` directly. `mise tasks ls` lists the tasks. |
| **MUST** run `mise run test` and `mise run lint` | Before you commit and before you claim that an implementation is complete. A `local-check` PASS counts. |
| **MUST** write the test first | Watch it fail, then implement. Use table-driven tests. |
| **MUST** have a plan before work starts | Multi-task work is an OpenSpec change. Specs and plans use RFC 2119 keywords. |
| **MUST** run `mise run pr-prep` before a push | Run it inline as one command, to completion, and read the result file it prints. Guide: [pr-prep](site/src/content/docs/contributing/how-to/pr-prep.md). |
| **MUST** review before a push | Run `/sb-agent-skills:suite-review` over the branch, even for a small change. Fix or answer every finding. |
| **MUST NOT** disable a lint or format rule | Without the explicit approval of the user. |
| **MUST** pass `-R holomush/holomush` to `gh` | From a worktree. |

## Commands

```bash
mise run lint      # lint
mise run fmt       # format (changes files: commit the result)
mise run test      # unit tests
mise run build     # build
mise run test -- -run TestName ./internal/command/   # one test
mise run test:int  # integration tests (needs Docker)
```

First setup: `mise trust`, `mise install --locked`, `mise run setup`. A user-visible change needs `mise run change`. Only Changie writes the version files and the changelog.

`mise run test` does not compile files with the `integration` build tag. After a refactor of shared types, run `mise run test:int`.

In the main session, dispatch the `local-check` agent for `mise run test`, `lint`, `build`, `test:int` and `test:cover`, and the `local-pr-prep` agent for pr-prep iteration. A hook enforces this. When you need the raw output, `# offload-exempt` overrides the hook. The final `mise run pr-prep` before a push still runs inline.

## Finding code

Use CodeGraph first for a question about Go code: `codegraph_explore` for where a symbol is and how it works, `codegraph_callers` and `codegraph_impact` for what a change breaks. Use `rg` for text and for files that are not Go. The full ladder is `.claude/rules/search-tools.md`.

## Workflow

Planning runs on OpenSpec (artifacts in `openspec/`). `openspec/config.yaml` holds the constraints and rules that every artifact follows. GitHub Issues track the work. A GitHub issue says what needs doing and why. An OpenSpec change says how a multi-task piece of work is built, and it names its issue.

| Stage | Action | Gate before the next stage |
| --- | --- | --- |
| 1 | explore (`/sb-agent-skills:explore`) | scope and open questions settled with the user |
| 2 | propose → `openspec/changes/<name>/`, then the plan review | `openspec validate <name> --strict` passes, and the user approves the plan |
| 3 | apply | each task's own verification passes, and the acceptance command passes on the branch |
| 4 | domain reviews, for a diff on their surfaces | `crypto-reviewer` and `abac-reviewer` return READY |
| 5 | `/sb-agent-skills:openspec-review <name> implementation`, then `/sb-agent-skills:suite-review` | every finding fixed or answered |
| 6 | `mise run pr-prep`, push, `gh pr create` | every review thread answered one by one |
| 7 | after the merge: acceptance command on `main`, then archive | delta specs merged into `openspec/specs/` |

Skip the loop for a small fix (a typo, a dependency bump, a bug in one file): issue, implementation, review, pull request.

### Pre-Push Review Gates

Two read-only adversarial agents run before the generic review. `crypto-reviewer` covers the event-payload crypto surface. `abac-reviewer` covers `internal/access/`. Each agent's description lists its exact surface, and a hook names the one to run before a push. A finding cites `path:line`, and the verdict is READY or NOT READY. Skip one only with a written reason in the pull request.

**Review comments.** Answer every thread from every reviewer, each in its own reply. A summary comment does not resolve a thread.

**Issues.** File discovered work with `gh issue create -R holomush/holomush`. An issue carries `bug` or `enhancement`, exactly one `priority::critical|high|medium|low` label, and topical labels. Milestones and project #1 of the holomush organization own release planning. When you change a `priority::*` label, set the same value in the Priority field of project #1. A `theme:*` label is only a grouping tag. Durable rationale goes into an ADR in `docs/adr/`.

**Invariants.** Named system invariants live in `docs/architecture/invariants.yaml`. A test binds one with a `// Verifies: INV-<SCOPE>-N` annotation. Never put that annotation on a test that does not assert the invariant. Read `.claude/rules/invariants.md` before you add or change one.

**Retired.** The GSD workflow, the beads tracker and `docs/roadmap.md` are retired. `.planning/` is a read-only archive. `docs/specs/`, `docs/superpowers/` and `docs/plans/` are historical: still true for what they describe, but new specs go to `openspec/changes/`.

## Where the rest is

| Topic | Home |
| --- | --- |
| Go conventions: RNG, ULIDs, errors, logging, license headers | `.claude/rules/go-conventions.md`, `logging.md`, `grpc-errors.md`, `license-headers.md` |
| Tests: coverage, naming, test support packages, Ginkgo | `.claude/rules/testing.md`, [integration-tests](site/src/content/docs/contributing/how-to/integration-tests.md) |
| Generated code and proto comments | `.claude/rules/generated-code.md`, `proto-doc-comments.md` |
| Database migrations | `.claude/rules/database-migrations.md` |
| Gateway boundary, plugin runtime symmetry, plugin manifests | `.claude/rules/gateway-boundary.md`, `plugin-runtime-symmetry.md`, `plugin-manifest.md` |
| Events and the event bus | `.claude/rules/event-conventions.md`, `event-interfaces.md` |
| Access control providers | `.claude/rules/abac-providers.md` |
| Terminology | `.claude/rules/terminology.md` |
| Finishing a session | `.claude/rules/landing-the-plane.md` |
| Briefing a sub-agent | `.claude/rules/subagent-briefing.md` |
| Web client | `web/CLAUDE.md` |
| Docs site and branding | `site/CLAUDE.md`, `.claude/rules/branding.md` |
| Pull requests | [pr-guide](site/src/content/docs/contributing/how-to/pr-guide.md) |
| Sandbox operations (`game.holomush.dev`) | [sandbox-operations](site/src/content/docs/operating/how-to/sandbox/sandbox-operations.md) |
| Settled web UI decisions | the `sketch-findings-holomush` skill |

## Finishing

Work is not complete until `git push` succeeds and a pull request is open. Rebase first: `git fetch origin && git rebase origin/main`, then run `mise run pr-prep` again, then push. Never use a CI skip directive. The checklist is `.claude/rules/landing-the-plane.md`.
