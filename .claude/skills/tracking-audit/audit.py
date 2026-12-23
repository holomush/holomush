#!/usr/bin/env -S uv run --script
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors
# /// script
# requires-python = ">=3.12"
# dependencies = []
# ///
"""Read-only audit of the tracking state of HoloMUSH.

It compares the open issues, project #1 of the holomush organization and the
active OpenSpec changes, and prints one line for each gap. It changes nothing.
Exit status 1 means that it found a gap. Exit status 2 means that the audit
could not run, for example because `gh` failed.
"""

from __future__ import annotations

import json
import os
import re
import subprocess
import sys
from pathlib import Path

OWNER = os.environ.get("HOLOMUSH_PROJECT_OWNER", "holomush")
PROJECT = os.environ.get("HOLOMUSH_PROJECT_NUMBER", "1")
REPO = os.environ.get("HOLOMUSH_REPO", "holomush/holomush")
PRIORITY_PREFIX = "priority::"
ISSUE_REF = re.compile(
    rf"(?<![Pp]roject\s)(?<![\w/])#(\d+)|github\.com/{re.escape(REPO)}/issues/(\d+)"
)
ISSUE_LIMIT = 2000
BOARD_LIMIT = 5000


class AuditError(Exception):
    """The audit could not read the tracking state."""


def gh(*args: str) -> object:
    try:
        out = subprocess.run(["gh", *args], capture_output=True, text=True)
    except OSError as err:
        raise AuditError(f"gh did not start: {err}") from err
    if out.returncode != 0:
        raise AuditError(f"gh {args[0]} {args[1]} failed: {out.stderr.strip()}")
    return json.loads(out.stdout)


def complete(rows: list, limit: int, what: str) -> list:
    """The rows, or an error when the list reached its limit and can lack rows."""
    if len(rows) >= limit:
        raise AuditError(f"{what}: reached the limit of {limit} rows")
    return rows


def open_issues() -> list[dict]:
    """Each open issue as {number, labels: [name]}."""
    rows = gh(
        "issue", "list", "-R", REPO, "--state", "open", "--limit", str(ISSUE_LIMIT),
        "--json", "number,labels",
    )
    return [
        {"number": r["number"], "labels": [label["name"] for label in r["labels"]]}
        for r in complete(rows, ISSUE_LIMIT, "open issues")
    ]


def board() -> dict[int, str | None]:
    """The Priority field of each issue of this repository on the project."""
    data = gh(
        "project", "item-list", PROJECT, "--owner", OWNER, "--format", "json",
        "--limit", str(BOARD_LIMIT),
    )
    found: dict[int, str | None] = {}
    for item in complete(data["items"], BOARD_LIMIT, "project items"):
        content = item.get("content") or {}
        if content.get("type") != "Issue":
            continue
        if str(content.get("repository", "")).removeprefix("https://github.com/") != REPO:
            continue
        found[content["number"]] = item.get("priority")
    return found


def changes(root: Path) -> dict[str, str | None]:
    """Each active change name, with the text of its proposal or None."""
    found: dict[str, str | None] = {}
    base = root / "openspec" / "changes"
    if not base.is_dir():
        return found
    for folder in sorted(base.iterdir()):
        if not folder.is_dir() or folder.name == "archive":
            continue
        proposal = folder / "proposal.md"
        found[folder.name] = proposal.read_text() if proposal.is_file() else None
    return found


def gaps(
    issues: list[dict],
    priorities: dict[int, str | None],
    proposals: dict[str, str | None],
) -> list[str]:
    """The gaps, one line each, in a stable order."""
    lines: list[str] = []
    open_numbers = {issue["number"] for issue in issues}
    for issue in sorted(issues, key=lambda i: i["number"]):
        number = issue["number"]
        labels = [n for n in issue["labels"] if n.startswith(PRIORITY_PREFIX)]
        if not labels:
            lines.append(f"no-priority-label #{number}")
        elif len(labels) > 1:
            lines.append(f"many-priority-labels #{number} {' '.join(sorted(labels))}")
        if number not in priorities:
            lines.append(f"not-on-board #{number}")
            continue
        if len(labels) != 1:
            continue
        want = labels[0].removeprefix(PRIORITY_PREFIX)
        have = priorities[number]
        if have is None:
            lines.append(f"no-board-priority #{number} label={want}")
        elif have.lower() != want.lower():
            lines.append(f"priority-differs #{number} label={want} board={have.lower()}")
    for name, text in proposals.items():
        if text is None:
            lines.append(f"change-without-proposal {name}")
            continue
        refs = [int(a or b) for a, b in ISSUE_REF.findall(text)]
        if not refs:
            lines.append(f"change-names-no-issue {name}")
        elif not any(n in open_numbers for n in refs):
            lines.append(f"change-issue-not-open {name}")
    return lines


def repo_root() -> Path:
    out = subprocess.run(
        ["git", "rev-parse", "--show-toplevel"], capture_output=True, text=True
    )
    if out.returncode != 0:
        raise AuditError(f"not in a git repository: {out.stderr.strip()}")
    return Path(out.stdout.strip())


def main() -> int:
    try:
        found = gaps(open_issues(), board(), changes(repo_root()))
    except AuditError as err:
        print(f"tracking-audit: {err}", file=sys.stderr)
        return 2
    for line in found:
        print(line)
    if not found:
        print("no gaps")
    return 1 if found else 0


if __name__ == "__main__":
    sys.exit(main())
