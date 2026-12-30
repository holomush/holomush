# SPDX-License-Identifier: Apache-2.0
"""The tool cache of the shared setup action is on in ci.yaml only.

A restored tool is not checked against mise.lock again. The owner accepts that in ci.yaml (#5277),
and not in a workflow that publishes or deploys, where a poisoned tool reaches release credentials.
"""

import pytest

from tests.support import SOURCE, workflow

WORKFLOWS = sorted(p.name for p in (SOURCE / ".github/workflows").glob("*.y*ml"))
PUBLISHING = ["bootstrap-sandbox.yaml", "deploy.yaml", "release-pr.yaml", "release.yaml"]
CACHED = {"ci.yaml": ["lint", "vuln", "test", "integration", "e2e", "build"]}
SETUP = "./.github/actions/setup"


def cached_jobs(name):
    return [
        job
        for job, spec in workflow(name)["jobs"].items()
        for item in spec.get("steps", [])
        if item.get("uses") == SETUP and item.get("with", {}).get("cache", "false") != "false"
    ]


def test_the_setup_action_leaves_the_tool_cache_off_by_default():
    action = workflow("../actions/setup/action.yml")
    assert action["inputs"]["cache"]["default"] == "false"


@pytest.mark.parametrize("name", WORKFLOWS)
def test_only_the_jobs_of_ci_use_the_tool_cache(name):
    assert cached_jobs(name) == CACHED.get(name, [])


@pytest.mark.parametrize("name", PUBLISHING)
def test_a_publishing_workflow_installs_its_tools_from_the_lock(name):
    assert cached_jobs(name) == []
    # mise-action caches by default, so a direct use would go around the setup action.
    uses = [s.get("uses", "") for j in workflow(name)["jobs"].values() for s in j.get("steps", [])]
    assert not [u for u in uses if u.startswith("jdx/mise-action@")]


def test_ci_gives_its_jobs_no_write_permission_and_a_fork_no_secret():
    spec = workflow("ci.yaml")
    assert set(spec["on"]) == {"push", "pull_request", "workflow_dispatch"}
    for job in CACHED["ci.yaml"]:
        permissions = spec["jobs"][job].get("permissions", spec["permissions"])
        assert permissions == {"contents": "read"}, job
