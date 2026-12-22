# Tasks

## 1. Establish the toolchain

- [ ] 1.1 Capture the effective Go, Buf, formatter, Node, pnpm, Bun, Python, uv, Cog and release tool versions on a clean machine and CI. Demonstrate the pin conflict before the fix. Record the compatibility constraints and the independent Vuln result.
- [ ] 1.2 Pin shared tools, including hk and OpenSpec, and set local Go selection. Generate locks with mise. Run installation twice on the target platforms. Locked inputs MUST stay clean and conflicting host defaults MUST lose.
- [x] 1.3 Align runtime declarations, package locks and Renovate groups. Run a Renovate dry run and exercise one deliberate mismatch. The project MUST reject the mismatch before a build and accept the restored versions.
- [ ] 1.4 Switch the CI jobs to a shared, SHA-pinned setup after consulting the current action documentation. Remove superseded installers. Exercise cold and warm jobs, including Buf generation, docs and nightly setup. Compare the versions with local output.

## 2. Install hooks in a clone and a linked worktree

- [x] 2.1 Demonstrate that an invalid staged change currently passes without hooks. Configure staged format and lint validation and scoped strict OpenSpec validation. Prove a partial-stage failure preserves both diffs and an unrelated change skips OpenSpec.
- [x] 2.2 Add the hk message hook and refresh the title check on edits. Preserve the project’s `deps` type and keep validation independent of the planned Changie version calculation. Use a valid project subject and an invalid subject in a disposable repository. Exercise the title event with both inputs and confirm the required name stays unchanged.
- [x] 2.3 Wire repository hook setup into local onboarding and worktree creation. Update contributor instructions. Install twice and commit in each disposable worktree. Confirm the correct tools run once and global Git configuration stays unchanged.

## 3. Exercise shared setup

- [ ] 3.1 Run the proposal command and `mise exec -- task test`. Compare a fresh checkout with the initial baseline and record remaining unrelated failures. Confirm the hook does not invoke full validation.
