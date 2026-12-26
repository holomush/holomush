# SPDX-License-Identifier: Apache-2.0
"""The tool cache of the shared setup action is on only where a poisoned tool can reach nothing."""

import json

import pytest

from tests.support import SOURCE, workflow

WORKFLOWS = sorted(p.name for p in (SOURCE / ".github/workflows").glob("*.y*ml"))
READ_ONLY = {"contents": "read"}


def cached_jobs(name):
    for job, spec in workflow(name)["jobs"].items():
        for item in spec.get("steps", []):
            if item.get("uses") == "./.github/actions/setup" and "cache" in item.get("with", {}):
                yield job, spec


def test_some_job_uses_the_tool_cache():
    assert [job for name in WORKFLOWS for job, _ in cached_jobs(name)] == ["vuln", "build"]


@pytest.mark.parametrize("name", WORKFLOWS)
def test_a_job_with_the_tool_cache_holds_no_secret_and_no_write_permission(name):
    spec = workflow(name)
    triggers = spec["on"] if isinstance(spec["on"], dict) else {spec["on"]: None}
    for job, body in cached_jobs(name):
        assert "secrets." not in json.dumps(body), f"{name}: {job} receives a secret"
        assert body.get("permissions", spec.get("permissions")) == READ_ONLY, f"{name}: {job}"
        assert not {"pull_request_target", "workflow_run", "release"} & set(triggers), name
