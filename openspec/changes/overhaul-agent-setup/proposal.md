# Proposal

Tracks holomush/holomush#5205. Follows #5204, which restored path scoping of the rule files.

## Why

The agent setup grew over four retired workflows (beads, GSD, go-task, probe). `CLAUDE.md` is 28.7 KB and loads in every session, the rules and agents name tools that no longer exist, and the hard constraints of the project reach an OpenSpec plan only through that instruction file. CodeGraph indexes the repository, but nothing in the repository tells an agent to use it.

## What Changes

- Adopt the `spec-driven-reviewed` OpenSpec schema (explore, proposal, clarify, specs, design, tasks, review) and fill `openspec/config.yaml` with the constraints an agent cannot infer from the code, per-artifact rules, and the crypto and ABAC review gates.
- Cut `CLAUDE.md` to at most 8 KB: the rules that hold in every session, plus pointers. Rules that apply to one kind of file move to path-scoped files under `.claude/rules/`. Rules that the contributing docs already own are removed from the instruction file.
- Make CodeGraph the first step of the search ladder: in `.claude/rules/search-tools.md`, in the sub-agent briefing rule, in the tool lists of the reviewer agents, and in the OpenSpec rules for design and tasks (a caller list or a blast radius comes from CodeGraph, not from memory).
- Remove every live reference to the `dev-flow` plugin, the probe MCP server and `superpowers:handoff-prompt`. Their replacements are `sb-agent-skills`, CodeGraph and `sb-agent-skills:wrap`.
- Retire four hooks that plugins now cover: `require-grepping-skill.sh`, `nudge-probe-over-rg.sh`, `remind-pre-action-review.sh`, `session-reminder.sh`.
- Retire three `holomush-dev` skills that plugins or mise tasks now cover: `landing-sequence`, `pr-prep`, `spawn-workspace`. `review-abac` and `review-crypto` stay.
- Delete `.claude/references/plan-review-learnings.md` and `design-review-learnings.md`. Their durable content is in the memory store (8 rules, 6 gotchas, stored 2026-12-22).
- Move the reviewer agents' memory files (`.claude/agent-memory/`, 20 KB) to the memory store, each record with the owner's consent, and remove the directory.
- Add a `tracking-audit` skill that checks issues against milestones, priority labels and project #1.
- Correct the stale agent section of the PR guide.

Not in this change:

- No change to `crypto-reviewer` or `abac-reviewer` review logic, only to their tool lists and search instructions.
- No change to `mise` tasks or Go code. The one CI change is a path entry in `scripts-tests.yaml`, so that a change to the audit script runs its test.
- No new hook. CodeGraph use is driven by instructions and tool lists, not by a nudge on each `rg` call.
- The historical documents under `docs/superpowers/`, `docs/plans/` and `.planning/` stay as written.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The change alters agent instructions and tooling configuration, not a behavior of HoloMUSH or of a repository task, so the change sets `skip_specs: true`.

## Impact

- `CLAUDE.md` (and `AGENTS.md`, its symlink), `.claude/rules/`, `.claude/agents/`, `.claude/hooks/`, `.claude/settings.json`, `.claude/skills/`, `.claude/references/`, `.claude/agent-memory/`.
- `openspec/config.yaml`. Changes created after this one use the new schema. The three in-flight changes keep `spec-driven`, which each records in its own `.openspec.yaml`.
- `site/src/content/docs/contributing/how-to/pr-guide.md` and `sessions.md`.
- Each contributor who uses the reviewed schema needs the `sb-agent-skills` plugin. Each contributor who wants CodeGraph runs `codegraph init` and `codegraph githooks install` once per clone.

## Acceptance

```bash
test "$(wc -c < CLAUDE.md)" -le 8192 \
  && test "$(readlink AGENTS.md)" = "CLAUDE.md" \
  && test -z "$(rg -l 'dev-flow|mcp__probe|probe MCP|superpowers:' CLAUDE.md .claude)" \
  && rg -q '^schema: spec-driven-reviewed$' openspec/config.yaml \
  && rg -q 'codegraph' CLAUDE.md \
  && rg -q 'codegraph' .claude/rules/search-tools.md \
  && rg -q 'codegraph' openspec/config.yaml \
  && test ! -e .claude/references/plan-review-learnings.md \
  && test ! -e .claude/references/design-review-learnings.md \
  && test ! -e .claude/agent-memory \
  && openspec validate --all --strict \
  && mise run pr-prep
```
