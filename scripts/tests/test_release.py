# SPDX-License-Identifier: Apache-2.0
import hashlib

import pytest

import release


def test_archives(tmp_path):
    records = []
    for system in ("linux", "darwin"):
        for arch in ("amd64", "arm64"):
            archive = tmp_path / f"holomush_1.2.3_{system}_{arch}.tar.gz"
            archive.write_bytes(archive.name.encode())
            records.append(f"{hashlib.sha256(archive.read_bytes()).hexdigest()}  {archive.name}")
    (tmp_path / "checksums.txt").write_text("\n".join(records))
    release.archives(tmp_path, "1.2.3")
    archive.write_bytes(b"tampered")
    with pytest.raises(ValueError):
        release.archives(tmp_path, "1.2.3")
    archive.unlink()
    with pytest.raises(ValueError):
        release.archives(tmp_path, "1.2.3")


@pytest.mark.parametrize("tag", ["main", "v1.2", "v01.1.0", "v1.0.0-rc1", "v1.0.0; id"])
def test_invalid_deployment_tag(tag):
    with pytest.raises(ValueError):
        release.verify(tag)


def test_release_identity():
    pr = {
        "user": {"login": "release[bot]"},
        "base": {"ref": "main"},
        "head": {"ref": "automation/release", "repo": {"full_name": "holomush/holomush"}},
    }
    assert release.owned(pr, "release[bot]")
    assert not release.owned(pr, "other[bot]")
    pr["head"]["repo"]["full_name"] = "fork/holomush"
    assert not release.owned(pr, "release[bot]")
