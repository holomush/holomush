# SPDX-License-Identifier: Apache-2.0
import os
import shutil
import subprocess
from pathlib import Path

import pytest

GATE = Path(__file__).resolve().parents[1] / "gate.py"


@pytest.mark.parametrize(
    ("paths", "expected"),
    [
        ([], "full"),
        (["site/a.md", "docs/how to.md"], "docs"),
        (["docs/CODEOWNERS"], "full"),
        (["main.go", "docs/how.md"], "full"),
        (["openspec/changes/example/.openspec.yaml"], "docs"),
    ],
)
def test_route(tmp_path, paths, expected):
    def git(*args):
        subprocess.run(["git", *args], cwd=tmp_path, check=True)

    git("init", "-q")
    git("config", "user.email", "test@example.com")
    git("config", "user.name", "Test")
    git("commit", "-qm", "base", "--allow-empty")
    for name in paths:
        path = tmp_path / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.touch()
    git("add", ".")
    git("commit", "-qm", "changes", "--allow-empty")
    result = subprocess.check_output(["python3", GATE, "route", "HEAD^", "HEAD"], cwd=tmp_path)
    assert result.strip().decode() == expected
    assert run_ci_route(tmp_path) == f"lane={expected}"
    if "main.go" in paths:
        git("mv", "main.go", "docs/a.md")
        git("commit", "-qm", "rename")
        assert (
            subprocess.check_output(
                ["python3", GATE, "route", "HEAD^", "HEAD"], cwd=tmp_path
            ).strip()
            == b"full"
        )


@pytest.mark.parametrize(("forced", "exit_code"), [("0", 0), ("1", 23)])
def test_gate_result(tmp_path, forced, exit_code):

    tool = tmp_path / "mise"
    tool.write_text(f"#!/bin/sh\nexit {exit_code}\n")
    tool.chmod(0o755)
    env = dict(
        os.environ,
        PATH=f"{tmp_path}:{os.environ['PATH']}",
        TMPDIR=str(tmp_path),
        HOLOMUSH_PR_PREP_FORCE_FULL=forced,
    )
    result = subprocess.run(["python3", GATE, "docs"], cwd=tmp_path, env=env)
    assert result.returncode == exit_code
    (report,) = (tmp_path / "holomush-pr-prep/runs").glob("*.result")
    values = dict(line.split("=", 1) for line in report.read_text().splitlines())
    assert values["status"] == ("fail" if exit_code else "pass")
    assert int(values["exit"]) == exit_code
    assert values["lane"] == ("full" if forced == "1" else "docs")


def test_contention(tmp_path):
    import fcntl

    root = tmp_path / "holomush-pr-prep"
    root.mkdir()
    with (root / "lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        result = subprocess.run(
            ["python3", GATE, "full"], cwd=tmp_path, env=dict(os.environ, TMPDIR=str(tmp_path))
        )
        assert result.returncode == 75
        (report,) = (root / "runs").glob("*.result")
        assert "status=contention" in report.read_text().splitlines()


def test_interruption_releases_lock(tmp_path):
    import fcntl
    import signal

    tool = tmp_path / "mise"
    tool.write_text("#!/bin/sh\necho ready\nexec sleep 30\n")
    tool.chmod(0o755)
    env = dict(os.environ, PATH=f"{tmp_path}:{os.environ['PATH']}", TMPDIR=str(tmp_path))
    with subprocess.Popen(["python3", GATE, "full"], env=env, stdout=subprocess.PIPE) as proc:
        proc.stdout.readline()
        assert proc.stdout.readline().strip() == b"ready"
        proc.send_signal(signal.SIGTERM)
        assert proc.wait(timeout=5) == 128 + signal.SIGTERM
    root = tmp_path / "holomush-pr-prep"
    with (root / "lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    (report,) = (root / "runs").glob("*.result")
    assert "status=fail" in report.read_text().splitlines()


def run_ci_route(repo):
    """Run the workflow's routing step against the same Git comparison."""
    workflow = GATE.parents[1] / ".github/workflows/ci.yaml"
    script = subprocess.check_output(
        ["yq", '.jobs.route.steps[] | select(.id == "diff") | .run', workflow], text=True
    )
    output = repo / "outputs"
    env = dict(
        os.environ,
        BASE="HEAD^",
        HEAD_SHA="HEAD",
        GITHUB_EVENT_NAME="push",
        GITHUB_OUTPUT=str(output),
    )
    scripts = repo / "scripts"
    scripts.mkdir(exist_ok=True)
    shutil.copy(GATE, scripts)
    shutil.copytree(GATE.parent / "paths", scripts / "paths")
    subprocess.run(["bash", "-ec", script], cwd=repo, env=env, check=True)
    return output.read_text().strip()
