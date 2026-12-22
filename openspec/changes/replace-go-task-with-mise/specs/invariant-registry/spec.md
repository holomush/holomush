# Spec Delta

## MODIFIED Requirements

### Requirement: The guard runs on docs-only changes

The docs-only lane (`mise run pr-prep:docs`, which CI runs for docs-only changes) MUST run the orphan guard. A docs-only pull request that adds an orphan MUST fail.

#### Scenario: OpenSpec-only change with an orphan fails CI

- **WHEN** a pull request changes only Markdown under `openspec/changes/` and adds an orphan
- **THEN** the docs lane fails and identifies the unregistered id
