# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors
"""The gap rules of the tracking audit."""

import importlib.util
from pathlib import Path

_PATH = Path(__file__).resolve().parents[2] / ".claude/skills/tracking-audit/audit.py"
_SPEC = importlib.util.spec_from_file_location("tracking_audit", _PATH)
audit = importlib.util.module_from_spec(_SPEC)
_SPEC.loader.exec_module(audit)


def issue(number, *labels):
    return {"number": number, "labels": list(labels)}


def test_an_issue_whose_label_and_board_priority_agree_has_no_gap():
    found = audit.gaps([issue(7, "bug", "priority::high")], {7: "High"}, {})

    assert found == []


def test_an_issue_with_no_priority_label_is_a_gap():
    found = audit.gaps([issue(7, "bug")], {7: "Low"}, {})

    assert found == ["no-priority-label #7"]


def test_an_issue_with_two_priority_labels_is_a_gap():
    found = audit.gaps(
        [issue(7, "priority::low", "priority::high")], {7: "Low"}, {}
    )

    assert found == ["many-priority-labels #7 priority::high priority::low"]


def test_an_issue_that_the_board_lacks_is_a_gap():
    found = audit.gaps([issue(7, "priority::low")], {}, {})

    assert found == ["not-on-board #7"]


def test_a_label_that_differs_from_the_board_priority_is_a_gap():
    found = audit.gaps([issue(7, "priority::low")], {7: "Medium"}, {})

    assert found == ["priority-differs #7 label=low board=medium"]


def test_a_board_item_with_no_priority_is_a_gap():
    found = audit.gaps([issue(7, "priority::low")], {7: None}, {})

    assert found == ["no-board-priority #7 label=low"]


def test_a_change_must_name_an_open_issue():
    issues = [issue(7, "priority::low")]
    board = {7: "Low"}
    proposals = {
        "good": "Tracks #7.",
        "no-issue": "No reference here.",
        "closed": "Tracks #9.",
        "empty": None,
    }

    found = audit.gaps(issues, board, proposals)

    assert found == [
        "change-names-no-issue no-issue",
        "change-issue-not-open closed",
        "change-without-proposal empty",
    ]
