# SPDX-License-Identifier: Apache-2.0
"""Read release policy from the trusted checkout. Never execute a PR's code."""

import hashlib
import json
import os
import re
import subprocess
import sys
from datetime import datetime
from pathlib import Path
from tempfile import TemporaryDirectory

REPO = "holomush/holomush"
BRANCH = "automation/release"
IMAGE = f"ghcr.io/{REPO}"
TAG = re.compile(r"v(?:0|[1-9]\d*)(?:\.(?:0|[1-9]\d*)){2}", re.ASCII)
NOTES = ".changes/unreleased/"


def run(*args, cwd=None, data=None):
    return subprocess.check_output(args, cwd=cwd, input=data, text=True).strip()


def api(path):
    return json.loads(run("gh", "api", f"repos/{REPO}/{path}"))


def require(condition, message):
    if not condition:
        raise ValueError(message)


def owned(pr, login):
    return (
        login.endswith("[bot]")
        and pr["user"]["login"] == login
        and pr["base"]["ref"] == "main"
        and pr["head"]["ref"] == BRANCH
        and (pr["head"]["repo"] or {}).get("full_name") == REPO
    )


def fragments(ref=""):
    config = json.loads(run("yq", "-o=json", ".", ".changie.yaml"))
    kinds = {k["label"] for k in config["kinds"]}
    files = (
        run("git", "ls-tree", "-r", "--name-only", "-z", ref, "--", NOTES)
        if ref
        else run("git", "ls-files", "-z", "--", NOTES)
    )
    notes = set()
    for name in files.split("\0")[:-1]:
        if name == NOTES + ".gitkeep":
            continue
        require(
            re.fullmatch(r"\.changes/unreleased/[A-Za-z0-9.-]+\.yaml", name),
            "Invalid note filename",
        )
        source = run("git", "show", f"{ref}:{name}")
        note = json.loads(run("yq", "-o=json", ".", "-", data=source))
        require(
            set(note) == {"kind", "body", "time"}
            and note["kind"] in kinds
            and isinstance(note["body"], str)
            and note["body"].strip()
            and note["time"],
            f"Invalid release note {name}",
        )
        require(
            datetime.fromisoformat(str(note["time"])).tzinfo,
            "Expected a timestamp with a time zone",
        )
        notes.add(name)
    return notes


def policy(base, head):
    pr = json.loads(Path(os.environ["GITHUB_EVENT_PATH"]).read_text())["pull_request"]
    if owned(pr, os.getenv("RELEASE_APP_LOGIN", "")):
        candidate(base, tree=run("git", "rev-parse", f"{head}^{{tree}}"))
        return
    ancestor = run("git", "merge-base", base, head)
    paths = set(
        run("git", "diff", "--no-renames", "--name-only", "-z", ancestor, head).split("\0")[:-1]
    )
    notes = fragments(head)
    require(
        not any(p == "CHANGELOG.md" or re.match(r"^\.changes/v\d", p) for p in paths),
        "Only a generated release PR can edit release history",
    )
    if (notes - fragments(ancestor)) & paths:
        return
    operational = {
        ".github/workflows/bootstrap-sandbox.yaml",
        ".github/workflows/deploy.yaml",
        ".goreleaser.yaml",
        "compose.prod.yaml",
        "Dockerfile",
        "scripts/cloud-init.sh",
    }
    product = [
        p
        for p in paths
        if (
            p in operational
            or p.startswith(
                ("cmd/", "api/", "internal/", "pkg/", "web/src/", "plugins/", "deploy/", "docker/")
            )
        )
        and not p.endswith(("_test.go", ".test.ts", ".spec.ts", ".md"))
        and "/testsupport/" not in p
    ]
    if product:
        require(
            re.search(r"(?im)^No release impact:[ \t]*\S.+$", pr.get("body") or ""),
            "Add a note with mise run change or explain an internal change with 'No release impact: <reason>'",
        )


