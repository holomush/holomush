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

# The configuration files of the hooks, which the hook tests copy.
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


def version_check(directory, without=None, lock="full", bash="5.3.9", hk_pkl=None, **declared):
    """Run the body of `tools:check` in `directory` with stub tools that report `AGREED`.

    `declared` changes what one project file asks for. `without` removes one pin.
    `lock` is `full`, `empty` or `missing`. `bash` is the version of the first bash on PATH.
    `hk_pkl` replaces the hook configuration.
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
    # The task runs under sh. The bash that it asks for its version is this stub.
    major, minor = bash.split(".")[:2]
    (stubs / "bash").write_text(
        f"""#!/bin/sh
case "$2" in
*BASH_VERSINFO*) [ {int(major) * 100 + int(minor)} -ge 401 ] ;;
*) echo '{bash}' ;;
esac
"""
    )
    (stubs / "bash").chmod(0o755)
    pins = "".join(
        f'{key(name)} = "{version}"\n' for name, version in PINS.items() if name != without
    )
    locks = "".join(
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
        "hk.pkl": imports if hk_pkl is None else hk_pkl,
        "mise.toml": f"[env]\nA = 1\n\n[tools]\n{pins}\n[tasks.build]\nnode = 1\n",
        "mise.lock": {"full": locks, "empty": "# empty\n", "missing": None}[lock],
    }.items():
        if text is None:
            continue
        (directory / path).parent.mkdir(parents=True, exist_ok=True)
        (directory / path).write_text(text + ("" if text.endswith("\n") else "\n"))
    return subprocess.run(
        ["sh", "-c", TASKS["tools:check"]["run"]],
        cwd=directory,
        env=os.environ | {"PATH": f"{stubs}{os.pathsep}{os.environ['PATH']}"},
        capture_output=True,
        text=True,
    )


def test_version_check_passes_when_every_declaration_agrees(tmp_path):
    run = version_check(tmp_path)
    assert (run.returncode, run.stderr) == (0, "")


@pytest.mark.parametrize(
    ("declared", "message"),
    [
        ({"bun": "1.3.15"}, "Bun is 1.3.14, but site/.bun-version asks for 1.3.15"),
        ({"go": "1.27.5"}, "Go is go1.26.12, but go.mod asks for go1.27.5"),
        ({"gorules": "1.27.5"}, "Go is go1.26.12, but gorules/go.mod asks for go1.27.5"),
        ({"pnpm": "12.0.0"}, "pnpm is pnpm@11.28.9, but web/package.json asks for pnpm@12.0.0"),
        (
            {"golangci_lint": "2.12.0"},
            "golangci-lint is v2.11.4, but .custom-gcl.yml asks for v2.12.0",
        ),
        ({"hk_import": "2.19.0"}, "hk is 2.18.0, but hk.pkl asks for 2.19.0"),
    ],
)
def test_version_check_names_the_conflict(tmp_path, declared, message):
    run = version_check(tmp_path, **declared)
    assert run.returncode == 1
    assert run.stderr.splitlines() == [f"tools:check: {message}"]


def test_version_check_compares_the_tag_and_the_package_of_an_hk_import(tmp_path):
    url = "package://github.com/jdx/hk/releases/download/v{}/hk@{}#/Config.pkl"
    for tag, package in (("2.18.0", "2.19.0"), ("2.19.0", "2.18.0")):
        directory = tmp_path / tag
        directory.mkdir()
        run = version_check(directory, hk_pkl=f'amends "{url.format(tag, package)}"\n')
        assert run.returncode == 1
        assert run.stderr.splitlines() == ["tools:check: hk is 2.18.0, but hk.pkl asks for 2.19.0"]


def test_version_check_fails_when_the_hook_configuration_imports_no_hk(tmp_path):
    run = version_check(tmp_path, hk_pkl="hooks {}\n")
    assert run.returncode == 1
    assert run.stderr.splitlines() == ["tools:check: hk.pkl imports no hk package"]


def test_version_check_fails_on_an_old_bash(tmp_path):
    run = version_check(tmp_path, bash="3.2.57")
    assert run.returncode == 1
    assert run.stderr.splitlines() == [
        "tools:check: the first bash on PATH must be 4.1 or later, found 3.2.57"
    ]


def test_version_check_reports_every_conflict_of_one_run(tmp_path):
    run = version_check(tmp_path, bun="1.3.15", pnpm="12.0.0")
    assert run.returncode == 1
    assert len(run.stderr.splitlines()) == 2


@pytest.mark.parametrize("tool", sorted(PINS))
def test_version_check_fails_on_a_missing_pin(tmp_path, tool):
    run = version_check(tmp_path, without=tool)
    assert run.returncode == 1
    assert run.stderr.splitlines() == [f"tools:check: mise.toml pins no {tool}"]


@pytest.mark.parametrize("lock", ["empty", "missing"])
def test_version_check_fails_when_the_lock_lists_no_tool(tmp_path, lock):
    run = version_check(tmp_path, lock=lock)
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
        env=without_tool_settings()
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
        env=without_tool_settings()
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


def without_tool_settings():
    """The environment without the caller's own version and hook settings."""
    return {
        name: value
        for name, value in os.environ.items()
        if not re.fullmatch(r"MISE_\w+_VERSION|HK_\w+", name)
    }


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
    # The stub replaces only `mise`. The hook steps need the real tools.
    for tool in ("hk", "rumdl", "dprint", "yamlfmt", "buf", "uv", "cog", "git"):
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
    return subprocess.run(
        ["hk", "run", *args],
        cwd=repo.path,
        env=without_tool_settings(),
        capture_output=True,
        text=True,
    )


@pytest.mark.parametrize(
    ("path", "malformed", "repaired"),
    [
        ("notes.md", "# Notes\n\n\n\ntext\n", "# Notes\n\ntext\n"),
        ("site/page.md", "# Page\n\n\n\ntext\n", "# Page\n\ntext\n"),
        ("site/page.mdx", "# Page\n\n\n\ntext\n", "# Page\n\ntext\n"),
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


@pytest.mark.parametrize("path", ["vendor/data.json", ".mise/locks/tool.toml"])
def test_hook_accepts_a_file_that_the_formatter_leaves_out(hooked, path):
    (hooked.path / path).parent.mkdir(parents=True, exist_ok=True)
    (hooked.path / path).write_text('{"a":    1}\n' if path.endswith("json") else "a   =   1\n")
    hooked.git("add", path)
    run = hook(hooked, "pre-commit")
    assert run.returncode == 0, run.stdout + run.stderr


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
