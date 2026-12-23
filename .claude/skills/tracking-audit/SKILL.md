---
name: tracking-audit
description: Audit and repair the tracking state of HoloMUSH, so that the issues, project #1 and the OpenSpec changes agree. Use it after an archive, before you choose the next item, after a change to a priority label, and for a request to triage, sync or clean up the issues, the board or the changes.
---

# Tracking audit

GitHub Issues track the work. Project #1 of the holomush organization holds the Priority of each issue. A milestone holds the scope of a release. An OpenSpec change names the issue that it implements. This skill finds where that state disagrees and repairs it with your consent.

## 1. Run the audit

```bash
.claude/skills/tracking-audit/audit.py
```

The script runs with `uv run --script` and needs `gh` with the `read:project` scope. It is read-only. It prints one line for each gap, or `no gaps`. Exit status 1 means that it found a gap. Exit status 2 means that the audit could not run: read the message, which is usually a `gh` error such as a missing scope.

| Gap | Repair |
| --- | --- |
| `no-priority-label` | Add exactly one of `priority::critical`, `priority::high`, `priority::medium`, `priority::low` |
| `many-priority-labels` | Remove all but one |
| `not-on-board` | `gh project item-add 1 --owner holomush --url <issue url>` |
| `no-board-priority`, `priority-differs` | Ask which value is right. Then set the label with `gh issue edit`, or the Priority field with `gh project item-edit` |
| `change-without-proposal` | A folder in `openspec/changes/` with no proposal. Look at it, then delete it |
| `change-names-no-issue` | The proposal has no `#n` and no issue link. Name the tracking issue in the proposal. The text `project #1` does not count |
| `change-issue-not-open` | No number in the proposal is an open issue. A number can be a closed issue or a pull request. If the change is merged, archive it. Otherwise open the issue again, or name the open issue. One open issue is enough, so the audit does not report other closed ones |

## 2. Check what the script cannot check

- Each issue that is scheduled for a release has the milestone of that release. An issue that is not scheduled has none.
- Each open issue has `bug` or `enhancement`, or a gate label such as `chore`.
- A `theme:*` label is on an issue only when two or more epics share that theme.
- Rationale that must last is in an ADR in `docs/adr/`, not only in an issue.

## 3. Repair

Show the gaps and the planned repairs to the owner first. Ask once for all of them. Close an issue only with a comment that gives the evidence: a commit, a file and line, or the duplicate issue. Run the script again afterward and report its output.
