# Tasks

## 1. OpenSpec schema and config

- [x] 1.1 Run `/sb-agent-skills:openspec-review-setup --with-context` and verify `openspec/config.yaml` starts with `schema: spec-driven-reviewed` and `openspec schemas --json` resolves it
- [x] 1.2 Add the `context:` constraints of design D2 through the `openspec` skill and verify `openspec instructions proposal --change overhaul-agent-setup --json` returns them in `context`
- [x] 1.3 Add the per-artifact `rules:` and the domain-gate guidance of design D2 and verify `openspec instructions design --change overhaul-agent-setup --json` returns the CodeGraph caller rule in `rules`
- [x] 1.4 Verify `openspec validate --all --strict` passes, so the three in-flight changes still pass under their own schema

## 2. CodeGraph in the search ladder

- [x] 2.1 Rewrite `.claude/rules/search-tools.md` per design D4 (ladder, fallback, exit-code section kept) and verify it has no frontmatter and names no probe or `dev-flow` tool
- [x] 2.2 Update the ladder in `.claude/rules/subagent-briefing.md` and verify `rg -n 'probe' .claude/rules` prints nothing
- [ ] 2.3 Replace the `mcp__probe__*` entries with the six `mcp__codegraph__*` tools in `abac-reviewer`, `crypto-reviewer`, `branch-readiness-check` and `adr-extractor`, update their search instructions, and verify by dispatching `branch-readiness-check` once and reading its tool use
- [x] 2.4 Add the one-time `codegraph init` and `codegraph githooks install` step to `site/src/content/docs/contributing/how-to/sessions.md` and verify `mise run pr-prep:docs` passes

## 3. Instruction file

- [x] 3.1 Create `.claude/rules/go-conventions.md` and `.claude/rules/generated-code.md` with `---` on line 1 and the `paths:` of design D3, moving the text from `CLAUDE.md` unchanged in meaning, and verify `mise run license:check` passes
- [x] 3.2 Rewrite `CLAUDE.md` per design D3 and verify `wc -c < CLAUDE.md` is at most 8192 and `mise run lint:docs-symmetry` passes
- [ ] 3.3 Compare each section removed from `CLAUDE.md` against its new home in the design D3 table and verify no MUST was dropped, listing the old heading and the new location for each in the pull request body
- [x] 3.4 Replace the `superpowers:handoff-prompt` step in `.claude/rules/landing-the-plane.md` with `sb-agent-skills:wrap` and verify `rg -n 'superpowers:' CLAUDE.md .claude` prints nothing

## 4. Hooks and skills

- [x] 4.1 Delete the four retired hook scripts, remove their entries from `.claude/settings.json`, and verify `jq . .claude/settings.json` parses and names no missing script
- [x] 4.2 Fix the `dev-flow` wording in `enforce-task-runner.sh` and verify the mise task that runs `scripts/tests/claude-hooks.bats` passes (name it from `mise tasks ls`)
- [x] 4.3 Delete the `landing-sequence`, `pr-prep` and `spawn-workspace` skills from `.claude/skills/holomush-dev/skills/`. If the plugin manifest lists them, update it. Verify `rg -n 'landing-sequence|spawn-workspace|holomush-dev:pr-prep' CLAUDE.md .claude` prints nothing
- [x] 4.4 Remove the hook references from `review-abac`, `review-crypto` and `bug-triage`, and verify `rg -l 'dev-flow|mcp__probe|probe MCP|remind-pre-action-review' CLAUDE.md .claude` prints nothing
- [x] 4.5 Port `tracking-audit` from mu-portal per design D7 and verify one run reports the open issues whose `priority::*` label and project #1 Priority differ, changing nothing
- [x] 4.6 Add `.claude/hooks/domain-review-gate.sh` per design D5 with its test harness, wire it in `.claude/settings.json` and `scripts/tests/claude-hooks.bats`, and verify the bats task passes

## 5. Learnings and agent memory

- [x] 5.1 Delete the two learnings files from `.claude/references/` and verify `rg -n 'review-learnings' CLAUDE.md .claude site openspec/specs` prints nothing
- [x] 5.2 Read each file under `.claude/agent-memory/`, propose the still-true facts without a home to the owner as memory records, and store each one only after a yes. Verify by listing the stored short ids in the pull request body
- [ ] 5.3 Remove `memory: project` from the three agents, add the read-only engram tools and the search-your-tag instruction to the two reviewers, delete `.claude/agent-memory/`, and verify a `crypto-reviewer` dispatch on an empty diff returns a verdict
- [x] 5.4 Correct the agent section of `site/src/content/docs/contributing/how-to/pr-guide.md` (no `design-reviewer`, `plan-reviewer`, `.claude/commands/` or `.claude/agent-memory/`. Name the `sb-agent-skills` plugin as a prerequisite) and verify `mise run pr-prep:docs` passes

## 6. Integration

- [ ] 6.1 Run the acceptance command of proposal.md on the branch and verify exit 0
- [ ] 6.2 Start a fresh session in the worktree and verify that only `landing-the-plane.md`, `search-tools.md` and `subagent-briefing.md` load at start, and that the session reaches for CodeGraph on a where-is question

## Workflow follow-up

- After the merge, run the acceptance command on `main`, then archive the change.
