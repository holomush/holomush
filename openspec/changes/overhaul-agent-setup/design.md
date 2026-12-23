# Design

## Context

See proposal.md for the motivation. Facts that shape the approach, checked on `main` at `da13d8b9`:

- `.claude/settings.json` wires 12 hook scripts. `scripts/tests/claude-hooks.bats` tests two of them (`enforce-task-runner`, `nudge-adr-capture`). Neither is retired here.
- Four agents (`abac-reviewer`, `crypto-reviewer`, `branch-readiness-check`, `adr-extractor`) list `mcp__probe__*` tools. That server is not connected in any session, so those entries grant nothing.
- `abac-reviewer`, `crypto-reviewer` and `branch-readiness-check` set `memory: project`, which makes Claude Code load `.claude/agent-memory/<agent>/MEMORY.md` into the agent.
- CodeGraph keeps its index in `.codegraph/`, which ignores its own content. `codegraph githooks install` writes sync hooks for checkout, commit and merge into the shared `.git/hooks`, so a new worktree gets an index at checkout and stays in step. They coexist with the hk hooks, which register through git config. This is a per-clone step.
- `mise run lint:docs-symmetry` requires `AGENTS.md` to stay a relative symlink to `CLAUDE.md`.
- The three in-flight changes record `schema: spec-driven` in their own `.openspec.yaml`, so a new default does not touch them.

## Goals / Non-Goals

**Goals:**

- A session that starts in this repository loads the instruction file and the three unscoped rules, under 18 KB in total, down from about 40 KB.
- Each hard constraint has one home, and a plan meets it through `openspec/config.yaml`.
- An agent reaches for CodeGraph first for a question about Go code.

**Non-Goals:**

- Enforcing CodeGraph use with a hook.
- Rewriting the path-scoped rule files beyond their search and tool references.
- Changing what the domain reviewers check.

## Decisions

### D1. Adopt the schema with the setup skill

Run `/sb-agent-skills:openspec-review-setup --with-context`. It sets the schema, the two guidance entries and the explore lifecycle actions, and records the one-test commands. Then add the project `context:` and `rules:` through the `openspec` skill, as rule `8nxadsa6kz` requires for tool-parsed files. Alternative: write `config.yaml` by hand from the mu-portal file. Rejected, because the setup skill owns the keys that the review skill reads.

### D2. What `openspec/config.yaml` holds

`context:` holds only what an agent cannot infer from the code, each as a pointer to its owner:

| Constraint | Owner the context points to |
| --- | --- |
| Gateway boundary (`internal/web`, `internal/telnet` never import `internal/core`) | `.claude/rules/gateway-boundary.md` |
| Plugin runtime symmetry | `.claude/rules/plugin-runtime-symmetry.md` |
| ABAC is default-deny. Two-layer command authorization | architecture explanation page |
| Invariants live in the registry and each names its check | `.claude/rules/invariants.md` |
| World state is canonical in PostgreSQL. Events are an audit log | ADR `holomush-i4784` |
| Terminology | `.claude/rules/terminology.md` |
| Tests cover owned behavior only | verification-scope spec |
| All build, test and lint commands go through `mise run` | `mise.toml`, `mise-tasks/` |
| One-test commands and library rows | written by the setup skill |

`rules:` per artifact:

- proposal: name the tracking issue. State what is not in the change. Give the acceptance command.
- specs: each scenario can be decided by a test on built behavior. A new or changed invariant names its registry entry.
- design: each rule states what enforces it. Each reshaped proto message or Go interface lists its callers from `codegraph callers` or `codegraph impact`, with the command shown. Each cited symbol was looked up in the current tree.
- tasks: each task names its `mise run` verification. A task that touches the crypto or ABAC surface names its domain review.

`operations:` guidance: when the diff touches the crypto surface, run `crypto-reviewer` before `openspec-review implementation`. When it touches `internal/access/`, run `abac-reviewer` first. The surface lists stay in the agent descriptions, which are their one home.

### D3. What stays in `CLAUDE.md`

Kept, in short form: the project in two sentences. Protected branch. Never edit in the primary checkout. `mise run` for everything and the final `pr-prep` inline; TDD and spec-first. The OpenSpec loop as one table. The review and domain gates in one paragraph. Issue tracking in one paragraph. Finding code (CodeGraph first). A pointer list to the rule files and the contributing pages.

Moved:

| Section today | New home |
| --- | --- |
| RNG, ULID, error handling, logging, method-value gotcha, license headers | new `.claude/rules/go-conventions.md`, `paths: ["**/*.go"]` (logging detail stays in `logging.md`) |
| Generated code table | new `.claude/rules/generated-code.md`, scoped to `api/proto/**`, `buf.gen*.yaml`, `web/buf.gen.yaml` |
| Database migrations | already in `.claude/rules/database-migrations.md`. Remove the copy |
| Testing table and harness | already in `.claude/rules/testing.md`. Remove the copy |
| Strategic themes, milestones, Priority sync | `tracking-audit` skill and the PR guide |
| Command list | `mise tasks ls` and the contributing pages. Keep five core commands |
| Session-start skill requirement | removed with the hook that enforced it |

