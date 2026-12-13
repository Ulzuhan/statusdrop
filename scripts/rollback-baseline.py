#!/usr/bin/env python3
"""Rollback pair: the previous published release, verified against its exact successful signed run.

Resolves the highest vX.Y.Z tag <= VERSION that is not this commit and verifies its run, tag,
source, and signed GHCR digest before anything is built. Bootstrap is only possible while the
repository has no release tag at all: once one exists, every candidate is tested against it.
"""
import argparse
import json
from pathlib import Path
import re
import subprocess
import sys
from urllib.request import Request, urlopen

REPO = "Ulzuhan/statusdrop"
IMAGE = "ghcr.io/ulzuhan/statusdrop"
ROOT = Path(__file__).resolve().parents[1]
CONFIG = ROOT / "release/rollback.json"
POLICY = ROOT / "release/deploy.json"
VERSION_FILE = ROOT / "VERSION"
RELEASE = re.compile(r"v\d+\.\d+\.\d+")
CONTRACT = "statusdrop-sqlite-v1"
WORKFLOW = ".github/workflows/docker.yml"


class Refused(RuntimeError):
    pass


def baseline(path=CONFIG):
    if path == CONFIG and not path.exists():
        return resolve()
    data = json.loads(path.read_text())
    if (set(data) != {"version", "digest", "source", "run", "attempt", "store_contract"}
            or not re.fullmatch(r"\d+\.\d+\.\d+", data.get("version", ""))
            or not re.fullmatch(r"sha256:[a-f0-9]{64}", data.get("digest", ""))
            or not re.fullmatch(r"[a-f0-9]{40}", data.get("source", ""))
            or type(data.get("run")) is not int or data["run"] < 1
            or type(data.get("attempt")) is not int or data["attempt"] < 1
            or data.get("store_contract") != CONTRACT):
        raise Refused("exact reviewed rollback release required")
    return data


def image(path=CONFIG):
    data = baseline(path)
    if data.get("bootstrap"):
        return "bootstrap"
    return IMAGE + "@" + data["digest"]


def version(text):
    match = re.fullmatch(r"v?(\d+)\.(\d+)\.(\d+)", text or "")
    if not match:
        raise Refused("not a release version: " + str(text))
    return tuple(int(part) for part in match.groups())


def current_version():
    value = VERSION_FILE.read_text().strip()
    if not re.fullmatch(r"\d+\.\d+\.\d+", value):
        raise Refused("VERSION must hold an X.Y.Z version")
    return value


def head():
    result = subprocess.run(["git", "-C", str(ROOT), "rev-parse", "HEAD"], capture_output=True, text=True, timeout=30)
    if result.returncode or not re.fullmatch(r"[a-f0-9]{40}", result.stdout.strip()):
        raise Refused("cannot read the commit under test")
    return result.stdout.strip()


def registry_digest(tag):
    """Index digest that GHCR serves for X.Y.Z. The signed-subject check in verify() re-proves it."""
    name = IMAGE.split("/", 1)[1]
    with urlopen(f"https://ghcr.io/token?service=ghcr.io&scope=repository:{name}:pull", timeout=30) as response:
        token = json.loads(response.read(65536))["token"]
    request = Request(f"https://ghcr.io/v2/{name}/manifests/{tag[1:]}", method="HEAD", headers={
        "Authorization": "Bearer " + token,
        "Accept": "application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json"})
    with urlopen(request, timeout=30) as response:
        digest = response.headers.get("Docker-Content-Digest", "")
    if not re.fullmatch(r"sha256:[a-f0-9]{64}", digest):
        raise Refused("registry did not return an index digest for " + tag)
    return digest


# The registry and build attestations retain the original source revisions.
# Pin both the current Git object and the original successful run. Only the
# Git comparison uses the new revision. Verification always uses the original.
_HISTORICAL = {
    ("v0.6.0", "8c8791009cf0cddbf2b03a18b87f1d426799813f"): (
        48401122801, "6c782e6ac02edb6284d79b38f96bbc785130376c8e2253e219cfc75b41931f65",
    ),
    ("v0.6.1", "00cbedac18dfba1a041b5ad4bb0575151d14cdbe"): (
        48632062172, "653a5ffa5136732f0cf7a3ca1f231fce668eddd104462a024d5e7ea58cb7756b",
    ),
}


def _published_source(tag, current, runs):
    import hashlib

    pinned = _HISTORICAL.get((tag, current))
    if pinned is None:
        return current
    run_id, expected = pinned
    for run in runs:
        original = run.get("head_sha", "")
        if (run.get("id") == run_id and run.get("path") == WORKFLOW
                and run.get("event") == "push" and run.get("head_branch") == tag
                and run.get("status") == "completed" and run.get("conclusion") == "success"
                and (run.get("head_repository") or {}).get("full_name") == REPO
                and isinstance(original, str) and re.fullmatch(r"[0-9a-f]{40}", original)
                and hashlib.sha256(original.encode()).hexdigest() == expected):
            return original
    raise Refused("the original release record does not match the pinned source for " + tag)