def candidate(base, tree=None):
    # Load only trusted release inputs. Compare the entire candidate tree, including modes.
    with TemporaryDirectory() as temp:
        path = Path(temp)
        env = dict(os.environ, GIT_INDEX_FILE=str(path / "index"))

        def git(*args):
            return subprocess.check_output(["git", *args], env=env, text=True).strip()

        git("read-tree", base)
        for name in git("ls-files", "--", ".changie.yaml", ".changes", "CHANGELOG.md").splitlines():
            git("checkout-index", "--prefix=" + temp + "/", "--", name)
        run("changie", "batch", "auto", "--allow-no-changes=false", cwd=temp)
        run("changie", "merge", cwd=temp)
        tag = run("changie", "latest", cwd=temp)
        require(TAG.fullmatch(tag), "Expected a stable release")
        for note in fragments(base):
            git("update-index", "--force-remove", "--", note)
        for name in ("CHANGELOG.md", f".changes/{tag}.md"):
            blob = git("hash-object", "-w", str(path / name))
            git("update-index", "--add", "--cacheinfo", "100644", blob, name)
        expected = git("write-tree")
        if tree is not None:
            require(tree == expected, "Release differs from the regenerated candidate")
        return tag, expected


def eligible():
    pr = json.loads(Path(os.environ["GITHUB_EVENT_PATH"]).read_text())["pull_request"]
    require(owned(pr, os.environ["RELEASE_APP_LOGIN"]), "Unexpected release author or branch")
    candidate(pr["base"]["sha"], tree=api("git/commits/" + pr["head"]["sha"])["tree"]["sha"])


def reviewed(sha):
    prs = [
        pr
        for pr in api(f"commits/{sha}/pulls")
        if pr.get("merged_at")
        and pr["merge_commit_sha"] == sha
        and owned(pr, os.environ["RELEASE_APP_LOGIN"])
    ]
    require(len(prs) == 1, "Expected one merged release PR")
    pr = prs[0]
    reviews = json.loads(
        run("gh", "api", f"repos/{REPO}/pulls/{pr['number']}/reviews", "--paginate", "--slurp")
    )
    decisions = {}
    for page in reviews:
        for review in page:
            if review["user"]["type"] == "User" and review["state"] != "COMMENTED":
                decisions[review["user"]["id"]] = review
    require(
        any(
            r["state"] == "APPROVED"
            and r["commit_id"] == pr["head"]["sha"]
            and r["author_association"] in ("MEMBER", "OWNER", "COLLABORATOR")
            for r in decisions.values()
        ),
        "Missing human approval of the final revision",
    )
    commit = api(f"git/commits/{sha}")
    require(len(commit["parents"]) == 1, "Expected a squash merge")
    tree = commit["tree"]["sha"]
    require(tree == api("git/commits/" + pr["head"]["sha"])["tree"]["sha"], "Stale release PR")
    tag, _ = candidate(sha + "^", tree)
    return tag


def archives(path, version):
    names = {
        f"holomush_{version}_{system}_{arch}.tar.gz"
        for system in ("linux", "darwin")
        for arch in ("amd64", "arm64")
    }
    require(
        names == {p.name for p in path.glob("*.tar.gz")}, "Incomplete or unexpected archive set"
    )
    records = {}
    for line in (path / "checksums.txt").read_text().splitlines():
        digest, name = line.split(maxsplit=1)
        require(name not in records, "Duplicate checksum")
        records[name] = digest
    for name in sorted(names):
        with (path / name).open("rb") as artifact:
            require(
                hashlib.file_digest(artifact, "sha256").hexdigest() == records.get(name),
                f"Checksum mismatch for {name}",
            )
    return sorted(names)


