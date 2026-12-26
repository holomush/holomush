# SPDX-License-Identifier: Apache-2.0
"""Run the bootstrap and deploy steps with recording substitutes. Nothing here reaches a host."""

import itertools
import re

import pytest

from tests.support import LOCAL, Tools, outputs, run_step, step, steps, workflow

REMOTE = ("doctl", "curl", "gh", "ssh", "scp", "s3cmd", "aws", "docker")
HOST_KEY = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIPinnedPinnedPinnedPinnedPinnedPinnedPinnedPinned"
ADDRESS = "203.0.113.7"


# Every lookup finds nothing, so each step takes its "would create" path.
EMPTY = {"curl": """#!/bin/sh\necho '{"success": true, "result": []}'\n"""}
# Every lookup finds its resource, so each step takes its "reuse" path.
EXISTING = {
    "curl": """#!/bin/sh
for address; do :; done
case "$address" in
  */token) echo '{"success": true, "result": "tunnel-token"}' ;;
  *) echo '{"success": true, "result": [{"id": "tunnel-1"}]}' ;;
esac
""",
    "doctl": f"""#!/bin/sh
case "$*" in
  "compute volume list"*) echo "holomush-sandbox-data volume-1 $REGION" ;;
  "compute firewall list"*) echo "$FW_NAME firewall-1" ;;
  "compute droplet get"*PublicIPv4*) echo {ADDRESS} ;;
  "compute droplet get"*) echo droplet-1 ;;
esac
""",
    "gh": """#!/bin/sh
case "$*" in "secret list"*) echo KOPIA_SANDBOX_PASSWORD ;; esac
""",
}


def bootstrap(tmp_path, dry_run, replies):
    """Run every `run:` step of the bootstrap job in order. Stop at the first failure."""
    tools = Tools(tmp_path / "tools", remote=REMOTE, local=LOCAL)
    for name, body in replies.items():
        tools.reply(name, body)
    output = tmp_path / "output"
    home = tmp_path / "home"
    home.mkdir()
    inputs = {
        name: str(spec.get("default", "198.51.100.0/24"))
        for name, spec in workflow("bootstrap-sandbox.yaml")["on"]["workflow_dispatch"][
            "inputs"
        ].items()
    }
    inputs["dry_run"] = "true" if dry_run else "false"
    results = {}

    def lookup(name):
        kind, _, rest = name.partition(".")
        if kind == "inputs":
            return inputs[rest]
        if kind == "secrets":
            return "secret-" + rest
        if kind == "steps":
            owner, _, key = rest.partition(".outputs.")
            return results.get(owner, {}).get(key, "")
        raise KeyError(name)

    def contained(body):
        """Keep the fixed path of the workflow inside the test directory."""
        fixed = "/tmp/user-data.mime"
        assert "/tmp/" not in body.replace(fixed, ""), "a step names another fixed path"
        return body.replace(fixed, str(tmp_path / "user-data.mime"))

    for found in steps("bootstrap-sandbox.yaml", "bootstrap"):
        if "run" not in found:
            continue
        output.write_text("")
        result = run_step(
            found,
            tools.env(HOME=str(home), GITHUB_OUTPUT=str(output), TMPDIR=str(tmp_path)),
            lookup,
            rewrite=contained,
        )
        results[found.get("id", found["name"])] = outputs(output)
        if result.returncode:
            return found["name"], result, tools, results
    return None, None, tools, results


READS = {"list", "get", "list-objects"}
SENDS = ("-X", "--request", "-d", "--data", "--json", "-T", "--upload-file", "-F", "--form")


def writes(call):
    """Say whether a recorded call can change something outside the runner."""
    name, *args = call
    if name == "doctl":
        verbs = list(itertools.takewhile(lambda arg: not arg.startswith("-"), args))
        return not READS & set(verbs[:4])
    if name == "gh":
        return args[:2] not in (["release", "list"], ["secret", "list"], ["auth", "setup-git"])
    if name == "curl":
        return any(arg.startswith(SENDS) for arg in args)
    return True


@pytest.mark.parametrize(
    "call",
    [
        ["curl", "-fsSL", "-XPOST", "https://api.example"],
        ["curl", "--data-binary", "@file", "https://api.example"],
        ["curl", "--json", "{}", "https://api.example"],
        ["curl", "--upload-file", "file", "https://api.example"],
        ["doctl", "compute", "droplet", "create", "name", "--tag-names", "get"],
        ["doctl", "compute", "firewall", "add-droplets", "id", "--droplet-ids", "list"],
        ["gh", "secret", "set", "NAME"],
        ["ssh", "host", "true"],
    ],
)
def test_a_call_that_can_change_something_counts_as_a_write(call):
    assert writes(call)