def resolve():
    """Highest vX.Y.Z tag <= VERSION that is not this commit, with its successful publication run.

    Bootstrap only while no other release tag exists. A release tag without a successful
    publication, or a VERSION older than every release, is refused rather than skipped.
    """
    wanted, here = version(current_version()), head()
    tags = command("gh", "api", f"repos/{REPO}/tags?per_page=100")
    if not isinstance(tags, list) or len(tags) >= 100:
        raise Refused("unexpected tag listing")
    others = [(version(t["name"]), t["name"], t["commit"]["sha"]) for t in tags
              if RELEASE.fullmatch(t.get("name", "")) and t.get("commit", {}).get("sha") != here]
    if not others:
        return {"bootstrap": True, "version": "none", "digest": "bootstrap", "store_contract": CONTRACT}
    eligible = [entry for entry in others if entry[0] <= wanted]
    if not eligible:
        raise Refused("VERSION is older than every release tag")
    _, tag, source = max(eligible)
    runs = command("gh", "api", f"repos/{REPO}/actions/workflows/docker.yml/runs"
                   f"?event=push&branch={tag}&status=success&per_page=20").get("workflow_runs", [])
    source = _published_source(tag, source, runs)
    runs = [r for r in runs if r.get("head_sha") == source and r.get("path") == WORKFLOW]
    if not runs:
        raise Refused("no successful publication of " + tag)
    run = max(runs, key=lambda r: r["id"])
    return {"version": tag[1:], "digest": registry_digest(tag), "source": source, "run": run["id"],
            "attempt": run["run_attempt"], "store_contract": CONTRACT}


def policy(baseline_contract, candidate_contract, path=POLICY):
    """release/deploy.json decides the CD lane; a changed store contract can never be automatic."""
    data = json.loads(path.read_text())
    if not isinstance(data, dict) or data.get("deploy") not in ("auto", "manual") or set(data) - {"deploy", "reason"}:
        raise Refused("release/deploy.json must be {\"deploy\": \"auto\"} or manual with a reason")
    if data["deploy"] == "manual" and not (isinstance(data.get("reason"), str) and 0 < len(data["reason"]) <= 300):
        raise Refused("a manual release must explain why in release/deploy.json")
    if baseline_contract != candidate_contract and data["deploy"] != "manual":
        raise Refused(f"store contract {baseline_contract} -> {candidate_contract} requires deploy: manual")
    return data["deploy"]


def command(*args):
    result = subprocess.run(args, capture_output=True, text=True, timeout=180)
    if result.returncode:
        raise Refused(f"{args[0]} {args[1]} failed")
    return json.loads(result.stdout)


def verify(data):
    if data.get("bootstrap"):
        return
    record = command("gh", "api", f"repos/{REPO}/actions/runs/{data['run']}")
    if (record.get("id") != data["run"] or record.get("run_attempt") != data["attempt"]
            or record.get("status") != "completed" or record.get("conclusion") != "success"
            or record.get("event") != "push" or record.get("path") != ".github/workflows/docker.yml"
            or record.get("head_branch") != "v" + data["version"] or record.get("head_sha") != data["source"]
            or record.get("repository", {}).get("full_name") != REPO
            or record.get("head_repository", {}).get("full_name") != REPO):
        raise Refused("rollback run/source/tag/attempt is not the reviewed successful release")
    verified = command("gh", "attestation", "verify", "oci://" + IMAGE + "@" + data["digest"],
                       "--repo", REPO, "--signer-workflow", REPO + "/.github/workflows/docker.yml",
                       "--source-digest", data["source"], "--source-ref", "refs/tags/v" + data["version"],
                       "--deny-self-hosted-runners", "--format", "json")
    uri = f"https://github.com/{REPO}/actions/runs/{data['run']}/attempts/{data['attempt']}"
    for entry in verified:
        result = entry.get("verificationResult", {})
        certificate = result.get("signature", {}).get("certificate", {})
        if certificate.get("runInvocationURI") == uri and any(
                s.get("name") == IMAGE and s.get("digest", {}).get("sha256") == data["digest"].split(":")[1]
                for s in result.get("statement", {}).get("subject", [])):
            return
    raise Refused("rollback signed by another run/attempt")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("image", "verify", "policy"))
    parser.add_argument("--baseline-contract")
    parser.add_argument("--candidate-contract")
    parser.add_argument("--json", action="store_true", help="print image and version of the same resolution")
    args = parser.parse_args()
    if args.action == "policy":
        print(policy(args.baseline_contract, args.candidate_contract))
        return
    data = baseline()
    if args.action == "verify":
        verify(data)
    ref = "bootstrap" if data.get("bootstrap") else IMAGE + "@" + data["digest"]
    print(json.dumps({"image": ref, "version": data["version"], "bootstrap": bool(data.get("bootstrap"))}) if args.json else ref)


if __name__ == "__main__":
    try:
        main()
    except (Refused, OSError, ValueError, TypeError, KeyError, subprocess.TimeoutExpired) as error:
        print(str(error) if isinstance(error, Refused) else type(error).__name__, file=sys.stderr)
        sys.exit(1)
