# Design

## Context

[codegraph-go](https://github.com/seanb4t/codegraph-go/blob/main/mise.toml) locks tools but still includes Task. Its [hook](https://github.com/seanb4t/codegraph-go/blob/main/hk.pkl) scopes strict validation to staged OpenSpec changes. Engram's default branch still uses Go Task at review time. The local mu-portal project shows native mise tasks and read-only hk steps. Use those patterns with HoloMUSH's Go and web constraints.

## Goals / Non-Goals

**Goals:**

Start from a trusted clone with mise. Make the tools used by each job reproducible. Keep commits fast and failures actionable.

**Non-Goals:**

Do not change global Git hooks, developer shell files, GitHub rulesets or the Go minor version as part of setup.

## Decisions

Use `mise.toml` for exact tool pins and commit the locks that mise generates for supported developer and CI platforms. Test macOS arm64 and Linux x64 first. Distinguish host tools from release targets. Use `GOTOOLCHAIN=local` and align Go with `go.mod`. Keep the compatibility cap in `.github/renovate.json` until the custom linter and Unicode tests support an upgrade. Resolve the independent Vuln failure with a tested patch where available. Do not suppress it.

| Current sources | Action |
| --- | --- |
| `.github/actions/install-formatters/action.yml` and `ci.yaml:70` | Seed rumdl, dprint and Buf from CI. Keep integrity checks. Use the same Buf for lint, generation, build, E2E, publishing and release. |
| `web/package.json:53`, `ci.yaml:284` and `release.yaml:155` request different pnpm versions | Use the web package declaration and frozen lock. Select Node once. Keep Bun aligned with `site/.bun-version`. Record actual versions before and after Corepack resolution. |
| `install-task`, `install-cog` and `install-formatters` | Replace all three composites with a single pinned mise setup for trusted tool selections. Remove each after its last caller switches. Install Task from a pinned binary temporarily. [Nightly](https://github.com/holomush/holomush/actions/runs/48391852228) failed twice while compiling Task before the suites could start. |
| `go.tool.mod`, `go.tool-lint.mod`, `.custom-gcl.yml` and `.licenserc.yaml` | Move standalone CLIs to mise. Keep Go module tooling only where compiled plugins or analyzer dependencies require it. Preserve the license policy. |
| Renovate, tool locks and hk imports | Make each pin discoverable. Group inseparable updates. Require matching hk Pkl imports, matching runtime declarations and regenerated locks. Inspect a dry run before relying on automation. |

Use the supported [repository hook installer](https://hk.jdx.dev/getting_started.html). Configure staged formatting in check mode, relevant lint and strict OpenSpec validation. Use one project subject policy for hk and PR titles. Keep Cog for the existing release path until the Changie cutover. Conventional titles will no longer decide the release version. Keep fixes explicit so the hook cannot stage unrelated changes. Avoid a second full pre-push run. The existing PR gate remains mandatory.

`commit-lint.yaml:11` omits title edits. Add edited events and retain the required name. Evaluate the title as data with trusted policy. Give untrusted PR jobs read permissions and disable persisted checkout credentials where unused. Do not load a PR's mise settings in a privileged job.

## Risks / Trade-offs

- Runner caches can mask a missing tool. Run a cold setup, repeat warm and compare outputs to a host with conflicting defaults.
- Linked worktrees share Git state. Reinstall in a disposable second worktree and exercise both without changing global hooks. Stop on an existing unrelated hook.
- Switch one class of jobs at a time. Revert the consuming change and its pins together if a supported host fails.