Alternative: keep the file and only fix the stale names. Rejected: the duplication is the cost, and two copies of a rule drift (the `grpc-errors.md` history in the memory store shows it).

### D4. CodeGraph as the first search step

- `.claude/rules/search-tools.md` (unscoped) becomes the one statement of the ladder: CodeGraph (`codegraph_explore`, or `codegraph explore` in a shell) for where-is and how-does questions and for callers and blast radius. `rg` for text and for non-Go files. `sg` for code shapes. It keeps the "decide by exit code" section. It states the fallback: no `.codegraph/` directory means `rg`, and the fix is `codegraph init`.
- `.claude/rules/subagent-briefing.md` names the same ladder, since a sub-agent does not inherit it.
- The agents replace `mcp__probe__*` with `mcp__codegraph__codegraph_explore`, `_search`, `_node`, `_callers`, `_callees`, `_impact`, and their prompts say to trace callers with CodeGraph before reading files.
- The OpenSpec design rule in D2 makes CodeGraph output the evidence for caller lists.
- `sessions.md` documents the one-time `codegraph init` and `codegraph githooks install`.

Alternative: a PreToolUse hook that nudges on `rg` calls that look like symbol searches. Rejected: the retired probe nudge did exactly this and was noise. The other repositories carry no such hook. And the CodeGraph plugin already prints a session-start line where an index exists.

### D5. Hooks

| Hook | Decision | Reason |
| --- | --- | --- |
| `require-grepping-skill.sh` | retire | forces a `dev-flow` skill that no longer exists. The `rg-guard` hook of `sb-agent-skills` covers the failures |
| `nudge-probe-over-rg.sh` | retire | probe is gone |
| `remind-pre-action-review.sh` | retire | it matched on the words of a prompt, so it fired on unrelated messages, and it named retired reviewers |
| `domain-review-gate.sh` | add | the security review of this change found that the retired hook was the only automatic trigger for the two domain reviews. The new hook runs before `git push` and `gh pr create`, reads only the branch diff, and reminds without blocking. The owner chose it on 2026-12-22 |
| `session-reminder.sh` | retire | `sb-agent-skills:wrap` and `landing-the-plane.md` cover it |
| `enforce-task-runner.sh` | keep, fix its `dev-flow` wording | enforces the offload rule. Tested |
| `auto-format.sh`, `go-vet.sh`, `nudge-adr-capture.sh`, `post-push-cleanup-nudge.sh`, `warn-default-workspace.sh`, `worktree-create.sh`, `worktree-remove.sh` | keep | repo-specific, no plugin equivalent |

### D6. Agent memory

The owner approved four records on 2026-12-22, the review heuristics only. The engine facts and the phase notes stay in git history, because the code and the specs hold them. `abac-reviewer` wrote its reports under the deleted directory, so it now writes them to `~/.local/state/agent-suite/domain-reviews/holomush/abac-reviewer/`, outside the repository.

Read each file under `.claude/agent-memory/`. For each fact that is still true and has no home in the reviewer's master spec or the code, propose one memory record to the owner, tagged `abac-reviewer` or `crypto-reviewer`. Store after a yes, as the `engram:curating-memory` skill requires. Then remove `memory: project` from the three agents, give the two reviewers the read-only engram tools (`search_memory`, `get_memory`, `list_memory`) with an instruction to search their tag first, and delete the directory. Alternative: keep the files. Rejected: nothing prunes them, and 13.8 KB loads into every ABAC review.

### D7. `tracking-audit`

Port the skill from mu-portal to `.claude/skills/tracking-audit/`, adapted to this repository's rules: exactly one `priority::*` label per open issue, the label equal to project #1's Priority field, scheduled issues carry a milestone. It reports. It changes nothing without a yes.

## Risks / Trade-offs

- [A contributor without the `sb-agent-skills` plugin cannot resolve the schema] → the setup skill reports it. The PR guide names the plugin as a prerequisite. The in-flight changes are unaffected.
- [Retiring the review reminder hook lets a crypto or ABAC change reach a push with no domain review] → the agent descriptions still say MUST, the OpenSpec `operations` guidance names the gate, and `CLAUDE.md` keeps the gate paragraph. Small fixes outside OpenSpec rely on the description alone.
- [A rule moved out of `CLAUDE.md` no longer loads when a session touches no matching file] → that is the intent. The three always-on rules stay unscoped.
- [A clone without the CodeGraph sync hooks has a stale or missing index in a worktree] → the search rule states the fallback and the one-time fix.

## Migration Plan

One pull request. Rollback is a revert. The memory records stay, which is harmless. The removal of the domain-review hook can be reverted alone, since it is one script and one settings entry.
