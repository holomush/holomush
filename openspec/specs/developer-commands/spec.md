# developer-commands Specification

## Purpose

Provide a small set of discoverable project commands that work in a clean checkout and on CI.

## Requirements

### Requirement: One task runner

Contributors and automation MUST be able to build, test, format, lint, generate code, develop locally, manage worktrees, run migrations and prepare releases through mise without Go Task. Commands MUST preserve argument boundaries, failure status and documented outputs. Retired entry points MUST have a documented replacement or a reason for removal.

#### Scenario: A developer selects one package and test

- **WHEN** a developer passes a test filter and a package to `mise run test --`
- **THEN** the selected test runs in that package and its failure fails the command

#### Scenario: A worktree already exists

- **WHEN** workspace creation runs twice for the same valid name
- **THEN** each invocation prints only the same absolute path on standard output and preserves the existing branch

### Requirement: Each gate runs its work once

The default change gate MUST choose docs or fast validation. The full gate MUST include the fast checks plus integration and end-to-end tests. Shared prerequisites MUST run once per gate for equivalent inputs. The gate MUST report its lane and result, preserve full-run mutual exclusion and release resources on failure.

#### Scenario: Full validation is forced

- **WHEN** a contributor sets `HOLOMUSH_PR_PREP_FORCE_FULL=1` for a docs change
- **THEN** full validation runs and reports only the full result

#### Scenario: An end-to-end test fails

- **WHEN** a browser test fails after its containers start
- **THEN** the gate fails, records the failure and cleans up the resources it created

#### Scenario: Generated output drifts

- **WHEN** regeneration adds an untracked stub or changes a committed stub
- **THEN** fast and full validation each fail and identify the affected output
