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
Exit status 1 means that it found a gap.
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
ISSUE_REF = re.compile(r"#(\d+)")


def gh(*args: str) -> object:
    out = subprocess.run(["gh", *args], check=True, capture_output=True, text=True)
    return json.loads(out.stdout)


def open_issues() -> list[dict]:
    """Each open issue as {number, labels: [name]}."""
    rows = gh(
        "issue", "list", "-R", REPO, "--state", "open", "--limit", "2000",
        "--json", "number,labels",
    )
    return [
        {"number": r["number"], "labels": [label["name"] for label in r["labels"]]}
        for r in rows
    ]


def board() -> dict[int, str | None]:
    """The Priority field of each issue of this repository on the project."""
    data = gh(
        "project", "item-list", PROJECT, "--owner", OWNER, "--format", "json",
        "--limit", "5000",
    )
    found: dict[int, str | None] = {}
    for item in data["items"]:
        content = item.get("content") or {}
        if content.get("type") != "Issue":
            continue
        if not str(content.get("repository", "")).endswith(REPO):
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
        refs = [int(n) for n in ISSUE_REF.findall(text)]
        if not refs:
            lines.append(f"change-names-no-issue {name}")
        elif not any(n in open_numbers for n in refs):
            lines.append(f"change-issue-not-open {name}")
    return lines


def main() -> int:
    root = Path(
        subprocess.run(
            ["git", "rev-parse", "--show-toplevel"],
            check=True, capture_output=True, text=True,
        ).stdout.strip()
    )
    found = gaps(open_issues(), board(), changes(root))
    for line in found:
        print(line)
    if not found:
        print("no gaps")
    return 1 if found else 0


if __name__ == "__main__":
    sys.exit(main())