def verify(tag):
    require(TAG.fullmatch(tag), "Expected a stable version tag")
    release = api("releases/tags/" + tag)
    require(
        not release["draft"] and not release["prerelease"] and release["tag_name"] == tag,
        "Expected a published stable release",
    )
    sha = api(f"git/ref/tags/{tag}")["object"]["sha"]
    require(sha == run("git", "rev-parse", f"refs/tags/{tag}^{{commit}}"), "Changed tag")
    identity = f"https://github.com/{REPO}/.github/workflows/release.yaml@refs/tags/{tag}"
    signer = [
        "--certificate-identity",
        identity,
        "--certificate-oidc-issuer",
        "https://token.actions.githubusercontent.com",
    ]

    def attest(subject):
        subprocess.run(
            [
                "gh",
                "attestation",
                "verify",
                subject,
                "-R",
                REPO,
                "--cert-identity",
                identity,
                "--source-ref",
                f"refs/tags/{tag}",
                "--source-digest",
                sha,
            ],
            check=True,
        )

    with TemporaryDirectory() as temp:
        path = Path(temp)
        run(
            "gh",
            "release",
            "download",
            tag,
            "-R",
            REPO,
            "-D",
            temp,
            "-p",
            "*.tar.gz",
            "-p",
            "checksums.txt*",
        )
        run(
            "cosign",
            "verify-blob",
            *signer,
            "--bundle",
            "checksums.txt.sigstore.json",
            "checksums.txt",
            cwd=temp,
        )
        for name in archives(path, tag[1:]):
            attest(str(path / name))
    image = IMAGE + ":" + tag[1:]
    metadata = json.loads(
        run("docker", "buildx", "imagetools", "inspect", image, "--format", "{{json .}}")
    )
    digest = metadata["manifest"]["digest"]
    require(re.fullmatch(r"sha256:[a-f0-9]{64}", digest), "Invalid image digest")
    pinned = IMAGE + "@" + digest
    index = json.loads(run("docker", "buildx", "imagetools", "inspect", pinned, "--raw"))
    platforms = [
        m["platform"]["os"] + "/" + m["platform"]["architecture"]
        for m in index["manifests"]
        if m.get("annotations", {}).get("vnd.docker.reference.type") != "attestation-manifest"
    ]
    require(sorted(platforms) == ["linux/amd64", "linux/arm64"], "Unexpected image platforms")
    run("cosign", "verify", *signer, pinned)
    attest("oci://" + pinned)
    print(f"{tag} {sha} {digest}")
    if "GITHUB_OUTPUT" in os.environ:
        with open(os.environ["GITHUB_OUTPUT"], "a") as out:
            print(f"digest={digest}\ncommit={sha}", file=out)


def matrix(version):
    for name in archives(Path("dist"), version):
        for fmt in ("spdx", "cyclonedx"):
            require((Path("dist") / f"{name}.sbom.{fmt}.json").stat().st_size, "Empty inventory")


def site():
    """Render build-only Starlight pages from verified, immutable version notes."""
    pages = Path("site/src/content/docs/releases")
    runs = run(
        "gh",
        "api",
        "--paginate",
        f"repos/{REPO}/actions/workflows/release.yaml/runs?event=push&status=success&per_page=100",
        "--jq",
        ".workflow_runs[].head_sha",
    ).splitlines()
    for source in Path(".changes").glob("v*.md"):
        tag = source.stem
        if not TAG.fullmatch(tag) or tag == "v0.13.0":
            continue
        sha = run("git", "log", "-1", "--diff-filter=A", "--format=%H", "--", str(source))
        if sha not in runs or run("git", "rev-parse", f"refs/tags/{tag}") != sha:
            continue
        notes = run("git", "show", f"{sha}:{source}")
        page = pages / f"{tag}.md"
        if page.exists():
            continue
        page.write_text(f"---\ntitle: {tag}\nslug: releases/{tag}\n---\n\n{notes}\n")


def main(action, *args):
    if action == "reviewed":
        print(reviewed(*args))
    else:
        {
            "eligible": eligible,
            "policy": policy,
            "verify": verify,
            "fragments": fragments,
            "matrix": matrix,
            "site": site,
        }[action](*args)


if __name__ == "__main__":
    try:
        main(*sys.argv[1:])
    except (ValueError, OSError, subprocess.CalledProcessError) as err:
        sys.exit(str(err))
