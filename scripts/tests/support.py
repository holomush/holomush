# SPDX-License-Identifier: Apache-2.0
"""Run the release scripts and workflow steps against substitutes for remote tools."""

import functools
import json
import re
import shutil
import subprocess
import sys
from pathlib import Path

SOURCE = Path(__file__).resolve().parents[2]

# Local programs a workflow step can use. A step that calls any other program by name fails with
# "command not found", so a call to a remote tool by name cannot pass unseen. A call by absolute
# path is outside this limit.
LOCAL = (
    "awk base64 basename bash cat chmod cp cut date dirname env git grep head jq mkdir mktemp "
    "mv od openssl python3 rm sed seq sh sort tail tee tr uniq wc xargs yq"
).split()

RECORDER = f"""#!{sys.executable}
import json, os, sys
name = os.path.basename(sys.argv[0])
with open(os.environ["STUB_LOG"], "a") as log:
    log.write(json.dumps([name, *sys.argv[1:]]) + "\\n")
reply = os.path.join(os.environ["STUB_REPLIES"], name)
if os.access(reply, os.X_OK):
    os.execv(reply, [reply, *sys.argv[1:]])
"""

# Answers the calls of scripts/release-pr.sh and scripts/release.py from a state file and from
# the local repository, and records each call. It applies the filters of a call, so that a call
# without its filter gets the wider answer that GitHub gives. It refuses any other call.
GH = f"""#!{sys.executable}
import json, os, subprocess, sys
from urllib.parse import parse_qs

state = json.load(open(os.environ["GH_STATE"]))
args = sys.argv[1:]
with open(os.environ["STUB_LOG"], "a") as log:
    log.write(json.dumps(["gh", *args]) + "\\n")
REPO = "repos/holomush/holomush/"
OPEN = {{"head": "holomush:automation/release", "base": "main"}}
RUN = {{"workflow": "release.yaml", "event": "push", "status": "success"}}


def git(*a):
    return subprocess.check_output(["git", *a], text=True).strip()


def option(*names):
    return next((args[args.index(n) + 1] for n in names if n in args), None)


def matches(item, wanted):
    return all(value is None or item[key] == value for key, value in wanted.items())


def api(path):
    if path == "commits/main":
        if state.get("api") == "down":
            sys.exit("HTTP 503")
        return {{"sha": state["main"]}}
    if path.startswith("pulls?"):
        query = {{k: v[0] for k, v in parse_qs(path.partition("?")[2]).items()}}
        wanted = {{key: query.get(key) for key in OPEN}}
        return [pr for pr in state.get("open", []) if matches({{**OPEN, **pr}}, wanted)]
    if path == "releases":
        return [{{"tag_name": tag}} for tag in state.get("releases", [])]
    part = path.split("/")
    if part[0] == "commits" and part[2:] == ["pulls"]:
        return state.get("merged", {{}}).get(part[1], [])
    if part[0] == "pulls" and part[2:] == ["reviews"]:
        reviews = state.get("reviews", {{}}).get(part[1], [])
        return [reviews] if "--slurp" in args else reviews
    if part[:2] == ["git", "commits"]:
        parents = git("rev-list", "--parents", "-n", "1", part[2]).split()[1:]
        return {{
            "tree": {{"sha": git("rev-parse", part[2] + "^{{tree}}")}},
            "parents": [{{"sha": p}} for p in parents],
        }}
    sys.exit("gh substitute: no answer for " + path)


if args[0] == "api":
    path = next(a for a in args[1:] if a.startswith(REPO))
    reply = json.dumps(api(path.removeprefix(REPO)))
    query = option("--jq")
    if query:
        reply = subprocess.check_output(["jq", "-r", query], input=reply, text=True)
    print(reply.strip())
elif args[:2] == ["run", "list"]:
    wanted = {{
        "commit": option("--commit"),
        "workflow": option("-w", "--workflow"),
        "event": option("--event"),
        "status": option("--status"),
    }}
    print(json.dumps([r for r in state.get("runs", []) if matches({{**RUN, **r}}, wanted)]))
elif args[:2] == ["release", "view"]:
    bare = option("--json") == "tagName" and option("-q", "--jq") == ".tagName"
    print(state["latest"] if bare else "title:\\t" + state["latest"])
elif args[0] == "pr" and args[1] in ("create", "edit", "close"):
    pass
else:
    sys.exit("gh substitute: no answer for " + " ".join(args))
"""


def script(path, text):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text)
    path.chmod(0o755)
    return path


class Tools:
    """A PATH that holds recording substitutes and the named local programs, and no other."""

    def __init__(self, root, remote=(), local=()):
        self.log = root / "calls.jsonl"
        self.replies = root / "replies"
        self.bin = root / "bin"
        self.replies.mkdir(parents=True)
        self.log.touch()
        for name in remote:
            script(self.bin / name, RECORDER)
        for name in local:
            found = shutil.which(name)
            assert found, f"{name} is not installed"
            script(self.bin / name, f'#!/bin/sh\nexec "{found}" "$@"\n')

    def reply(self, name, text):
        """Give a substitute a body. It receives the arguments of the call."""
        script(self.replies / name, text)

    def env(self, **extra):
        return {
            "PATH": str(self.bin),
            "STUB_LOG": str(self.log),
            "STUB_REPLIES": str(self.replies),
            **extra,
        }

    def calls(self):
        return [json.loads(line) for line in self.log.read_text().splitlines()]


@functools.cache
def workflow(name):
    path = SOURCE / ".github/workflows" / name
    return json.loads(subprocess.check_output(["yq", "-o=json", ".", str(path)], text=True))


def steps(name, job):
    return workflow(name)["jobs"][job]["steps"]


def step(name, job, title):
    (found,) = [s for s in steps(name, job) if s.get("name") == title]
    return found


def resolve(text, lookup):
    """Evaluate the `${{ }}` forms these workflows use: a name, and `a != '' && a || b`."""

    def value(match):
        for option in match.group(1).split("||"):
            *conditions, result = (part.strip() for part in option.split("&&"))
            if all(lookup(c.removesuffix("!= ''").strip()) for c in conditions) and lookup(result):
                return lookup(result)
        return ""

    return re.sub(r"\$\{\{(.*?)\}\}", value, str(text), flags=re.DOTALL)


def run_step(found, env, lookup=None, cwd=SOURCE, rewrite=lambda body: body):
    """Run one `run:` step the way the runner does, with `bash -e`."""
    values = {k: resolve(v, lookup) for k, v in (found.get("env") or {}).items()}
    return subprocess.run(
        ["bash", "-e", "-c", rewrite(found["run"])],
        env={**env, **values},
        cwd=cwd,
        capture_output=True,
        text=True,
    )


def outputs(path):
    """Read the `name=value` lines of a GITHUB_OUTPUT file."""
    return dict(line.split("=", 1) for line in path.read_text().splitlines() if "=" in line)


def generated(git):
    """Prepare the release the way the release PR does, without release.candidate."""
    for command in (("batch", "auto"), ("merge",)):
        subprocess.check_output(["changie", *command], text=True)
    git("add", "-A")
    git("commit", "-qm", "release")
    return git("rev-parse", "HEAD^{tree}")
