# SPDX-License-Identifier: Apache-2.0
"""The version check, the Git hooks and the title check of the shared toolchain."""

import os
import re
import shutil
import subprocess
import tomllib
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]
TASKS = tomllib.loads((ROOT / "mise.toml").read_text())["tasks"]
TITLE_WORKFLOW = ROOT / ".github/workflows/commit-lint.yaml"

PINS = tomllib.loads((ROOT / "mise.toml").read_text())["tools"]

# The files of the project that these tests copy or read.
HOOK_FILES = ("hk.pkl", "dprint.json", ".rumdl.toml", "cog.toml", "site/.rumdl.toml")

# What each tool reports and what each project file asks for, when they agree.
AGREED = {
    "bun": "1.3.14",
    "go": "1.26.12",
    "gorules": "1.26.12",
    "pnpm": "11.28.9",
    "golangci-lint": "2.11.4",
    "hk-import": "2.18.0",
}


def key(name):
    """A tool name as a TOML key: bare when TOML allows it, quoted otherwise."""
    return name if re.fullmatch(r"[A-Za-z0-9_-]+", name) else f'"{name}"'


def version_check(directory, without=None, locked=True, **declared):
    """Run the body of `tools:check` in `directory` with stub tools that report `AGREED`.

    `declared` changes what one project file asks for. `without` removes one pin.
    With `locked` false, the lock lists no tool.
    """
    asked = AGREED | {name.replace("_", "-"): value for name, value in declared.items()}
    stubs = directory / "stubs"
    stubs.mkdir()
    for name, output in {
        "bun": AGREED["bun"],
        "go": f"go{AGREED['go']}",
        "pnpm": AGREED["pnpm"],
        "golangci-lint": AGREED["golangci-lint"],
        "hk": f"hk {AGREED['hk-import']}",
    }.items():
        (stubs / name).write_text(f"#!/bin/sh\necho '{output}'\n")
        (stubs / name).chmod(0o755)
    pins = "".join(
        f'{key(name)} = "{version}"\n' for name, version in PINS.items() if name != without
    )
    lock = "".join(
        f'[[tools.{key(name)}]]\nversion = "{version}"\n\n' for name, version in PINS.items()
    )
    # The imports keep their form and take the version of the case, so a new hk release
    # in the project changes no result here.
    imports = re.sub(
        r"(/v|hk@)\d+\.\d+\.\d+", rf"\g<1>{asked['hk-import']}", (ROOT / "hk.pkl").read_text()
    )
    for path, text in {
        "site/.bun-version": asked["bun"],
        "go.mod": f"module example\n\ngo {asked['go']}\n",
        "gorules/go.mod": f"module rules\n\ngo {asked['gorules']}\n",
        "web/package.json": f'{{"packageManager": "pnpm@{asked["pnpm"]}"}}\n',
        ".custom-gcl.yml": f"version: v{asked['golangci-lint']}\n",
        "hk.pkl": imports,
        "mise.toml": f"[env]\nA = 1\n\n[tools]\n{pins}\n[tasks.build]\nnode = 1\n",
        "mise.lock": lock if locked else "# empty\n",
    }.items():
        (directory / path).parent.mkdir(parents=True, exist_ok=True)
        (directory / path).write_text(text + ("" if text.endswith("\n") else "\n"))
    return subprocess.run(
        ["bash", "-c", TASKS["tools:check"]["run"]],
        cwd=directory,
        env=os.environ | {"PATH": f"{stubs}{os.pathsep}{os.environ['PATH']}"},
        capture_output=True,
        text=True,
    )


def test_version_check_passes_when_every_declaration_agrees(tmp_path):
    run = version_check(tmp_path)
    assert (run.returncode, run.stderr) == (0, "")


@pytest.mark.parametrize(
    ("declared", "tool", "source"),
    [
        ({"bun": "1.3.15"}, "Bun", "site/.bun-version"),
        ({"go": "1.27.5"}, "Go", "go.mod"),
        ({"gorules": "1.27.5"}, "Go", "gorules/go.mod"),
        ({"pnpm": "12.0.0"}, "pnpm", "web/package.json"),
        ({"golangci_lint": "2.12.0"}, "golangci-lint", ".custom-gcl.yml"),
        ({"hk_import": "2.19.0"}, "hk", "hk.pkl"),
    ],
)
def test_version_check_names_the_conflict(tmp_path, declared, tool, source):
    run = version_check(tmp_path, **declared)
    (asked,) = declared.values()
    assert run.returncode == 1
    (line,) = run.stderr.splitlines()
    assert line.startswith(f"tools:check: {tool} ")
    assert asked in line
    assert source in line


