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
    found = audit.gaps([issue(7, "priority::low", "priority::high")], {7: "Low"}, {})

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


def test_an_issue_with_no_label_that_the_board_lacks_has_two_gaps():
    found = audit.gaps([issue(7, "bug")], {}, {})

    assert found == ["no-priority-label #7", "not-on-board #7"]


def test_gaps_are_in_issue_order_and_only_the_priority_prefix_counts():
    issues = [issue(12, "low-priority"), issue(7, "priority::low")]

    found = audit.gaps(issues, {7: "Low", 12: "Low"}, {})

    assert found == ["no-priority-label #12"]


def test_one_open_issue_among_the_references_is_enough():
    issues = [issue(5205, "priority::low")]
    board = {5205: "Low", 9: "Low"}

    found = audit.gaps(issues, board, {"change": "Follows #9 and tracks #5205."})

    assert found == []


def test_a_closed_issue_that_is_still_on_the_board_is_not_open():
    found = audit.gaps([], {9: "Low"}, {"change": "Tracks #9."})

    assert found == ["change-issue-not-open change"]


def test_a_single_digit_of_a_longer_number_is_no_match():
    found = audit.gaps([issue(5, "priority::low")], {5: "Low"}, {"change": "Tracks #5205."})

    assert found == ["change-issue-not-open change"]


def test_the_project_number_is_not_an_issue_reference():
    found = audit.gaps([issue(1, "priority::low")], {1: "Low"}, {"change": "See project #1."})

    assert found == ["change-names-no-issue change"]


def test_an_issue_link_is_a_reference():
    proposals = {"change": "See https://github.com/holomush/holomush/issues/7."}

    found = audit.gaps([issue(7, "priority::low")], {7: "Low"}, proposals)

    assert found == []


def test_a_failed_gh_call_is_an_audit_error(monkeypatch):
    def fail(*args, **kwargs):
        return audit.subprocess.CompletedProcess(args, 1, stdout="", stderr="missing scope")

    monkeypatch.setattr(audit.subprocess, "run", fail)

    try:
        audit.gh("issue", "list")
    except audit.AuditError as err:
        assert "missing scope" in str(err)
    else:
        raise AssertionError("gh() did not raise")


def test_a_list_that_reaches_its_limit_is_an_audit_error():
    try:
        audit.complete([1, 2], 2, "open issues")
    except audit.AuditError as err:
        assert "limit of 2" in str(err)
    else:
        raise AssertionError("complete() did not raise")


def test_changes_skips_the_archive_and_reports_a_folder_with_no_proposal(tmp_path):
    base = tmp_path / "openspec" / "changes"
    (base / "archive" / "old").mkdir(parents=True)
    (base / "empty").mkdir()
    (base / "live").mkdir()
    (base / "live" / "proposal.md").write_text("Tracks #7.")

    assert audit.changes(tmp_path) == {"empty": None, "live": "Tracks #7."}


def test_a_reference_to_another_repository_or_the_project_is_no_reference():
    text = "Project #7, other/repo#7 and https://github.com/other/repo/issues/7."

    found = audit.gaps([issue(7, "priority::low")], {7: "Low"}, {"change": text})

    assert found == ["change-names-no-issue change"]


def test_a_missing_gh_is_an_audit_error(monkeypatch):
    def missing(*args, **kwargs):
        raise FileNotFoundError("gh")

    monkeypatch.setattr(audit.subprocess, "run", missing)

    try:
        audit.gh("issue", "list")
    except audit.AuditError as err:
        assert "did not start" in str(err)
    else:
        raise AssertionError("gh() did not raise")
