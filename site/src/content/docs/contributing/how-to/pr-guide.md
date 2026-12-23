---
title: "Pull Request Guide"
---

This guide covers the pull request workflow for HoloMUSH, including creation,
review, and merge processes.

## Overview

All code changes go through pull requests. This ensures:

- Code quality through automated and manual review
- Knowledge sharing across the team
- Traceable history of changes and decisions

## Before Creating a PR

### Prerequisites

| Requirement          | Description                                        |
| -------------------- | -------------------------------------------------- |
| Tests pass           | Run `mise run test` locally                            |
| Linting passes       | Run `mise run lint` to catch issues early              |
| Follow commit format | Use conventional commits (see [Commits](#commits)) |
| Keep PRs focused     | One logical change per PR                          |

### Self-Review Checklist

Before creating a PR, verify:

- [ ] Tests pass locally (`mise run test`)
- [ ] Linting passes (`mise run lint`)
- [ ] Code is formatted (`mise run fmt`)
- [ ] New code has appropriate test coverage (codecov targets 80% on changed lines)
- [ ] Documentation updated if behavior changed
- [ ] No debug code or commented-out code left behind
- [ ] Code is as simple as possible

Before pushing to a PR branch, run `mise run pr-prep` to mirror every CI job
locally. The gate is serialized via a lockfile under `${TMPDIR:-/tmp}/holomush-pr-prep/`
— on macOS this is typically per-user (because `$TMPDIR` is user-scoped); on
Linux it is typically machine-global (because `/tmp` is shared). If you see an
"another pr-prep is running" error, wait for the holder to finish or kill its
process tree (see [Pre-Push Quality Gate](/contributing/how-to/pr-prep/) for details — note that
`kill <pid>` alone is insufficient because descendants inherit the lock fd).

## Creating a PR

### Branch Naming

Use descriptive branch names:

Name the branch after the contribution type and the issue it closes:

| Pattern                     | Example                        | Contribution type |
| --------------------------- | ------------------------------ | ----------------- |
| `feature/<issue#>-<slug>`   | `feature/1234-scene-transcript`| Feature           |
| `fix/<issue#>-<slug>`       | `fix/1234-login-redirect`      | Fix               |
| `enhancement/<issue#>-<slug>` | `enhancement/1234-exit-locks` | Enhancement      |
| `chore/<issue#>-<slug>`     | `chore/1234-ace-test-naming`   | Chore             |
| `docs/<slug>`               | `docs/api-reference`           | Docs-only (exempt) |

### PR Title Format

Follow conventional commit format for PR titles:

```text
<type>(<scope>): <description>
```

Examples:

- `feat(plugin): add Lua script hot reload`
- `fix(telnet): handle connection reset gracefully`
- `docs(api): add authentication examples`

### PR Description

PR bodies come from a typed template — fix, enhancement, feature, or chore. GitHub offers
the list when you open the PR; pick the one that matches your change and fill it in. Each
template requires a linked, approved issue.

Dependency-only, repo-config-only (`.github/**`), and documentation-only PRs are exempt from the typed template
and the issue-first gate. See
[CONTRIBUTING.md](https://github.com/holomush/holomush/blob/main/CONTRIBUTING.md) for the
full process and the exempt path list.

## Code Review Process

### Automated Review

All PRs automatically trigger:

1. **CI Pipeline** - Tests, linting, formatting checks
2. **Coverage Analysis** - Ensures coverage thresholds met

### What Reviewers Look For

| Area        | Focus                                   |
| ----------- | --------------------------------------- |
| Correctness | Does the code do what it's supposed to? |
| Testing     | Are there adequate tests?               |
| Clarity     | Is the code easy to understand?         |
| Patterns    | Does it follow project conventions?     |
| Security    | Are there any security concerns?        |
| Performance | Any obvious performance issues?         |

### Responding to Review Feedback

When addressing review comments:

1. **Fix the issue** - Make the requested change
2. **Explain if declining** - Provide reasoning if not making a change
3. **Ask for clarification** - If feedback is unclear, ask questions
4. **Don't argue** - If you disagree, discuss constructively

## Commits

### Conventional Commit Format

```text
<type>(<scope>): <description>

[optional body]

[optional footer]
```

### Commit Types

| Type       | Description                      |
| ---------- | -------------------------------- |
| `feat`     | New feature                      |
| `fix`      | Bug fix                          |
| `docs`     | Documentation changes            |
| `style`    | Formatting (no code change)      |
| `refactor` | Code change without feature/fix  |
| `perf`     | Performance improvement          |
| `test`     | Adding or updating tests         |
| `build`    | Build system or dependencies     |
| `ci`       | CI configuration                 |
| `chore`    | Other changes (e.g., .gitignore) |

### Commit Best Practices

| Requirement           | Description                            |
| --------------------- | -------------------------------------- |
| Be atomic             | One logical change per commit          |
| Have clear message    | Describe what and why, not how         |
| Never include secrets | No credentials, tokens, or keys        |
| Reference issues      | Use `Closes #123` or `Related to #456` |

## Merging

### Merge Requirements

Before merging, ensure:

| Requirement     | Description                          |
| --------------- | ------------------------------------ |
| CI passing      | All automated checks green           |
| Review approval | At least one approving review        |
| Up to date      | Rebased on latest main               |
| Squash merge    | All merges to main are squash merges |

### Why Squash Merge?

All merges to main use squash merge to maintain a clean, linear history:

- Each PR becomes one atomic commit on main
- Easier to bisect, revert, and understand history
- WIP commits and fixups don't clutter the main branch
- Commit message can be refined at merge time

## Common Issues

### CI Failures

| Issue         | Solution                                   |
| ------------- | ------------------------------------------ |
| Test failures | Run `mise run test` locally, fix failing tests |
| Lint errors   | Run `mise run lint`, address each error        |
| Format issues | Run `mise run fmt`, commit formatted files     |
| Coverage drop | Add tests for new code paths               |

### Review Delays

If your PR isn't getting reviewed:

1. Ensure CI is passing
2. Check PR description is complete
3. Keep PR size reasonable (< 500 lines ideal)

## Quick Reference

### Commands

```bash
# Run before creating PR
mise run test           # Run tests
mise run lint           # Run linters
mise run fmt            # Format code

# Create PR
gh pr create --title "type(scope): description" --body "..."

# View PR status
gh pr view

# Request review
gh pr edit --add-reviewer username
```

### Workflow Summary

```text
1. Create feature branch
2. Make changes with atomic commits
3. Run tests and lints locally
4. Create PR with clear description
5. Address CI failures
6. Get review and address findings
7. Get approval and merge
```

## Pre-Push Review Gates

Two adversarial read-only sub-agents, `crypto-reviewer` and `abac-reviewer`,
review a change on their surface before the generic review. The description of
each agent in `.claude/agents/` lists its surface. Each returns findings with a
`path:line` citation and a READY or NOT READY verdict.

The generic review is `/sb-agent-skills:suite-review`. An OpenSpec change also
gets a plan review and an implementation review from
`/sb-agent-skills:openspec-review`. Both skills come from the `sb-agent-skills`
plugin, which a session needs before it can use the reviewed OpenSpec schema
that `openspec/config.yaml` selects.

Before a `git push` or a `gh pr create`, the hook
`.claude/hooks/domain-review-gate.sh` reads the branch diff and reminds the
agent to run the domain reviewer whose surface the diff touches. It does not
block.

Agent definitions live in `.claude/agents/`, and the repository skills in
`.claude/skills/`. The reviewers keep no memory files in the repository.

## Further Reading

- [Coding Standards](/contributing/reference/coding-standards/) - Style and conventions
- [Architecture](/contributing/explanation/architecture/) - System design overview
- [Contributing Guide](/contributing/) - Getting started
