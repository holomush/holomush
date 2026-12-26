# SPDX-License-Identifier: Apache-2.0
"""Rehearse the release PR workflow in a disposable repository. Nothing here reaches GitHub."""

import json
import os
import re
import shutil
import subprocess

import pytest

import release
from tests.support import (
    GH,
    LOCAL,
    SOURCE,
    Tools,
    generated,
    outputs,
    run_step,
    script,
    step,
    steps,
    workflow,
)

BOT = "release[bot]"


def shells():
    """The first bash on PATH, and /bin/bash where it is older than 4.1, as on macOS."""
    probe = subprocess.run(
        ["/bin/bash", "-c", "echo $((BASH_VERSINFO[0] * 100 + BASH_VERSINFO[1]))"],
        capture_output=True,
        text=True,
        check=False,
    )
    old = probe.returncode == 0 and int(probe.stdout) < 401
    return ["bash", "/bin/bash"] if old else ["bash"]


FIX = ("Fixes", "A repaired command.")
FEATURE = ("Features", "A new command.")
PENDING = {"number": 12, "user": {"login": BOT}}
# A failure for one of these reasons is a broken test, not a refusal.
BROKEN = ("gh substitute", "command not found", "Traceback")


@pytest.fixture(params=shells())
def flow(request, history, tmp_path):
    """Run one operation of scripts/release-pr.sh, or one release workflow step."""
    git, commit = history
    for name in ("release.py", "release-pr.sh"):
        (tmp_path / "scripts").mkdir(exist_ok=True)
        shutil.copy(SOURCE / "scripts" / name, tmp_path / "scripts" / name)
    root = tmp_path.parent / (tmp_path.name + "-tools")
    tools = Tools(root, local=[*LOCAL, "changie"])
    script(tools.bin / "gh", GH)
    output = root / "output"

    def env(state, sha, **extra):
        (root / "state.json").write_text(json.dumps({"main": sha, "latest": "v0.13.0", **state}))
        output.write_text("")
        return tools.env(
            HOME=str(root),
            TMPDIR=str(root),
            GIT_CONFIG_GLOBAL=os.devnull,
            GIT_CONFIG_NOSYSTEM="1",
            GH_STATE=str(root / "state.json"),
            GITHUB_OUTPUT=str(output),
            GITHUB_SHA=sha,
            **{"RELEASE_APP_LOGIN": BOT, **extra},
        )

    def operation(name, state=(), sha=None, **extra):
        result = subprocess.run(
            [request.param, "scripts/release-pr.sh", name],
            env=env(dict(state), sha or git("rev-parse", "HEAD"), **extra),
            capture_output=True,
            text=True,
        )
        return result, outputs(output)

    operation.env = env
    operation.tools = tools
    operation.pull_request_calls = lambda: [c[2:] for c in tools.calls() if c[:2] == ["gh", "pr"]]
    return git, commit, operation


@pytest.fixture
def origin(flow, tmp_path):
    """A local bare repository in the place of GitHub."""
    git = flow[0]
    remote = tmp_path.parent / (tmp_path.name + "-remote.git")
    git("init", "-q", "--bare", str(remote))
    git("remote", "add", "origin", str(remote))
    return remote


def refused(result, message=""):
    assert result.returncode != 0
    assert message in result.stderr
    for sign in BROKEN:
        assert sign not in result.stderr, result.stderr


