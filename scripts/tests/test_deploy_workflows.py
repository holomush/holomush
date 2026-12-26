# SPDX-License-Identifier: Apache-2.0
"""Run the bootstrap and deploy steps with recording substitutes. Nothing here reaches a host."""

import re

import pytest

from tests.support import LOCAL, Tools, outputs, run_step, step, steps, workflow

REMOTE = ("doctl", "curl", "gh", "ssh", "scp", "s3cmd", "aws", "docker")
HOST_KEY = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIPinnedPinnedPinnedPinnedPinnedPinnedPinnedPinned"
ADDRESS = "203.0.113.7"


def bootstrap(tmp_path, dry_run, secrets=None):
    """Run every `run:` step of the bootstrap job in order. Stop at the first failure."""
    tools = Tools(tmp_path / "tools", remote=REMOTE, local=LOCAL)
    # Every lookup finds nothing, so each step takes its "would create" path.
    tools.reply("curl", '#!/bin/sh\necho \'{"success": true, "result": []}\'\n')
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
            return (secrets or {}).get(rest, "secret-" + rest)
        if kind == "steps":
            owner, _, key = rest.partition(".outputs.")
            return results.get(owner, {}).get(key, "")
        raise KeyError(name)

    for found in steps("bootstrap-sandbox.yaml", "bootstrap"):
        if "run" not in found:
            continue
        output.write_text("")
        result = run_step(
            found,
            tools.env(HOME=str(home), GITHUB_OUTPUT=str(output), TMPDIR=str(tmp_path)),
            lookup,
            # Keep the one fixed path of the workflow inside the test directory.
            rewrite=lambda body: body.replace(
                "/tmp/user-data.mime", str(tmp_path / "user-data.mime")
            ),
        )
        results[found.get("id", found["name"])] = outputs(output)
        if result.returncode:
            return found["name"], result, tools
    return None, None, tools


def writes(call):
    """Say whether a recorded call can change something outside the runner."""
    name, *args = call
    if name == "doctl":
        return not {"list", "get", "list-objects"} & set(args)
    if name == "gh":
        return args[:2] not in (["release", "list"], ["secret", "list"], ["auth", "setup-git"])
    if name == "curl":
        return bool({"-X", "--request", "-d", "--data", "--data-raw", "-T", "-F"} & set(args))
    return True


def test_bootstrap_dry_run_changes_nothing_outside_the_runner(tmp_path):
    failed, result, tools = bootstrap(tmp_path, dry_run=True)
    assert failed is None, f"{failed}\n{result.stdout}\n{result.stderr}"
    calls = tools.calls()
    assert calls, "the dry run made no lookup, so it did not run the steps"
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
                if re.match(r"\s*(until |if |! )*(ssh|scp)\s", line):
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
