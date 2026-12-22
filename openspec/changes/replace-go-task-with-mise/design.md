# Design

## Context

At `3fe08d0c`, `Taskfile.yaml` has 94 task entries. Its fast and full paths repeat schema, Lua, formatting and test work. Only fast explicitly runs the proto and web drift checks, and only full explicitly runs the grammar drift check. The integration command also runs ordinary Go tests under a different build tag.

The same commit has a [passing CI run](https://github.com/holomush/holomush/actions/runs/50947056634) and a [failing CI run](https://github.com/holomush/holomush/actions/runs/50947056746). The two [path filters](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#onpushpull_requestpull_request_targetpathspaths-ignore) overlap on mixed diffs. Concurrency cancellation cannot select the correct result.

## Goals / Non-Goals

**Goals:**

Expose the workflows contributors use. Share the smallest useful set of steps across local runs, hooks and CI. Reduce repeated builds and installs. Compare cold and warm timings, invocation counts and failure visibility on the same revision and runner class.

**Non-Goals:**

No compatibility runner, hand-written task translator or new CI service. Keep protection settings, manual deployments, production migrations and historical records unchanged.

## Decisions

Map every old entry to keep, combine, make private or retire. Record the mapping in the implementation review and publish only the useful command transitions. Use native mise tasks for simple commands and dependencies. Keep working helpers. Use tested Python under uv for new orchestration that needs state or cleanup. Order writes explicitly because [mise dependencies](https://mise.jdx.dev/tasks/task-configuration.html) can run concurrently.

| Command family | Target |
| --- | --- |
| Daily development | `mise tasks` replaces the default listing. Keep `dev`, `build`, `test`, `lint` and `fmt`. Fold verbose testing and one-off variants into flags where semantics agree. Keep `fmt` separate from read-only validation. |
| Local gates | `check` runs the fast gate unconditionally. `pr-prep` selects docs or fast. `pr-prep:full` adds integration and E2E to the shared graph. Hide the two inner run commands. Keep force-full, lock scope, one result path, lane, status, exit code and cleanup. |
| Generation and plugins | One regeneration pass covers schema, Lua and its editor stub, grammar, Go and web clients. Detect changed and untracked output. Share web install, generation and embed. Build host plugins for integration and Linux targets only for consumers that need them. |
| Tests | Keep focused runs, coverage profiles, race options, quarantine controls, benchmarks, fuzzing and browser arguments. Profile duplicate execution across Go tags before narrowing selection. Retain tagged builds and all unique cases. |
| Operations | Preserve setup, docs, workspace, migrations and manual deployment. Keep the current release path usable until Changie takes over. Avoid new wrappers for the retiring narrative scripts. Replace named Task variables with explicit arguments or environment variables. Remove a historical cutover only after confirming its operational retirement. Never execute it in a smoke test. |

Move the three path sets from `Taskfile.yaml:29,98,140` to a single data source read without executing project configuration. Reuse Git pathspec matching in `scripts/pr-gate-paths.sh`. Retire the duplicate regex compiler and multi-file comparison when the readers converge. Keep `lint:docs-paths-sync` as validation of the actual routing decisions with the canonical policy. Remove duplicated lists from prose.

Use one workflow on PRs to main and main pushes. Compare the merge base for PRs and the before and after commits for pushes. Include both sides of renames and deletions. Use a complete file list. Choose full on missing data, empty diffs or manual dispatch. Treat routing errors as failure or select full. A single job per protected name runs the applicable steps. A missing prerequisite MUST NOT yield passing stand-ins.

| Workflow at review | Decision |
| --- | --- |
| `ci.yaml` and `ci-docs-skip.yaml` | Retire the companion. Keep Lint, Test, Build, Integration Test, E2E Test and Vuln. Only docs changes get the short path with real docs lint and the orphan guard. Preserve coverage uploads, runner profiles and cache setup order. |
| `commit-lint.yaml` | Keep Conventional Commit (PR title) independent. Compare all seven names against the live main rules and actual check runs, including a title edit. |
| `issue-gate.yaml:123` | Keep trusted base checkout, no PR code execution, file count protection, all three CODEOWNERS exclusions and exit statuses 0, 10 and 1. Include previous names for renames. Never give an executable mise file an automatic dependency exemption. |
| `buf.yml` | Run lint and format once in Lint. Keep main-only registry publication after successful validation. Restrict credentials to publication and include relevant schema and generation inputs. |
| `scripts-tests.yaml:7` | Replace Taskfile path filters. Reuse Bats and Python runs, retain helper library discovery and build the site only when a surviving test needs it. |
| `nightly-soak.yml:83` | Supply Node, pnpm and Buf for the E2E dependency chain. Surface setup failures separately from allowed quarantine failures. Keep race and soak failures visible. |
| `benchmark-check.yml:49` | Keep manual dispatch. Migrate the nested benchmark script and its package, count and duration parameters. |
| `site.yml:7` | Cover tool and workflow inputs as well as site files. Run the frozen build and link validation once. Permit Pages publication only on main pushes. |

The other three workflows have separate release and deployment decisions. Replace their Task calls and GoReleaser's hook at this cutover. Update `.claude/hooks`, agent command filters, worktree setup, developer guidance, templates and the `CLAUDE.md` source behind the symlink together.

## Risks / Trade-offs

- Hidden dependencies can survive a text search. Run from a fresh checkout without Task. Include Bats, agent hook tests and a clean snapshot smoke run.
- Caches can hide stale generation. Force regeneration for drift validation. Compare cold and warm results after changing a generator pin.
- Switch callers together after parity. If routing fails, revert the cutover as one unit. Do not waive required jobs.