def release_merge(git, commit, notes=(FIX,), parents=1):
    """Merge a generated release the way GitHub squashes the release PR."""
    base = commit("change", notes)
    git("checkout", "-q", "-b", "automation/release")
    generated(git)
    head = git("rev-parse", "HEAD")
    git("checkout", "-q", "main")
    git("branch", "-q", "-D", "automation/release")
    others = [arg for parent in [base, head][:parents] for arg in ("-p", parent)]
    merge = git("commit-tree", f"{head}^{{tree}}", *others, "-m", "chore(release): prepare")
    git("reset", "-q", "--hard", merge)
    merged = {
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
    return merge, {"merged": {merge: [merged]}, "reviews": {"7": [review]}}


@pytest.mark.parametrize(
    ("pending", "expected"), [([], {"pr": ""}), ([PENDING], {"pr": "12", "operation": "close"})]
)
def test_plan_proposes_no_release_without_notes(flow, pending, expected):
    _, commit, operation = flow
    commit("no notes")
    result, planned = operation("plan", {"open": pending})
    assert result.returncode == 0, result.stderr
    assert planned == expected


def test_close_closes_the_pending_release_pull_request(flow):
    _, commit, operation = flow
    commit("no notes")
    _, planned = operation("plan", {"open": [PENDING]})
    result, _ = operation(planned["operation"], PR=planned["pr"])
    assert result.returncode == 0, result.stderr
    assert operation.pull_request_calls() == [["close", "12", "-R", "holomush/holomush"]]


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


def propose(flow, pending):
    """Run the plan and the propose operation for the main commit, as one workflow run does."""
    git, _, operation = flow
    # The workflow checks out main and fetches every branch of the remote.
    git("fetch", "-q", "origin")
    base = git("rev-parse", "HEAD")
    result, planned = operation("plan", {"open": pending})
    assert result.returncode == 0, result.stderr
    result, _ = operation("propose", {"open": pending}, TAG=planned["tag"], PR=planned["pr"])
    git("reset", "-q", "--hard", base)
    return result, planned["tag"]


def test_propose_opens_then_updates_one_release_pull_request(flow, origin):
    git, commit, operation = flow
    title = "chore(release): prepare "
    where = ["-R", "holomush/holomush"]

    base = commit("fix", [FIX])
    result, tag = propose(flow, [])
    assert result.returncode == 0, result.stderr
    assert tag == "v0.13.1"
    pushed = git("ls-remote", "origin", "refs/heads/automation/release").split()[0]
    assert git("rev-parse", pushed + "^") == base
    assert git("rev-parse", pushed + "^{tree}") == release.candidate(base)[1]
    assert git("log", "-1", "--format=%an", pushed) == BOT
    create = ["create", *where, "--head", "automation/release", "--base", "main"]
    create += ["--title", title + tag, "--body-file", f".changes/{tag}.md"]
    assert operation.pull_request_calls() == [create]

    base = commit("feature", [FEATURE])
    result, tag = propose(flow, [PENDING])
    assert result.returncode == 0, result.stderr
    assert tag == "v0.14.0"
    pushed = git("ls-remote", "origin", "refs/heads/automation/release").split()[0]
    assert git("rev-parse", pushed + "^") == base
    assert git("rev-parse", pushed + "^{tree}") == release.candidate(base)[1]
    notes = git("show", f"{pushed}:.changes/{tag}.md")
    assert FIX[1] in notes
    assert FEATURE[1] in notes
    edit = ["edit", "12", *where, "--title", title + tag, "--body-file", f".changes/{tag}.md"]
    assert operation.pull_request_calls() == [create, edit]


def test_propose_keeps_a_release_branch_that_moved_after_the_checkout(flow, origin):
    git, commit, operation = flow
    base = commit("fix", [FIX])
    git("push", "-q", "origin", "main")
    git("fetch", "-q", "origin")
    # Another run pushes the release branch after this run's checkout.
    git("--git-dir", str(origin), "update-ref", "refs/heads/automation/release", base)
    result, planned = operation("plan")
    assert result.returncode == 0, result.stderr
    result, _ = operation("propose", TAG=planned["tag"], PR=planned["pr"])
    refused(result, "stale info")
    assert git("ls-remote", "origin", "refs/heads/automation/release").split()[0] == base
    assert operation.pull_request_calls() == []


def test_plan_ignores_an_open_pull_request_of_another_branch(flow):
    _, commit, operation = flow
    commit("fix", [FIX])
    other = {"number": 40, "user": {"login": "person"}, "head": "person:feature"}
    result, planned = operation("plan", {"open": [other]})
    assert result.returncode == 0, result.stderr
    assert planned == {"pr": "", "operation": "propose", "tag": "v0.13.1"}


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
    refused(result)
    assert planned == {}


def test_plan_refuses_a_login_that_is_not_an_app(flow):
    _, commit, operation = flow
    commit("fix", [FIX])
    result, planned = operation("plan", RELEASE_APP_LOGIN="person")
    refused(result)
    assert planned == {}


def test_plan_refuses_a_version_that_is_not_a_release_tag(flow):
    _, commit, operation = flow
    commit("fix", [FIX])
    script(operation.tools.bin / "changie", "#!/bin/sh\necho v0.13\n")
    result, planned = operation("plan")
    refused(result, "changie latest gave no release tag: v0.13")
    assert planned == {}


def test_plan_fails_when_github_does_not_answer(flow):
    _, commit, operation = flow
    commit("fix", [FIX])
    result, planned = operation("plan", {"api": "down"})
    refused(result, "HTTP 503")
    assert planned == {}


def test_tag_keeps_a_remote_tag_when_no_release_merge_exists(flow, origin):
    git, commit, operation = flow
    commit("fix", [FIX])
    git("tag", "v9.9.9")
    git("push", "-q", "origin", "v9.9.9")
    result, _ = operation("tag", TAG="v9.9.9")
    refused(result)
    assert git("ls-remote", "--tags", "origin", "v9.9.9")


def test_plan_refuses_an_invalid_note(flow):
    _, commit, operation = flow
    commit("note of an unknown kind", [("Rumours", "Not a kind of this project.")])
    result, planned = operation("plan")
    refused(result, "Invalid release note")
    assert "operation" not in planned


def test_the_tag_names_the_release_merge_after_main_advances(flow, origin):
    git, commit, operation = flow
    merge, reviewed = release_merge(git, commit)
    commit("later change", [FEATURE])
    result, planned = operation("plan", reviewed)
    assert result.returncode == 0, result.stderr
    assert planned == {"operation": "tag", "tag": "v0.13.1"}

    result, _ = operation("tag", reviewed, TAG="v0.13.1")
    assert result.returncode == 0, result.stderr
    assert git("ls-remote", "origin", "refs/tags/v0.13.1").split()[0] == merge


def reviews(state, *changes):
    """Replace the approval of the release PR by one review for each change to it."""
    (approval,) = state["reviews"]["7"]
    return {**state, "reviews": {"7": [{**approval, **change} for change in changes]}}


def pull(state, **change):
    (merge, (merged,)) = next(iter(state["merged"].items()))
    return {**state, "merged": {merge: [{**merged, **change}]}}


NO_APPROVAL = "Missing human approval of the final revision"
NO_RELEASE = "Expected one merged release PR"
FORGED = {
    "unapproved": (lambda s: reviews(s), NO_APPROVAL),
    "approved an older revision": (lambda s: reviews(s, {"commit_id": "0" * 40}), NO_APPROVAL),
    "approved by an outsider": (lambda s: reviews(s, {"author_association": "NONE"}), NO_APPROVAL),
    "approved by a bot": (lambda s: reviews(s, {"user": {"type": "Bot", "id": 2}}), NO_APPROVAL),
    "approval withdrawn": (lambda s: reviews(s, {}, {"state": "CHANGES_REQUESTED"}), NO_APPROVAL),
    "approval of another pull request": (
        lambda s: {**s, "reviews": {"8": s["reviews"]["7"]}},
        NO_APPROVAL,
    ),
    "opened by a person": (lambda s: pull(s, user={"login": "person"}), NO_RELEASE),
    "not merged": (lambda s: pull(s, merged_at=None), NO_RELEASE),
    "merged as another commit": (lambda s: pull(s, merge_commit_sha="0" * 40), NO_RELEASE),
    "not a release merge": (lambda s: {**s, "merged": {}}, NO_RELEASE),
}


@pytest.mark.parametrize("case", FORGED)
def test_no_tag_without_an_approved_release_merge(flow, case):
    git, commit, operation = flow
    forge, message = FORGED[case]
    _, reviewed = release_merge(git, commit)
    result, planned = operation("plan", forge(reviewed))
    refused(result, message)
    assert planned == {}


def test_a_later_comment_keeps_the_approval(flow):
    git, commit, operation = flow
    _, reviewed = release_merge(git, commit)
    result, planned = operation("plan", reviews(reviewed, {}, {"state": "COMMENTED"}))
    assert result.returncode == 0, result.stderr
    assert planned == {"operation": "tag", "tag": "v0.13.1"}


def test_no_tag_for_a_release_merged_with_two_parents(flow):
    git, commit, operation = flow
    _, reviewed = release_merge(git, commit, parents=2)
    result, planned = operation("plan", reviewed)
    refused(result, "Expected a squash merge")
    assert planned == {}


@pytest.mark.parametrize(
    "run",
    [
        None,
        {"status": "failure"},
        {"workflow": "ci.yaml"},
        {"event": "workflow_dispatch"},
        {"headBranch": "main"},
    ],
)
def test_plan_waits_while_the_tagged_release_is_unpublished(flow, run):
    git, commit, operation = flow
    merge, reviewed = release_merge(git, commit)
    git("tag", "v0.13.1", merge)
    commit("later change", [FEATURE])
    runs = [] if run is None else [{"commit": merge, "headBranch": "v0.13.1", **run}]
    result, planned = operation("plan", {**reviewed, "latest": "v0.13.1", "runs": runs})
    assert result.returncode == 0, result.stderr
    assert planned == {}
    assert "Waiting for verified publication of v0.13.1" in result.stdout


def test_plan_stops_when_the_tag_names_another_commit(flow):
    git, commit, operation = flow
    _, reviewed = release_merge(git, commit)
    git("tag", "v0.13.1", commit("later change", [FEATURE]))
    result, planned = operation("plan", reviewed)
    refused(result)
    assert planned == {}


@pytest.mark.parametrize(("latest", "proposed"), [("v0.13.1", True), ("v0.13.0", False)])
def test_plan_resumes_only_after_the_release_is_published(flow, latest, proposed):
    git, commit, operation = flow
    merge, reviewed = release_merge(git, commit)
    git("tag", "v0.13.1", merge)
    commit("later change", [FEATURE])
    state = {**reviewed, "latest": latest, "runs": [{"commit": merge, "headBranch": "v0.13.1"}]}
    result, planned = operation("plan", state)
    if proposed:
        assert result.returncode == 0, result.stderr
        assert planned == {"pr": "", "operation": "propose", "tag": "v0.14.0"}
    else:
        refused(result)
        assert planned == {}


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
    if accepted:
        assert result.returncode == 0, result.stderr
    else:
        refused(result)


def test_publication_refuses_a_tag_on_an_ordinary_commit(flow):
    _, commit, operation = flow
    sha = commit("fix", [FIX])
    env = operation.env({"releases": ["v0.13.0"]}, sha, GITHUB_REF_NAME="v0.13.1")
    result = run_step(APPROVE, env, CONTEXT.__getitem__, cwd=None)
    refused(result, NO_RELEASE)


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


def test_only_a_manual_dispatch_starts_a_deployment():
    assert set(workflow("deploy.yaml")["on"]) == {"workflow_dispatch"}
    for name in ("release.yaml", "release-pr.yaml"):
        text = (SOURCE / ".github/workflows" / name).read_text()
        assert "deploy.yaml" not in text
        assert "gh workflow run" not in text
