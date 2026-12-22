# Tasks

## 1. Remove checks that measure text or other tests

- [x] 1.1 Reproduce the Claude directory failure with `task test -- ./test/meta/` on the base. Record the failing case, production coverage and suite durations in the review. Remove the phrase scanner and run the package again. The directory error MUST disappear.
- [x] 1.2 Review the remaining Go, Bats, Python, web, plugin, agent and site suites by assertion. Identify each candidate's owner, failure and remaining coverage in the review. Inspect indirect helpers and source readers as well as filenames.
- [x] 1.3 Remove tests that require words in docs, old specs or agent guidance, plus unused scripts and fixtures. Run the affected packages and build the site. A prose edit MUST pass and a broken local link MUST fail the link step.
- [x] 1.4 Remove test-name lookups, citation matrices, helper tests and fixture counts. Reconcile ownership paths, references, bindings and origin specs in the same patch. Run `task invariants:render` and `task lint:invariants`. Exercise a temporary missing registry ID and make sure that the docs guard still fails.
- [x] 1.5 Remove tests of third-party defaults, including upstream Cog syntax examples. Run the surviving release scenario against the real project policy. A wrong tag or unexpected branch commit MUST fail it.

## 2. Keep one signal for each project behavior

- [x] 2.1 Replace checks for task and workflow text with existing command-level cases. Before removing unique coverage, show a failing case for the affected behavior, such as a stale generated file or a failed child process. Do not port command matching to TOML.
- [x] 2.2 Separate web source inspection from real rendering and interaction cases. Run `task web:test` and the affected browser cases. Demonstrate that a broken interaction still fails.
- [x] 2.3 Remove superseded task, lint and CI calls. Update the testing guide and agent rules with the ownership criterion. Exercise the remaining commands and inspect the diff for abandoned fixtures or references.

## 3. Compare outcomes

- [x] 3.1 Run each proposal command, the script and plugin Python suites, `task test:cover` and `task pr-prep`. Compare production coverage and durations with the base. Explain existing failures separately and investigate any new loss of behavior coverage.