def test_version_check_reports_every_conflict_of_one_run(tmp_path):
    run = version_check(tmp_path, bun="1.3.15", pnpm="12.0.0")
    assert run.returncode == 1
    assert len(run.stderr.splitlines()) == 2


@pytest.mark.parametrize("tool", sorted(PINS))
def test_version_check_fails_on_a_missing_pin(tmp_path, tool):
    run = version_check(tmp_path, without=tool)
    assert run.returncode == 1
    assert run.stderr.splitlines() == [f"tools:check: mise.toml pins no {tool}"]


def test_version_check_fails_when_the_lock_lists_no_tool(tmp_path):
    run = version_check(tmp_path, locked=False)
    assert run.returncode == 1
    assert run.stderr.splitlines() == ["tools:check: mise.lock lists no tool"]


@pytest.mark.parametrize(
    ("tool", "command", "pinned"),
    [
        ("go", ["go", "env", "GOVERSION"], f"go{PINS['go']}"),
        ("node", ["node", "--version"], f"v{PINS['node']}"),
    ],
)
def test_project_pin_wins_over_a_newer_tool_of_the_host(tmp_path, tool, command, pinned):
    (tmp_path / tool).write_text("#!/bin/sh\necho 99.0.0-host\n")
    (tmp_path / tool).chmod(0o755)
    run = subprocess.run(
        ["mise", "exec", "--", *command],
        cwd=ROOT,
        env=os.environ
        | {
            "PATH": f"{tmp_path}{os.pathsep}{os.environ['PATH']}",
            # A pin of the contributor's own configuration must not stand in for the project's.
            "MISE_GLOBAL_CONFIG_FILE": str(tmp_path / "no-global-config.toml"),
        },
        capture_output=True,
        text=True,
    )
    assert (run.returncode, run.stdout.strip()) == (0, pinned), run.stderr


def test_project_command_does_not_let_go_download_a_toolchain(tmp_path):
    run = subprocess.run(
        ["mise", "exec", "--", "go", "env", "GOTOOLCHAIN"],
        cwd=ROOT,
        env=os.environ
        | {
            "GOTOOLCHAIN": "auto",
            "MISE_GLOBAL_CONFIG_FILE": str(tmp_path / "no-global-config.toml"),
        },
        capture_output=True,
        text=True,
    )
    assert (run.returncode, run.stdout.strip()) == (0, "local"), run.stderr


def test_setup_checks_the_versions_before_it_installs_the_hooks():
    assert TASKS["setup"]["depends"] == ["tools:check"]


class Repository:
    def __init__(self, path, log):
        self.path, self.log = path, log

    def git(self, *args):
        run = subprocess.run(
            ["git", *args], cwd=self.path, check=True, capture_output=True, text=True
        )
        return run.stdout

    def calls(self):
        return self.log.read_text().splitlines() if self.log.exists() else []


@pytest.fixture
def hooked(tmp_path, monkeypatch):
    """A repository with the project's hook configuration and a `mise` that records its calls."""
    for name in ("GIT_DIR", "GIT_INDEX_FILE", "GIT_WORK_TREE"):
        monkeypatch.delenv(name, raising=False)
    monkeypatch.setenv("GIT_CONFIG_GLOBAL", os.devnull)
    monkeypatch.setenv("GIT_CONFIG_NOSYSTEM", "1")
    # The hook must find the real tools, so the test resolves them before the stub hides `mise`.
    for tool in ("hk", "rumdl", "dprint", "cog", "git"):
        assert shutil.which(tool), tool
    stubs = tmp_path / "stubs"
    stubs.mkdir()
    (stubs / "mise").write_text(f'#!/bin/sh\necho "$*" >> "{tmp_path}/mise-calls"\n')
    (stubs / "mise").chmod(0o755)
    monkeypatch.setenv("PATH", f"{stubs}{os.pathsep}{os.environ['PATH']}")
    repo = tmp_path / "repo"
    repo.mkdir()
    for name in (*HOOK_FILES, "scripts/pyproject.toml", "scripts/uv.lock"):
        (repo / name).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy(ROOT / name, repo / name)
    (repo / ".gitignore").write_text(".venv/\n")

    repo = Repository(repo, tmp_path / "mise-calls")
    repo.git("init", "-q", "-b", "main")
    repo.git("config", "user.email", "test@example.com")
    repo.git("config", "user.name", "Test")
    repo.git("add", "-A")
    repo.git("commit", "-qm", "chore: base")
    return repo