@pytest.mark.parametrize(
    ("replies", "found"),
    [
        (EMPTY, {"tunnel_id": "dry-run-tunnel-id", "volume_id": "dry-run-volume-id"}),
        (EXISTING, {"tunnel_id": "tunnel-1", "volume_id": "volume-1", "droplet_ip": ADDRESS}),
    ],
    ids=["nothing exists", "every resource exists"],
)
def test_bootstrap_dry_run_changes_nothing_outside_the_runner(tmp_path, replies, found):
    failed, result, tools, results = bootstrap(tmp_path, dry_run=True, replies=replies)
    assert failed is None, f"{failed}\n{result.stdout}\n{result.stderr}"
    # The lookups ran, and each step took the path that the replies select.
    merged = {key: value for step in results.values() for key, value in step.items()}
    assert found.items() <= merged.items()
    calls = tools.calls()
    assert {"curl", "doctl", "gh"} <= {call[0] for call in calls}
    assert [call for call in calls if writes(call)] == []


def test_bootstrap_stops_before_ssh_without_a_pinned_host_key(tmp_path):
    tools = Tools(tmp_path / "tools", remote=REMOTE, local=LOCAL)
    home = tmp_path / "home"
    home.mkdir()
    context = {
        "inputs.dry_run": "false",
        "secrets.SANDBOX_SSH_HOST_KEY": "",
        "secrets.DIGITALOCEAN_SSH_PRIVATE_KEY": "key",
        "steps.droplet.outputs.droplet_ip": ADDRESS,
    }
    result = run_step(
        step("bootstrap-sandbox.yaml", "bootstrap", "Wait for cloud-init"),
        tools.env(HOME=str(home)),
        context.__getitem__,
    )
    assert result.returncode != 0
    assert "Set SANDBOX_SSH_HOST_KEY from the console" in result.stderr
    assert tools.calls() == []


@pytest.mark.parametrize("host_key", ["", HOST_KEY])
def test_deploy_trusts_only_the_host_key_of_the_secret(tmp_path, host_key):
    tools = Tools(tmp_path / "tools", remote=REMOTE, local=LOCAL)
    tools.reply("doctl", f"#!/bin/sh\necho {ADDRESS}\n")
    home = tmp_path / "home"
    home.mkdir()
    secrets = {
        "secrets.SANDBOX_SSH_HOST_KEY": host_key,
        "secrets.DIGITALOCEAN_SSH_PRIVATE_KEY": "key",
    }
    result = run_step(
        step("deploy.yaml", "deploy-sandbox", "Configure SSH"),
        tools.env(HOME=str(home)),
        secrets.__getitem__,
    )
    known = home / ".ssh/known_hosts"
    if host_key:
        assert result.returncode == 0, result.stderr
        assert known.read_text() == f"{ADDRESS} {HOST_KEY}\n"
    else:
        assert result.returncode != 0
        assert not known.exists() or known.read_text() == ""
    assert [call for call in tools.calls() if call[0] != "doctl"] == []


def remote_shell_calls():
    for name, job in (("bootstrap-sandbox.yaml", "bootstrap"), ("deploy.yaml", "deploy-sandbox")):
        for found in steps(name, job):
            body = found.get("run", "").replace("\\\n", " ")
            for line in body.splitlines():
                # Any use of the two programs, wherever it is on the line. A comment is no call.
                if re.search(r"(^|[\s(|;&`])(ssh|scp)\s", line) and not line.lstrip().startswith(
                    "#"
                ):
                    yield f"{name}: {found['name']}", line.strip()


def test_every_remote_shell_call_requires_the_pinned_host_key():
    calls = list(remote_shell_calls())
    assert len(calls) >= 9, calls
    for where, line in calls:
        assert "-o BatchMode=yes -o StrictHostKeyChecking=yes" in line, where
    text = "".join(
        found.get("run", "")
        for name, job in (
            ("bootstrap-sandbox.yaml", "bootstrap"),
            ("deploy.yaml", "deploy-sandbox"),
        )
        for found in steps(name, job)
    )
    for weaker in ("ssh-keyscan", "accept-new", "StrictHostKeyChecking=no", "UserKnownHostsFile"):
        assert weaker not in text


def test_bootstrap_and_deploy_install_one_doctl_version():
    versions = {
        found["with"]["version"]
        for name, job in (
            ("bootstrap-sandbox.yaml", "bootstrap"),
            ("deploy.yaml", "deploy-sandbox"),
        )
        for found in steps(name, job)
        if found.get("uses", "").startswith("digitalocean/action-doctl@")
    }
    assert len(versions) == 1, versions
