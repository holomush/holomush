# SPDX-License-Identifier: Apache-2.0
"""The tool cache of the shared setup action is on in ci.yaml only.

A restored tool is not checked against mise.lock again. The owner accepts that in ci.yaml (#5277).
It stays off in every other workflow, first of all in release.yaml, release-pr.yaml, deploy.yaml and
bootstrap-sandbox.yaml, where a poisoned tool reaches the credentials that publish or deploy.
"""

import json
import re

import pytest

from tests.support import SOURCE, workflow

WORKFLOWS = sorted(p.name for p in (SOURCE / ".github/workflows").glob("*.y*ml"))
SETUP = "./.github/actions/setup"
MISE = "jdx/mise-action@"

# Each job that restores the cache, with every secret that a restored tool can reach.
CACHED = {
    "lint": {"BUF_TOKEN"},
    "vuln": set(),
    "test": {"TC_CLOUD_TOKEN", "CODECOV_TOKEN"},
    "integration": {"TC_CLOUD_TOKEN", "CODECOV_TOKEN"},
    "e2e": {"TC_CLOUD_TOKEN", "CODECOV_TOKEN"},
    "build": set(),
}


def steps_using(name, action):
    for job, spec in workflow(name)["jobs"].items():
        for item in spec.get("steps", []):
            if item.get("uses", "").startswith(action):
                yield job, item


def test_the_setup_action_leaves_the_tool_cache_off_by_default():
    action = workflow("../actions/setup/action.yml")
    assert action["inputs"]["cache"]["default"] == "false"
    (install,) = [s for s in action["runs"]["steps"] if s.get("uses", "").startswith(MISE)]
    assert install["with"]["cache"] == "${{ inputs.cache }}"


@pytest.mark.parametrize("name", WORKFLOWS)
def test_only_the_jobs_of_ci_use_the_tool_cache(name):
    cached = [
        job
        for job, item in steps_using(name, SETUP)
        if item.get("with", {}).get("cache", "false") != "false"
    ]
    assert cached == (list(CACHED) if name == "ci.yaml" else [])


def test_only_the_commit_lint_fallback_goes_around_the_setup_action():
    # mise-action caches by default. The fallback runs only on a base without the setup action.
    direct = [(name, job) for name in WORKFLOWS for job, _ in steps_using(name, MISE)]
    assert direct == [("commit-lint.yaml", "commit-lint")]


@pytest.mark.parametrize("job", CACHED)
def test_a_cached_job_holds_only_its_known_secrets_and_no_write_permission(job):
    spec = workflow("ci.yaml")
    body = spec["jobs"][job]
    assert set(re.findall(r"\bsecrets\b(?:\.(\w+))?", json.dumps(body))) == CACHED[job]
    assert body.get("permissions", spec["permissions"]) == {"contents": "read"}


def test_ci_runs_on_no_trigger_that_gives_a_fork_the_secrets():
    assert set(workflow("ci.yaml")["on"]) == {"push", "pull_request", "workflow_dispatch"}
