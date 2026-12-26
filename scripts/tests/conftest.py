# SPDX-License-Identifier: Apache-2.0
import os
import shutil
import subprocess

import pytest

from tests.support import SOURCE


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
        for kind, body in notes:
            count = len(list((tmp_path / ".changes").rglob("*.yaml")))
            (tmp_path / f".changes/unreleased/{kind}-{count}.yaml").write_text(
                f"kind: {kind}\nbody: {body}\ntime: 2026-12-21T21:23:55.39663{count}-05:00\n"
            )
        git("add", "-A")
        git("commit", "-q", "--allow-empty", "-m", message)
        return git("rev-parse", "HEAD")

    return git, commit
