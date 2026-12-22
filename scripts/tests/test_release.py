# SPDX-License-Identifier: Apache-2.0
import hashlib
import json
import subprocess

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