def hook(repo, *args):
    return subprocess.run(["hk", "run", *args], cwd=repo.path, capture_output=True, text=True)


@pytest.mark.parametrize(
    ("path", "malformed", "repaired"),
    [
        ("notes.md", "# Notes\n\n\n\ntext\n", "# Notes\n\ntext\n"),
        ("site/page.md", "# Page\n\n\n\ntext\n", "# Page\n\ntext\n"),
        ("data.json", '{"a":    1}\n', '{ "a": 1 }\n'),
        ("data.toml", "a   =   1\n", "a = 1\n"),
        ("config.yaml", "a:    1\n", "a: 1\n"),
        (
            "api/a.proto",
            'syntax = "proto3";\nmessage   A {}\n',
            'syntax = "proto3";\n\nmessage A {}\n',
        ),
        ("scripts/tool.py", "x = [1,2]\n", "x = [1, 2]\n"),
        ("scripts/tool.py", "import os\n", "VALUE = 1\n"),
    ],
)
def test_hook_checks_the_staged_content_and_keeps_both_diffs(hooked, path, malformed, repaired):
    (hooked.path / path).parent.mkdir(parents=True, exist_ok=True)
    (hooked.path / path).write_text(malformed)
    hooked.git("add", path)
    (hooked.path / path).write_text(repaired)
    before = (hooked.git("diff", "--cached"), hooked.git("diff"))
    assert before[1], "the repair must be an unstaged diff"

    assert hook(hooked, "pre-commit").returncode != 0
    assert (hooked.git("diff", "--cached"), hooked.git("diff")) == before

    hooked.git("add", path)
    assert hook(hooked, "pre-commit").returncode == 0


def test_hook_skips_openspec_validation_for_an_unrelated_change(hooked):
    (hooked.path / "notes.md").write_text("# Notes\n\ntext\n")
    hooked.git("add", "notes.md")
    assert hook(hooked, "pre-commit").returncode == 0
    assert hooked.calls() == []


def test_hook_validates_openspec_for_a_change_under_openspec(hooked):
    (hooked.path / "openspec").mkdir()
    (hooked.path / "openspec/notes.md").write_text("# Notes\n\ntext\n")
    hooked.git("add", "openspec/notes.md")
    assert hook(hooked, "pre-commit").returncode == 0
    assert hooked.calls() == ["run lint:specs"]


SUBJECTS = [
    ("fix(build): name the conflict", True),
    ("deps: update the hook manager", True),
    ("Update some things", False),
]


@pytest.mark.parametrize(("subject", "valid"), [*SUBJECTS, ("Merge branch 'main' into work", True)])
def test_message_hook_applies_the_project_policy(hooked, subject, valid):
    (hooked.path / "message").write_text(f"{subject}\n\nA body line.\n")
    assert (hook(hooked, "commit-msg", "message").returncode == 0) == valid


def title_workflow(query):
    return subprocess.check_output(["yq", query, TITLE_WORKFLOW], text=True).strip()


@pytest.mark.parametrize(("title", "valid"), SUBJECTS)
def test_title_step_applies_the_same_policy(hooked, title, valid):
    step = title_workflow(".jobs.commit-lint.steps[] | select(.env.PR_TITLE) | .run")
    run = subprocess.run(
        ["bash", "-euo", "pipefail", "-c", step],
        cwd=hooked.path,
        env=os.environ | {"PR_TITLE": title},
        capture_output=True,
        text=True,
    )
    assert (run.returncode == 0) == valid, run.stderr


def test_title_check_runs_again_when_a_title_changes():
    # Branch protection asks for the check by this name, so a rename would leave it pending.
    assert title_workflow(".jobs.commit-lint.name") == "Conventional Commit (PR title)"
    assert "edited" in title_workflow(".on.pull_request.types[]").splitlines()
    assert (
        title_workflow(".jobs.commit-lint.steps[] | select(.env.PR_TITLE) | .env.PR_TITLE")
        == "${{ github.event.pull_request.title }}"
    )
