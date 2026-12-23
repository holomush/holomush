# Code and Text Search

This repository has a CodeGraph index. Use the first step of this ladder that fits the question.

| Question | Tool |
| --- | --- |
| Where is a Go symbol defined, or how does a piece of Go code work | `codegraph_explore` (MCP), or `codegraph explore "<symbol or question>"` in a shell. One call returns the source and the call paths. |
| What calls a symbol, or what does a change to it break | `codegraph_callers`, `codegraph_impact` (or `codegraph callers <symbol>`, `codegraph impact <symbol>`). |
| Which tests cover the files I changed | `codegraph affected <file>...` |
| Raw text, a string, a config key, or any file that is not Go | `rg` |
| A code shape that a text regex cannot express, or a codemod | `ast-grep` (`sg -l go`). Not for package-qualified call patterns, which it misparses. Use `rg` for those. |

| Requirement | Rule |
| --- | --- |
| **MUST** try CodeGraph before `rg` or a file read | For any where-is, how-does, who-calls or what-breaks question about Go code. |
| **MUST** take a caller list from CodeGraph | A plan, design or review that lists the callers of a symbol shows the CodeGraph command that gave the list. Do not list callers from memory. |
| **MUST NOT** use bare `grep`/`egrep`/`fgrep` | Use `rg`. The `rg-guard` hook of the `sb-agent-skills` plugin corrects the known mistakes. |
| **MUST** brief sub-agents on this ladder | They do not inherit it, and they default to `rg` and full-file reads. |

The index is local to each checkout and git ignores it. When a worktree is created, the CodeGraph git hooks build the index. They update it on commit and merge. If a worktree has no `.codegraph/` directory, run `codegraph init` there once. `codegraph status` shows the state of the index. If CodeGraph is not installed, use `rg`.

For `rg` and `ast-grep` flags and their traps, load the `sb-agent-skills:grepping` skill.

## Searching files ≠ judging whether a command succeeded

| Requirement | Rule |
| --- | --- |
| **MUST** decide pass/fail by EXIT CODE | Never grep a command's stdout/stderr for a "success"/"error" string — output can echo fixtures or your own input. |
| **MUST NOT** branch on a matched output string | Real incident (May 2026): an agent grepped `pr-prep` output for `another pr-prep is running` — a string the `pr-prep-lock.bats` self-test prints on HEALTHY runs — and re-ran the full lane forever. |
| **MUST** read the exit code (not the log tail) for background runs | Piping through `tee`/`tail`/trailing `echo` masks `$?` unless `set -o pipefail`. |
| **MAY** grep output as a SECONDARY check | Only after the exit code says pass (for example, matching `✓ All PR checks passed.`). |
