# SPDX-License-Identifier: Apache-2.0
import hashlib
import json
import os
import shutil
import subprocess
from pathlib import Path

import pytest

import release


def test_archives(tmp_path):
    records = []
    for system in ("linux", "darwin"):
        for arch in ("amd64", "arm64"):
            archive = tmp_path / f"holomush_1.2.3_{system}_{arch}.tar.gz"
            archive.write_bytes(archive.name.encode())
            records.append(f"{hashlib.sha256(archive.read_bytes()).hexdigest()}  {archive.name}")
    (tmp_path / "checksums.txt").write_text("\n".join(records))
    release.archives(tmp_path, "1.2.3")
    archive.write_bytes(b"tampered")
    with pytest.raises(ValueError):
        release.archives(tmp_path, "1.2.3")
    archive.unlink()
    with pytest.raises(ValueError):
        release.archives(tmp_path, "1.2.3")


@pytest.mark.parametrize("tag", ["main", "v1.2", "v01.1.0", "v1.0.0-rc1", "v1.0.0; id"])
def test_invalid_deployment_tag(tag):
    with pytest.raises(ValueError):
        release.verify(tag)


def test_release_identity():
    pr = {
        "user": {"login": "release[bot]"},
        "base": {"ref": "main"},
        "head": {"ref": "automation/release", "repo": {"full_name": "holomush/holomush"}},
    }
    assert release.owned(pr, "release[bot]")
    assert not release.owned(pr, "other[bot]")
    pr["head"]["repo"]["full_name"] = "fork/holomush"
    assert not release.owned(pr, "release[bot]")


@pytest.mark.parametrize(
    "path", ["compose.prod.yaml", ".github/workflows/deploy.yaml", ".goreleaser.yaml"]
)
def test_operational_change_requires_note_or_reason(tmp_path, monkeypatch, path):
    monkeypatch.chdir(tmp_path)
    event = tmp_path / "event.json"
    monkeypatch.setenv("GITHUB_EVENT_PATH", str(event))
    event.write_text(json.dumps({"pull_request": {"body": ""}}))
    monkeypatch.setattr(release, "fragments", lambda ref: set())

    def git(*args):
        subprocess.run(["git", *args], check=True)

    git("init", "-q")
    git("config", "user.name", "Test")
    git("config", "user.email", "test@example.com")
    git("commit", "--allow-empty", "-qm", "base")
    change = tmp_path / path
    change.parent.mkdir(parents=True, exist_ok=True)
    change.touch()
    git("add", ".")
    git("commit", "-qm", "operator change")
    with pytest.raises(ValueError, match="Add a note"):
        release.policy("HEAD^", "HEAD")
    event.write_text(json.dumps({"pull_request": {"body": "No release impact: format only"}}))
    release.policy("HEAD^", "HEAD")


@pytest.mark.parametrize(
    "change",
    [
        {"user": {"login": "person"}},
        {"base": {"ref": "release"}},
        {"head": {"ref": "automation/other", "repo": {"full_name": "holomush/holomush"}}},
        {"head": {"ref": "automation/release", "repo": None}},
    ],
)
def test_release_identity_rejects_another_author_base_or_branch(change):
    pr = {
        "user": {"login": "release[bot]"},
        "base": {"ref": "main"},
        "head": {"ref": "automation/release", "repo": {"full_name": "holomush/holomush"}},
    }
    assert not release.owned(pr | change, "release[bot]")


def test_release_identity_requires_an_app_login():
    pr = {
        "user": {"login": "person"},
        "base": {"ref": "main"},
        "head": {"ref": "automation/release", "repo": {"full_name": "holomush/holomush"}},
    }
    assert not release.owned(pr, "person")


SOURCE = Path(release.__file__).resolve().parents[1]


@pytest.fixture
def history(tmp_path, monkeypatch):
    """A disposable repository that holds this repository's release configuration."""
    monkeypatch.chdir(tmp_path)
    # Keep the caller's Git configuration and hook environment out of the repository.
    monkeypatch.setenv("GIT_CONFIG_GLOBAL", os.devnull)
    monkeypatch.setenv("GIT_CONFIG_NOSYSTEM", "1")
    for name in ("GIT_DIR", "GIT_INDEX_FILE", "GIT_WORK_TREE"):
        monkeypatch.delenv(name, raising=False)

    def git(*args):
        return subprocess.check_output(["git", *args], text=True).strip()

    git("init", "-q", "-b", "main")
    git("config", "user.name", "Test")
    git("config", "user.email", "test@example.com")
    for name in (".changie.yaml", ".changes/header.tpl.md", ".changes/v0.13.0.md", "CHANGELOG.md"):
        target = tmp_path / name
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy(SOURCE / name, target)
    (tmp_path / ".changes/unreleased").mkdir()
    (tmp_path / ".changes/unreleased/.gitkeep").touch()

    def commit(message, notes=()):
        for index, (kind, body) in enumerate(notes):
            (tmp_path / f".changes/unreleased/{kind}-{index}.yaml").write_text(
                f"kind: {kind}\nbody: {body}\ntime: 2026-12-21T21:23:55.39663{index}-05:00\n"
            )
        git("add", "-A")
        git("commit", "-qm", message)
        return git("rev-parse", "HEAD")

    return git, commit


def generated(git):
    """Prepare the release the way the release PR does, without release.candidate."""
    release.run("changie", "batch", "auto")
    release.run("changie", "merge")
    git("add", "-A")
    git("commit", "-qm", "release")
    return git("rev-parse", "HEAD^{tree}")


def test_candidate_accepts_only_the_generated_release(history, tmp_path):
    git, commit = history
    base = commit("fix", [("Fixes", "A repaired command.")])
    tree = generated(git)
    assert release.candidate(base, tree=tree) == ("v0.13.1", tree)

    (tmp_path / "unrelated.txt").write_text("extra")
    git("add", "-A")
    git("commit", "-qm", "unrelated file")
    with pytest.raises(ValueError, match="Release differs"):
        release.candidate(base, tree=git("rev-parse", "HEAD^{tree}"))


def test_candidate_refuses_a_release_with_no_notes(history):
    _, commit = history
    base = commit("no notes")
    with pytest.raises(subprocess.CalledProcessError) as refused:
        release.candidate(base)
    assert refused.value.cmd[:2] == ("changie", "batch")


def test_candidate_keeps_a_fix_when_a_feature_raises_the_version(history):
    git, commit = history
    base = commit("feature", [("Fixes", "A repaired command."), ("Features", "A new command.")])
    tag, tree = release.candidate(base)
    assert tag == "v0.14.0"
    notes = git("show", f"{tree}:.changes/v0.14.0.md")
    assert "A repaired command." in notes
    assert "A new command." in notes
    assert git("ls-tree", "-r", "--name-only", tree, "--", ".changes/unreleased/") == (
        ".changes/unreleased/.gitkeep"
    )
