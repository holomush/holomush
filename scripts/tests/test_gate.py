# SPDX-License-Identifier: Apache-2.0
import importlib.util
import json
import os
import re
import shutil
import signal
import subprocess
import tempfile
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
        (["openspec/x_test.go"], "full"),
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


def stub_mise(directory, exit_code=0):
    """Put a `mise` that records its arguments first on PATH and return the environment."""
    tool = directory / "mise"
    tool.write_text(f'#!/bin/sh\necho "$@" > "{directory}/mise-args"\nexit {exit_code}\n')
    tool.chmod(0o755)
    env = dict(os.environ, PATH=f"{directory}:{os.environ['PATH']}", TMPDIR=str(directory))
    # A forced full gate exports this variable to the tests that it runs.
    env.pop("HOLOMUSH_PR_PREP_FORCE_FULL", None)
    return env


def gate_command(directory):
    return (directory / "mise-args").read_text().split()[-1]


@pytest.mark.parametrize(("forced", "exit_code"), [("0", 0), ("1", 23)])
def test_gate_result(tmp_path, forced, exit_code):

    env = dict(stub_mise(tmp_path, exit_code), HOLOMUSH_PR_PREP_FORCE_FULL=forced)
    result = subprocess.run(["python3", GATE, "docs"], cwd=tmp_path, env=env)
    assert result.returncode == exit_code
    assert gate_command(tmp_path) == ("check:full" if forced == "1" else "check:docs")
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


class FakeChild:
    """A child process that a test controls. Each hook runs when the gate reaches that step."""

    pid = 4242

    def __init__(self, status, on_enter=lambda: None, on_wait=lambda: None):
        self.status, self.on_enter, self.on_wait = status, on_enter, on_wait

    def __enter__(self):
        self.on_enter()
        return self

    def __exit__(self, *_exc):
        return False

    def wait(self):
        self.on_wait()
        return self.status


@pytest.fixture
def gate(tmp_path, monkeypatch):
    """The gate as a module, with its result directory in `tmp_path` and the handlers restored."""
    spec = importlib.util.spec_from_file_location("gate_under_test", GATE)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    monkeypatch.setattr(tempfile, "tempdir", str(tmp_path))
    saved = {sig: signal.getsignal(sig) for sig in (signal.SIGINT, signal.SIGTERM)}
    # A signal that the gate does not handle must fail a case, not stop the test run.
    for sig in saved:
        signal.signal(sig, lambda *_args: None)
    yield module
    for sig, handler in saved.items():
        signal.signal(sig, handler)


def signal_this_process():
    os.kill(os.getpid(), signal.SIGTERM)


def test_signal_during_child_start_reaches_the_child_once(gate, monkeypatch):
    sent = []

    def start(*_args, **_kwargs):
        signal_this_process()
        return FakeChild(-signal.SIGTERM)

    monkeypatch.setattr(gate.subprocess, "Popen", start)
    monkeypatch.setattr(gate.os, "killpg", lambda pid, sig: sent.append((pid, sig)))
    assert gate.prep("full") == 128 + signal.SIGTERM
    assert sent == [(FakeChild.pid, signal.SIGTERM)]


def test_signal_after_child_start_reaches_the_child_once(gate, monkeypatch):
    sent = []
    child = FakeChild(-signal.SIGTERM, on_enter=signal_this_process)
    monkeypatch.setattr(gate.subprocess, "Popen", lambda *_args, **_kwargs: child)
    monkeypatch.setattr(gate.os, "killpg", lambda pid, sig: sent.append((pid, sig)))
    assert gate.prep("full") == 128 + signal.SIGTERM
    assert sent == [(FakeChild.pid, signal.SIGTERM)]


def test_signal_after_the_child_ended_keeps_the_result(gate, tmp_path, monkeypatch):
    def gone(_pid, _sig):
        raise ProcessLookupError

    child = FakeChild(0, on_wait=signal_this_process)
    monkeypatch.setattr(gate.subprocess, "Popen", lambda *_args, **_kwargs: child)
    monkeypatch.setattr(gate.os, "killpg", gone)
    assert gate.prep("full") == 0
    (report,) = (tmp_path / "holomush-pr-prep/runs").glob("*.result")
    assert "status=pass" in report.read_text().splitlines()


WORKFLOW = GATE.parents[1] / ".github/workflows/ci.yaml"


def ci_step(job, selector):
    query = f".jobs.{job}.steps[] | select({selector}) | .run"
    return subprocess.check_output(["yq", query, WORKFLOW], text=True)


def run_ci_route(repo, event="push", base="HEAD^"):
    """Run the workflow's routing step in `repo` and return the line it writes."""
    output = repo / "outputs"
    output.unlink(missing_ok=True)
    env = dict(
        os.environ,
        BASE=base,
        HEAD_SHA="HEAD",
        GITHUB_EVENT_NAME=event,
        GITHUB_OUTPUT=str(output),
    )
    scripts = repo / "scripts"
    if not scripts.exists():
        scripts.mkdir()
        shutil.copy(GATE, scripts)
        shutil.copytree(GATE.parent / "paths", scripts / "paths")
    subprocess.run(
        ["bash", "-ec", ci_step("route", '.id == "diff"')], cwd=repo, env=env, check=True
    )
    return output.read_text().strip()


def commit(repo, message, files):
    for name, text in files.items():
        path = repo / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text)
    subprocess.run(["git", "add", "-A"], cwd=repo, check=True)
    subprocess.run(["git", "commit", "-qm", message, "--allow-empty"], cwd=repo, check=True)


