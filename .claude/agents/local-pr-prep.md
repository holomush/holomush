---
name: local-pr-prep
description: |
  MUST be used for `mise run pr-prep` ITERATION/TRIAGE ("is pr-prep green yet?")
  instead of running it inline — returns the exit-code-first verdict plus the
  result-file status, never the multi-minute raw output. NOT the final gate:
  the parent MUST still run `mise run pr-prep` itself before the actual push
  (schema-regeneration side-effects a subagent cannot surface). Read-only.
model: sonnet
effort: low
permissionMode: plan
color: yellow
tools:
  - Bash
  - Read
  - Grep
  - Glob
---
Run `mise run pr-prep` for the default gate. Use `mise run pr-prep:full` for integration and browser tests.
The default gate needs Docker for session-store tests. Only the full lane holds the shared lock.

Report the exit status and read the result file whose path the command prints. Report the lane, status and first failing command.
If the status is `contention`, wait for the active full run. Do not delete the lock or infer status from log text.
The parent must run the final gate before pushing and inspect generated changes.
