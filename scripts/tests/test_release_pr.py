# SPDX-License-Identifier: Apache-2.0
"""Rehearse the release PR workflow in a disposable repository. Nothing here reaches GitHub."""

import json
import os
import re
import shutil
import subprocess

import pytest

from tests.support import GH, SOURCE, generated, outputs, run_step, script, step, steps

BOT = "release[bot]"
FIX = ("Fixes", "A repaired command.")
FEATURE = ("Features", "A new command.")
PENDING = {"number": 12, "user": {"login": BOT}}


@pytest.fixture
def flow(history, tmp_path):
    """Run one operation of scripts/release-pr.sh, or one release workflow step."""
    git, commit = history
    for name in ("release.py", "release-pr.sh"):
        (tmp_path / "scripts").mkdir(exist_ok=True)
        shutil.copy(SOURCE / "scripts" / name, tmp_path / "scripts" / name)
    tools = tmp_path.parent / (tmp_path.name + "-tools")
    script(tools / "bin/gh", GH)
    output = tools / "output"

    def env(state, sha, **extra):
        (tools / "state.json").write_text(json.dumps({"main": sha, "latest": "v0.13.0", **state}))
        output.write_text("")
        return dict(
            os.environ,
            PATH=f"{tools / 'bin'}{os.pathsep}{os.environ['PATH']}",
            GH_STATE=str(tools / "state.json"),
            GITHUB_OUTPUT=str(output),
            GITHUB_SHA=sha,
            RELEASE_APP_LOGIN=BOT,
            **extra,
        )

    def operation(name, state=(), sha=None, **extra):
        result = subprocess.run(
            ["bash", "scripts/release-pr.sh", name],
            env=env(dict(state), sha or git("rev-parse", "HEAD"), **extra),
            capture_output=True,
            text=True,
        )
        return result, outputs(output)

    operation.env = env
    return git, commit, operation


def release_merge(git, commit, notes=(FIX,)):
    """Merge a generated release the way GitHub squashes the release PR."""
    base = commit("change", notes)
    git("checkout", "-q", "-b", "automation/release")
    generated(git)
    head = git("rev-parse", "HEAD")
    git("checkout", "-q", "main")
    git("branch", "-q", "-D", "automation/release")
    merge = git("commit-tree", f"{head}^{{tree}}", "-p", base, "-m", "chore(release): prepare")
    git("reset", "-q", "--hard", merge)
    pull = {
        "number": 7,
        "merged_at": "2026-12-21T00:00:00Z",
        "merge_commit_sha": merge,
        "user": {"login": BOT},
        "base": {"ref": "main"},
        "head": {
            "ref": "automation/release",
            "sha": head,
            "repo": {"full_name": "holomush/holomush"},
        },
    }
    review = {
        "user": {"type": "User", "id": 1},
        "state": "APPROVED",
        "commit_id": head,
        "author_association": "OWNER",
    }
    return merge, {"merged": {merge: [pull]}, "reviews": [review]}


@pytest.mark.parametrize(
    ("pending", "expected"), [([], {"pr": ""}), ([PENDING], {"pr": "12", "operation": "close"})]
)
def test_plan_proposes_no_release_without_notes(flow, pending, expected):
    _, commit, operation = flow
    commit("no notes")
    result, planned = operation("plan", {"open": pending})
    assert result.returncode == 0, result.stderr
    assert planned == expected


def test_plan_updates_the_pending_release_when_a_feature_follows_a_fix(flow, tmp_path):
    _, commit, operation = flow
    commit("fix", [FIX])
    result, planned = operation("plan", {"open": [PENDING]})
    assert result.returncode == 0, result.stderr
    assert planned == {"pr": "12", "operation": "propose", "tag": "v0.13.1"}

    # The next push to main regenerates the release from main, as the workflow checkout does.
    flow[0]("reset", "-q", "--hard")
    flow[0]("clean", "-qfd", "--", ".changes")
    commit("feature", [FEATURE])
    result, planned = operation("plan", {"open": [PENDING]})
    assert result.returncode == 0, result.stderr
    assert planned == {"pr": "12", "operation": "propose", "tag": "v0.14.0"}
    notes = (tmp_path / ".changes/v0.14.0.md").read_text()
    assert FIX[1] in notes
    assert FEATURE[1] in notes


def test_plan_leaves_the_work_to_the_run_for_the_newest_main(flow):
    git, commit, operation = flow
    older = commit("fix", [FIX])
    commit("feature", [FEATURE])
    git("checkout", "-q", "--detach", older)
    result, planned = operation("plan", {"main": git("rev-parse", "main")}, sha=older)
    assert result.returncode == 0, result.stderr
    assert planned == {}
    assert git("status", "--porcelain", "--", ".changes", "CHANGELOG.md") == ""


@pytest.mark.parametrize(
    "pending",
    [
        [{"number": 3, "user": {"login": "person"}}],
        [PENDING, {"number": 13, "user": {"login": BOT}}],
    ],
)
def test_plan_refuses_a_second_or_foreign_release_pull_request(flow, pending):
    _, commit, operation = flow
    commit("fix", [FIX])
    result, planned = operation("plan", {"open": pending})
    assert result.returncode != 0
    assert "operation" not in planned