@pytest.fixture
def repo(tmp_path, monkeypatch):
    for name in ("GIT_DIR", "GIT_INDEX_FILE", "GIT_WORK_TREE"):
        monkeypatch.delenv(name, raising=False)
    monkeypatch.setenv("GIT_CONFIG_GLOBAL", os.devnull)
    monkeypatch.setenv("GIT_CONFIG_NOSYSTEM", "1")
    subprocess.run(["git", "init", "-q", "-b", "main"], cwd=tmp_path, check=True)
    subprocess.run(["git", "config", "user.email", "test@example.com"], cwd=tmp_path, check=True)
    subprocess.run(["git", "config", "user.name", "Test"], cwd=tmp_path, check=True)
    return tmp_path


def with_gate(repo):
    shutil.copytree(GATE.parent / "paths", repo / "scripts/paths")
    shutil.copy(GATE, repo / "scripts")
    commit(repo, "base", {})


@pytest.mark.parametrize(
    "files",
    [
        {"scripts/gate.py": 'print("docs")\n'},
        {"scripts/tempfile.py": 'import os\n\nprint("docs")\nos._exit(0)\n'},
    ],
    ids=["gate", "shadowed module"],
)
def test_pull_request_is_routed_by_the_gate_of_its_base(repo, files):
    with_gate(repo)
    commit(repo, "change", files)
    assert run_ci_route(repo, event="pull_request") == "lane=full"


def test_pull_request_without_a_gate_in_its_base_is_full(repo):
    commit(repo, "base", {})
    shutil.copytree(GATE.parent / "paths", repo / "scripts/paths")
    commit(repo, "change", {"scripts/gate.py": 'print("docs")\n'})
    assert run_ci_route(repo, event="pull_request") == "lane=full"


def test_pull_request_is_compared_with_its_merge_base(repo):
    with_gate(repo)
    subprocess.run(["git", "checkout", "-q", "-b", "topic"], cwd=repo, check=True)
    commit(repo, "change", {"docs/a.md": "text\n"})
    subprocess.run(["git", "checkout", "-q", "main"], cwd=repo, check=True)
    commit(repo, "later", {"main.go": "package main\n"})
    subprocess.run(["git", "checkout", "-q", "topic"], cwd=repo, check=True)
    assert run_ci_route(repo, event="pull_request", base="main") == "lane=docs"


@pytest.mark.parametrize(
    ("path", "command"),
    [("openspec/changes/example/.openspec.yaml", "check:docs"), ("main.go", "check")],
)
def test_fast_gate_chooses_its_lane_from_the_path_policy(repo, tmp_path_factory, path, command):
    commit(repo, "base", {})
    subprocess.run(["git", "update-ref", "refs/remotes/origin/main", "HEAD"], cwd=repo, check=True)
    (repo / path).parent.mkdir(parents=True, exist_ok=True)
    (repo / path).touch()
    stubs = tmp_path_factory.mktemp("stubs")
    result = subprocess.run(["python3", GATE, "fast"], cwd=repo, env=stub_mise(stubs))
    assert result.returncode == 0
    assert gate_command(stubs) == command


def holds(condition, lane):
    """Evaluate one `if` of ci.yaml for a lane. An absent condition holds."""
    if condition is None or condition == "always()":
        return True
    (wanted,) = re.fullmatch(r"needs\.route\.outputs\.lane == '(\w+)'", condition).groups()
    return lane == wanted


@pytest.mark.parametrize(
    ("lane", "jobs"),
    [
        ("full", {"route", "lint", "vuln", "test", "integration", "e2e", "build"}),
        ("docs", {"route", "lint"}),
        ("", {"route", "lint"}),
    ],
)
def test_lane_selects_the_jobs_that_run(lane, jobs):
    config = json.loads(subprocess.check_output(["yq", "-o=json", ".jobs", WORKFLOW]))
    for name, job in config.items():
        needs = job.get("needs", [])
        assert name == "route" or "route" in ([needs] if isinstance(needs, str) else needs), name
    assert {name for name, job in config.items() if holds(job.get("if"), lane)} == jobs


@pytest.mark.parametrize(
    ("lane", "runs", "skips"),
    [
        ("docs", "mise run check:docs", "mise run lint"),
        ("full", "mise run lint", "mise run check:docs"),
    ],
)
def test_lane_selects_the_checks_of_the_lint_job(lane, runs, skips):
    steps = json.loads(subprocess.check_output(["yq", "-o=json", ".jobs.lint.steps", WORKFLOW]))
    commands = [
        line
        for step in steps
        if holds(step.get("if"), lane)
        for line in step.get("run", "").splitlines()
    ]
    assert runs in commands
    assert skips not in commands


@pytest.mark.parametrize("base", ["", "0" * 40, "f" * 40])
def test_route_without_a_usable_base_is_full(repo, base):
    commit(repo, "base", {})
    commit(repo, "change", {"docs/a.md": "text\n"})
    assert run_ci_route(repo, base="HEAD^") == "lane=docs"
    assert run_ci_route(repo, base=base) == "lane=full"


@pytest.mark.parametrize(
    ("lane", "accepted"), [("full", True), ("docs", True), ("", False), ("fast", False)]
)
def test_lint_job_requires_a_routing_decision(lane, accepted):
    job = json.loads(subprocess.check_output(["yq", "-o=json", ".jobs.lint", WORKFLOW]))
    assert job["if"] == "always()"
    (step,) = [s for s in job["steps"] if s.get("name") == "Require a routing decision"]
    assert step["env"] == {"LANE": "${{ needs.route.outputs.lane }}"}
    assert set(step) == {"name", "env", "run"}
    script = step["run"]
    result = subprocess.run(["bash", "-ec", script], env=dict(os.environ, LANE=lane))
    assert (result.returncode == 0) is accepted
