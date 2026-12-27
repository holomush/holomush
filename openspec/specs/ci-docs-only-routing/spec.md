# ci-docs-only-routing Specification

## Purpose

The docs-only path set decides which diffs skip full CI and run the docs stand-in workflow, and every copy of it stays identical.

## Requirements

### Requirement: OpenSpec artifacts are docs-only

The docs-only path set MUST include `openspec/**/*.yaml` and `**/*.md`. Other OpenSpec file types MUST trigger full CI. On a pull request to main or a push to main, CI MUST choose the docs lane only for a complete, nonempty diff of docs-only paths. Every other diff MUST select full CI. Each required CI result MUST come from exactly one lane.

#### Scenario: OpenSpec-only change skips full CI

- **WHEN** a pull request changes only Markdown and YAML under `openspec/`
- **THEN** the docs lane reports the required results without running the full build

#### Scenario: Non-docs file under openspec runs full CI

- **WHEN** a pull request changes only `openspec/x_test.go`
- **THEN** full CI runs

#### Scenario: Mixed change runs full CI

- **WHEN** a pull request changes an OpenSpec document and a Go file
- **THEN** only full CI reports the required results and a failing test produces a failed result

#### Scenario: Comparison is incomplete

- **WHEN** the comparison base is missing or the changed file list is incomplete
- **THEN** CI selects full validation or reports a failed routing decision without successful stand-ins

### Requirement: Archived planning paths stay docs-only

The docs-only path set MUST keep `.planning/**` while `.planning/` exists in the repository.

#### Scenario: Archive edit skips full CI

- **WHEN** a pull request changes only a file under `.planning/`
- **THEN** the full CI workflow does not run

### Requirement: Every copy of the docs-only path set is identical

Local validation, CI and the issue gate MUST read the same canonical docs path set for the revision they evaluate. `mise run lint:docs-paths-sync` MUST fail on an absent, empty or inconsistent machine-readable policy. The pull request template and contributor guide MUST refer to the canonical source.

#### Scenario: Drift fails the sync lint

- **WHEN** a consumer uses an independent path list that omits `openspec/**/*.yaml`
- **THEN** `mise run lint:docs-paths-sync` fails
