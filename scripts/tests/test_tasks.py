# SPDX-License-Identifier: Apache-2.0
"""Properties of the task definitions that a run of one command does not show."""

import os
import re
import subprocess
import tomllib
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]
TASKS = tomllib.loads((ROOT / "mise.toml").read_text())["tasks"]


def test_each_platform_set_of_the_plugins_has_one_build_task():
    builders = {
        name: task.get("env", {}).get("PLUGIN_PLATFORMS")
        for name, task in TASKS.items()
        if "build-plugins.sh" in str(task.get("run", ""))
    }
    assert builders == {"plugin:build:host": "host", "plugin:build:linux": "cross"}
    # The Linux build waits for the host build, so the two never write one
    # directory at the same time, and the complete build adds no run of its own.
    assert TASKS["plugin:build:linux"]["depends"] == ["plugin:build:host"]
    assert TASKS["plugin:build-all"] == {
        "description": TASKS["plugin:build-all"]["description"],
        "depends": ["plugin:build:linux"],
    }


@pytest.mark.parametrize(
    ("task", "stub"),
    [
        ("proto:check", "pkg/proto/a.pb.go"),
        ("web:generate:check", "web/src/lib/connect/a_pb.ts"),
    ],
)
@pytest.mark.parametrize("drift", ["none", "changed", "untracked"])
def test_generated_output_check_fails_on_drift(tmp_path, monkeypatch, task, stub, drift):
    for name in ("GIT_DIR", "GIT_INDEX_FILE", "GIT_WORK_TREE"):
        monkeypatch.delenv(name, raising=False)
    monkeypatch.setenv("GIT_CONFIG_GLOBAL", os.devnull)
    monkeypatch.setenv("GIT_CONFIG_NOSYSTEM", "1")

    def git(*args):
        subprocess.run(["git", *args], cwd=tmp_path, check=True)

    git("init", "-q")
    git("config", "user.email", "test@example.com")
    git("config", "user.name", "Test")
    (tmp_path / stub).parent.mkdir(parents=True)
    (tmp_path / stub).write_text("committed\n")
    git("add", "-A")
    git("commit", "-qm", "base")
    affected = stub
    if drift == "changed":
        (tmp_path / stub).write_text("regenerated\n")
    if drift == "untracked":
        affected = stub.replace("/a", "/new")
        (tmp_path / affected).write_text("new\n")
    result = subprocess.run(
        ["bash", "-c", TASKS[task]["run"]], cwd=tmp_path, capture_output=True, text=True
    )
    if drift == "none":
        assert result.returncode == 0
    else:
        assert result.returncode == 1
        assert affected in result.stderr


def test_docs_lane_runs_the_registry_guard():
    assert "test:registry" in TASKS["check:docs"]["depends"]
    command = re.search(r"go test (\S+) .*-run '([^']+)'", TASKS["test:registry"]["run"])
    assert command, TASKS["test:registry"]["run"]
    (package, pattern) = command.groups()
    names = pattern.split("|")
    assert "TestEveryRegistryInvariantHasBinding" in names
    source = "".join(path.read_text() for path in (ROOT / package).glob("*_test.go"))
    for name in names:
        assert re.search(rf"^func {name}\(", source, re.MULTILINE), name


def reached(task):
    """Every task that a run of `task` starts through `depends`."""
    found, queue = set(), [task]
    while queue:
        name = queue.pop()
        if name not in found and name in TASKS:
            found.add(name)
            queue.extend(TASKS[name].get("depends", []))
    return found


@pytest.mark.parametrize("gate", ["check", "check:full"])
def test_gate_runs_every_generated_output_check(gate):
    checks = {
        "proto:check",
        "web:generate:check",
        "generate:ebnf:check",
        "generate:schema:check",
        "generate:luabridge:check",
    }
    assert checks <= reached(gate)


@pytest.mark.parametrize(
    ("check", "generator"), [("proto:check", "proto"), ("web:generate:check", "web:generate")]
)
def test_generated_output_check_regenerates_first(check, generator):
    assert generator in TASKS[check]["depends"]
