# Proposal

## Why

A clean checkout can fail locally with a different Go or formatter version. CI also installs different tools for the same build steps.

## What Changes

- Pin shared tools with mise, commit its generated locks and use them in CI. Keep Go Task temporarily so setup can land on its own.
- Install repository hooks through hk for staged formatting and lint, OpenSpec validation and conventional commit messages.
- Use the same title policy in CI, including title edits. Keep full builds out of commit hooks.

## Capabilities

### New Capabilities

- `developer-toolchain` covers reproducible setup and local Git hooks.

### Modified Capabilities

## Impact

Addresses [#5063](https://github.com/holomush/holomush/issues/5063), the pinning part of [#4677](https://github.com/holomush/holomush/issues/4677), [#4739](https://github.com/holomush/holomush/issues/4739) and the hook goal of [#5146](https://github.com/holomush/holomush/issues/5146). Use hk in place of that issue's proposed hook manager. In a trusted disposable clone, run `mise install && mise exec -- hk install --mise && mise exec -- hk check && mise exec -- task pr-prep` and exercise the commit cases in the design.
