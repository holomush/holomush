---
title: Run the pre-push checks
---

Install [mise](https://mise.jdx.dev/) and Docker. The project scripts need bash 4.1 or later as the first `bash` on `PATH`. The system bash of macOS is 3.2, so install a current one there. Review the tool and task definitions before you trust a checkout.
From the repository root, run these commands.

```bash
mise trust
mise install --locked
mise run setup
mise run pr-prep
```

Setup installs hk for this repository. The pre-commit hook validates staged files. It runs strict OpenSpec validation when you change a spec or proposal. The commit message and PR title must use a conventional subject, such as `deps: update the HTTP client`. The hooks leave fixes to you. Run `mise run fmt` and review the diff before you stage it.

## Lanes

`mise run pr-prep` selects the documentation lane or the fast lane. It compares the worktree with the common ancestor of HEAD and `origin/main`. It includes untracked files. An empty diff or missing base selects the fast lane.

- `mise run pr-prep:docs` runs the documentation and formatting checks, including the invariant registry. The [path policy](https://github.com/holomush/holomush/tree/main/scripts/paths) defines eligible changes.
- `mise run check` always runs the fast lane. It checks generated files, formatting, licenses, Go and web code, scripts, plugins and the server build. Some unit tests start a PostgreSQL container.
- `mise run pr-prep:full` adds integration and browser tests. Set `HOLOMUSH_PR_PREP_FORCE_FULL=1` to force this lane. Only one full run per user can hold the lock at a time.

Run `mise run pr-prep` before a push. Integration and E2E are required CI checks. Run the full lane locally when you need to reproduce them.

## Reading the result

Each run prints the path to its result file. Read `status`, `lane`, `exit` and `finished_at` there. A zero exit and `status=pass` record success. If `status=contention`, wait for the other full run to finish. If `status=fail`, inspect the failing command. A missing or empty result is incomplete.

Do not delete the lock file. If a child process still holds the lock, a replacement file can let two full runs use the same Docker project.

## Command migration

Use `mise tasks` to list the commands. Replace `task NAME -- ARGS` with `mise run NAME -- ARGS`. Filters and package names stay separate arguments.

```bash
mise run test -- -run TestCapability ./internal/command/
mise run test:int:focus -- -ginkgo.focus="plugin lifecycle"
BENCH_COUNT=5 mise run test:bench
RACE=-race mise run test:int
mise run workspace:new -- example
```

Set benchmark, fuzz and race options in the environment. Use `mise run generated:check` to check all committed generators together. The release PR replaces the manual cut command. See [release preparation](/contributing/how-to/releases/).
