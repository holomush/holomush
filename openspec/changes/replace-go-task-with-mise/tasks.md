# Tasks

## 1. Define the smaller command set

- [ ] 1.1 Inventory the base Taskfile, including hidden callers, parameter forms and deferred cleanup. Record a keep, combine, private or retire decision for every entry. Reconcile the inventory against the parsed task list and time cold and warm gates.
- [ ] 1.2 Extend existing behavior cases before changing the runner. Show failure with Task absent for scoped test arguments, workspace output, path routing, gate results and stale generation. Keep failure fixtures local and use no live operational targets.
- [x] 1.3 Extract the three path sets. Reuse the matcher in local validation, CI and the base-only issue gate. Exercise docs, code, mixed, renamed, deleted, empty and truncated inputs, all CODEOWNERS locations and all three exit statuses. Replace copied prose lists with links to the policy.

## 2. Cut over local commands

- [x] 2.1 Implement the daily build, test, lint and format commands with shared dependencies. Run a selected real test, verbose output and filters containing spaces. Observe the selected case run. Confirm the analyzer module, race behavior and coverage outputs remain available.
- [x] 2.2 Share web, schema, grammar, plugin, proto and Lua prerequisites. Run with clean and warm inputs, then change one generated file and add one untracked stub. Force regeneration and demonstrate failure for each drift case.
- [x] 2.3 Compose docs, fast and full gates from common steps. Exercise forced full, failure, contention and interruption with the existing Bats cases. Compare result files, exits and cleanup. Count expensive steps in a trace and eliminate duplicate work for identical inputs.
- [ ] 2.4 Move local services, Docker, focused integration, E2E, benchmarks, soak, docs and maintenance commands. Exercise coverage conversion failure and cleanup. Run migrations only on disposable data and use a recording substitute for destructive operations.
- [x] 2.5 Move workspace creation, release preparation and deployment. Keep the current release workflow callable until the Changie cutover. Document direct access to the temporary notes tooling. Update agent hooks, filters, helper agents and active guidance. Create and reopen a disposable worktree, exercise invalid input and inspect recorded dispatch arguments without contacting external targets.

## 3. Cut over hosted automation

- [ ] 3.1 Replace the overlapping CI workflows with one routing decision. Exercise the PR and push matrix in the design, including a mixed diff with a failing test and a docs-only orphan. Compare actual required results with the main rules. Each name MUST occur once per applicable event.
- [ ] 3.2 Update Buf, scripts, site, benchmark, nightly and issue workflows as specified in the design. Retain publication and quarantine boundaries. Exercise each changed job's local command and use workflow lint plus a read-only permissions review.
- [x] 3.3 Update release CI and the GoReleaser hook. Remove Task, its module dependencies, test fixture, cached paths and temporary mise pin. Regenerate tool-owned files. Run the build, Bats and snapshot smoke path without a Task executable.
- [x] 3.4 Publish the command mapping in active contributor guidance and update the source of the agent symlink. Exercise the documented setup in a fresh clone. Review remaining Task references and leave archived material untouched.

## 4. Compare end-to-end results

- [x] 4.1 Run `mise run test`, `mise run pr-prep:docs` and the proposal commands. Compare coverage, outputs, timings and cold installs with the baseline. Record any live CI evidence still pending separately.
