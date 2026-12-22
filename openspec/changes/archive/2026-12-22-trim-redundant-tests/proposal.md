# Proposal

## Why

Several suites fail when a test moves or a contributor edits prose. These failures obscure regressions and make a change of task runner more expensive.

## What Changes

- Remove tests of test names, helpers, fixtures, third-party behavior and documentation wording throughout the repository.
- Keep tests for outcomes HoloMUSH controls. Delete duplicate scripts and tasks when their last useful caller goes away.
- Reconcile the invariant registry and contributor guidance with the surviving evidence.

## Capabilities

### New Capabilities

- `verification-scope` defines what belongs in the project test suite.

### Modified Capabilities

## Impact

Start here so the migration does not port obsolete tests. This covers Go, shell, Python, web and site suites, including hidden agent tooling. It contributes to [#5146](https://github.com/holomush/holomush/issues/5146). Run `task test && task test:bats && task web:test && task test:int` and compare failures and coverage with the base.
