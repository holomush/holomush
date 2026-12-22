---
name: pr-prep
description: Run the appropriate pr-prep lane (fast by default; full for int+e2e) and surface the first failure clearly
disable-model-invocation: true
---
Run `mise run pr-prep` for the default gate. Use `mise run pr-prep:full` for integration and browser tests.
The default gate needs Docker for session-store tests. Only the full lane holds the shared lock.

Report the exit status and read the result file whose path the command prints. Report the lane, status and first failing command.
If the status is `contention`, wait for the active full run. Do not delete the lock or infer status from log text.
The parent must run the final gate before pushing and inspect generated changes.