def test_the_tag_names_the_release_merge_after_main_advances(flow, tmp_path):
    git, commit, operation = flow
    merge, reviewed = release_merge(git, commit)
    commit("later change", [FEATURE])
    result, planned = operation("plan", reviewed)
    assert result.returncode == 0, result.stderr
    assert planned == {"operation": "tag", "tag": "v0.13.1"}

    remote = tmp_path.parent / (tmp_path.name + "-remote.git")
    git("init", "-q", "--bare", str(remote))
    git("remote", "add", "origin", str(remote))
    result, _ = operation("tag", reviewed, TAG="v0.13.1")
    assert result.returncode == 0, result.stderr
    assert git("ls-remote", "origin", "refs/tags/v0.13.1").split()[0] == merge


def unapproved(state):
    return {**state, "reviews": []}


def approved_an_older_revision(state):
    return {**state, "reviews": [{**state["reviews"][0], "commit_id": "0" * 40}]}


def approved_by_an_outsider(state):
    return {**state, "reviews": [{**state["reviews"][0], "author_association": "NONE"}]}


def opened_by_a_person(state):
    (merge, (pull,)) = next(iter(state["merged"].items()))
    return {**state, "merged": {merge: [{**pull, "user": {"login": "person"}}]}}


def not_a_release_merge(state):
    return {**state, "merged": {}}


@pytest.mark.parametrize(
    "forge",
    [
        unapproved,
        approved_an_older_revision,
        approved_by_an_outsider,
        opened_by_a_person,
        not_a_release_merge,
    ],
)
def test_no_tag_without_an_approved_release_merge(flow, forge):
    git, commit, operation = flow
    _, reviewed = release_merge(git, commit)
    result, planned = operation("plan", forge(reviewed))
    assert result.returncode != 0
    assert planned == {}


def test_plan_waits_while_the_tagged_release_is_unpublished(flow):
    git, commit, operation = flow
    merge, reviewed = release_merge(git, commit)
    git("tag", "v0.13.1", merge)
    commit("later change", [FEATURE])
    result, planned = operation("plan", reviewed)
    assert result.returncode == 0, result.stderr
    assert planned == {}
    assert "Waiting for verified publication of v0.13.1" in result.stdout


def test_plan_stops_when_the_tag_names_another_commit(flow):
    git, commit, operation = flow
    _, reviewed = release_merge(git, commit)
    git("tag", "v0.13.1", commit("later change", [FEATURE]))
    result, planned = operation("plan", reviewed)
    assert result.returncode != 0
    assert planned == {}


@pytest.mark.parametrize(("latest", "proposed"), [("v0.13.1", True), ("v0.13.0", False)])
def test_plan_resumes_only_after_the_release_is_published(flow, latest, proposed):
    git, commit, operation = flow
    merge, reviewed = release_merge(git, commit)
    git("tag", "v0.13.1", merge)
    commit("later change", [FEATURE])
    state = {**reviewed, "latest": latest, "runs": [{"commit": merge, "headBranch": "v0.13.1"}]}
    result, planned = operation("plan", state)
    assert (result.returncode == 0) is proposed
    assert planned == ({"pr": "", "operation": "propose", "tag": "v0.14.0"} if proposed else {})


APPROVE = step("release.yaml", "approve", "Require the reviewed release and an unused version")
CONTEXT = {"github.token": "token", "vars.RELEASE_APP_LOGIN": BOT}


@pytest.mark.parametrize(
    ("tag", "published", "accepted"),
    [
        ("v0.13.1", [], True),
        ("v0.13.1", ["v0.13.1"], False),
        ("v9.9.9", [], False),
    ],
)
def test_publication_runs_once_and_only_for_the_reviewed_tag(flow, tag, published, accepted):
    git, commit, operation = flow
    merge, reviewed = release_merge(git, commit)
    env = operation.env(
        {**reviewed, "releases": ["v0.13.0", *published]}, merge, GITHUB_REF_NAME=tag
    )
    result = run_step(APPROVE, env, CONTEXT.__getitem__, cwd=None)
    assert (result.returncode == 0) is accepted, result.stderr


def test_publication_refuses_a_tag_on_an_ordinary_commit(flow):
    _, commit, operation = flow
    sha = commit("fix", [FIX])
    env = operation.env({"releases": ["v0.13.0"]}, sha, GITHUB_REF_NAME="v0.13.1")
    result = run_step(APPROVE, env, CONTEXT.__getitem__, cwd=None)
    assert result.returncode != 0
    assert "Expected one merged release PR" in result.stderr


def test_the_app_manifest_grants_what_the_release_workflow_requests():
    (mint,) = [
        s
        for s in steps("release-pr.yaml", "prepare")
        if "create-github-app-token" in s.get("uses", "")
    ]
    requested = {
        re.sub("^permission-", "", name).replace("-", "_"): level
        for name, level in mint["with"].items()
        if name.startswith("permission-")
    }
    manifest = json.loads((SOURCE / ".github/release-app.manifest.json").read_text())
    assert requested == manifest["default_permissions"]
    assert manifest["public"] is False
    assert manifest["default_events"] == []
    assert manifest["hook_attributes"]["active"] is False
