# SPDX-License-Identifier: Apache-2.0
"""Route Git changes and serialize local checks across worktrees."""

import contextlib
import fcntl
import os
import signal
import subprocess
import sys
import tempfile
from datetime import UTC, datetime
from pathlib import Path

POLICY = Path(__file__).resolve().parent / "paths"
OWNERS = {"CODEOWNERS", ".github/CODEOWNERS", "docs/CODEOWNERS"}


def outside(paths, groups):
    specs = []
    root = Path(os.environ["REPO_ROOT"]) / "scripts/paths" if "REPO_ROOT" in os.environ else POLICY
    for group in groups:
        lines = (root / (group + "_ONLY_PATHS")).read_text().splitlines()
        patterns = [line for line in lines if line and not line.startswith("#")]
        if not patterns:
            raise ValueError(f"Missing {group} patterns")
        specs.extend(f":(exclude,glob){pattern}" for pattern in patterns)
    # A private Git index applies the same glob semantics to renamed, deleted
    # and API-supplied paths without writing PR filenames to the filesystem.
    with tempfile.TemporaryDirectory() as tmp:
        env = dict(os.environ, GIT_INDEX_FILE=f"{tmp}/index")
        subprocess.run(["git", "init", "-q", tmp], check=True, env=env)
        records = bytearray()
        for path in paths:
            if not path or any(x in ("", ".", "..", ".git") for x in path.split("/")):
                raise ValueError(f"Invalid Git path {path!r}")
            records.extend(b"100644 " + b"1" * 40 + b"\t" + os.fsencode(path) + b"\0")
        subprocess.run(
            ["git", "update-index", "-z", "--index-info"],
            input=records,
            env=env,
            cwd=tmp,
            check=True,
        )
        names = subprocess.check_output(["git", "ls-files", "-z", "--", *specs], cwd=tmp, env=env)
    offenders = set(os.fsdecode(names).split("\0")[:-1]) | (OWNERS & set(paths))
    for path in paths:
        if path.startswith("scripts/") and Path(path).name not in {
            "go.sum",
            "pnpm-lock.yaml",
            "bun.lock",
            "uv.lock",
        }:
            offenders.add(path)
    return offenders


def git(*args):
    return os.fsdecode(subprocess.check_output(["git", *args]))


def route(base, head=None):
    if not base or not base.strip("0"):
        return "full"
    try:
        refs = [base, head] if head else [git("merge-base", base, "HEAD").strip()]
        names = git("diff", "--name-only", "--no-renames", "-z", *refs, "--")
        if not head:
            names += git("ls-files", "--others", "--exclude-standard", "-z")
    except subprocess.CalledProcessError:
        return "full"
    paths = names.split("\0")[:-1]
    return "docs" if paths and not outside(paths, ["DOCS"]) else "full"


def prep(lane):
    if os.getenv("HOLOMUSH_PR_PREP_FORCE_FULL") == "1":
        lane = "full"
    elif lane == "fast" and route("origin/main") == "docs":
        lane = "docs"
    root = Path(tempfile.gettempdir()) / "holomush-pr-prep"
    (root / "runs").mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(dir=root / "runs", suffix=".result", delete=False) as file:
        result = Path(file.name)
    print(f"▸ pr-prep result: {result}", flush=True)
    status, rc = "fail", 1
    try:
        with (root / "lock").open("a") as lock:
            try:
                if lane == "full":
                    fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except BlockingIOError:
                status, rc = "contention", 75
                print("Another pr-prep is running.", file=sys.stderr)
                return rc
            command = {"fast": "check", "full": "check:full", "docs": "check:docs"}[lane]
            child = None
            received = []

            def send(sig):
                # The child can be gone already, for example when a signal
                # arrives after the checks end.
                with contextlib.suppress(ProcessLookupError, PermissionError):
                    os.killpg(child.pid, sig)

            # The handlers exist before the child does, so a signal that
            # arrives while the child starts is kept and sent on below.
            def forward(sig, _frame):
                if child is None:
                    received.append(sig)
                else:
                    send(sig)

            for sig in (signal.SIGINT, signal.SIGTERM):
                signal.signal(sig, forward)
            child = subprocess.Popen(
                ["mise", "run", "--jobs", "2", command],
                pass_fds=(lock.fileno(),),
                start_new_session=True,
            )
            with child:
                for sig in received:
                    send(sig)
                rc = child.wait()
                if rc < 0:
                    rc = 128 - rc
                if rc == 0:
                    status = "pass"
                return rc
    finally:
        now = datetime.now(UTC).strftime("%FT%TZ")
        result.write_text(f"status={status}\nlane={lane}\nexit={rc}\nfinished_at={now}\n")


def main(action, *args):
    if action == "route":
        print(route(*args))
    elif action == "issue":
        names = sys.stdin.read().splitlines()
        if not names:
            raise ValueError("Empty changed-file list")
        offenders = outside(names, ["DOCS", "DEPENDENCY", "REPO_CONFIG"])
        if offenders:
            print("not exempt", *sorted(offenders), sep="\n")
            return 10
        print("exempt")
    else:
        return prep(action)


if __name__ == "__main__":
    sys.exit(main(*sys.argv[1:]))
