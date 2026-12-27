# developer-toolchain Specification

## Purpose

Give contributors and CI the same build tools and catch common mistakes before a commit.

## Requirements

### Requirement: Project versions take precedence

A trusted checkout MUST select the same pinned versions of shared tools locally and on CI. A missing or conflicting pin MUST fail setup or validation before a build can use an arbitrary global version.

#### Scenario: A contributor has newer defaults

- **WHEN** a developer sets up the project on a machine with newer Go, Buf and formatters
- **THEN** the build and lint commands use the same versions as CI without a manual override

#### Scenario: A required version changes independently

- **WHEN** a required runtime version conflicts with the project's locked toolchain
- **THEN** setup or validation identifies the conflict and fails

### Requirement: Hooks preserve the index and working tree

Repository hook setup MUST work in a linked worktree and on repeated installation. Pre-commit validation MUST check the staged change, include strict OpenSpec validation for staged OpenSpec changes and leave staged and unstaged content intact. It MUST NOT invoke the full build or integration suite.

#### Scenario: Only part of a file is staged

- **WHEN** staged content fails formatting but an unstaged edit fixes it
- **THEN** the hook rejects the commit and preserves both versions

#### Scenario: An unrelated change is staged

- **WHEN** the staged change does not touch OpenSpec
- **THEN** the pre-commit hook skips OpenSpec validation

### Requirement: Commit and title policy agree

The commit message hook and CI MUST enforce the repository's conventional subject policy. CI MUST evaluate the current pull request title even after a title-only edit.

#### Scenario: A title changes after a successful run

- **WHEN** an author changes a passing title to an invalid one without pushing a commit
- **THEN** the required title check runs again and fails
