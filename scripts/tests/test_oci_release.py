"""Synthetic OCI graphs and mocked copiers for StatusDrop; no Docker, registry or credentials."""
import copy
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

os.environ["STATUSDROP_ROLLBACK_IMAGE"] = "ghcr.io/ulzuhan/statusdrop@sha256:" + "a" * 64
SPEC = importlib.util.spec_from_file_location("oci", Path(__file__).parents[1] / "oci-release.py")
oci = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(oci)
SOURCE = "b" * 40


def make_layout(base, arch="amd64", source=SOURCE, rollback=None, version=None):
    (base / "blobs/sha256").mkdir(parents=True, exist_ok=True)

    def put(value):
        data = value if isinstance(value, bytes) else json.dumps(value).encode()
        digest = hashlib.sha256(data).hexdigest()
        (base / "blobs/sha256" / digest).write_bytes(data)
        return {"digest": "sha256:" + digest, "size": len(data)}

    labels = {
        "org.opencontainers.image.revision": source,
        "org.opencontainers.image.version": version or oci.RELEASE,
        "io.kaicorp.statusdrop.store-contract": oci.STORE_CONTRACT,
        "io.kaicorp.statusdrop.rollback-image": rollback or oci.ROLLBACK,
    }
    config = put({"architecture": arch, "os": "linux", "config": {"Labels": labels}})
    layer = put(f"synthetic layer {arch}".encode())
    runtime = put({"config": config, "layers": [layer]})
    runtime["platform"] = {"architecture": arch, "os": "linux"}
    attestation = put({"config": put({}), "layers": [
        put({"predicateType": "https://slsa.dev/provenance/v0.2"}),
        put({"predicateType": "https://spdx.dev/Document"}),
    ]})
    attestation["platform"] = {"architecture": "unknown", "os": "unknown"}
    attestation["annotations"] = {
        "vnd.docker.reference.type": "attestation-manifest",
        "vnd.docker.reference.digest": runtime["digest"],
    }
    root = {"schemaVersion": 2, "mediaType": "application/vnd.oci.image.index.v1+json", "manifests": [runtime, attestation]}
    root_desc = put(root)
    root_desc["mediaType"] = "application/vnd.oci.image.index.v1+json"
    (base / "oci-layout").write_text('{"imageLayoutVersion":"1.0.0"}\n')
    (base / "index.json").write_text(json.dumps({
        "schemaVersion": 2,
        "mediaType": "application/vnd.oci.image.index.v1+json",
        "manifests": [root_desc],
    }))
    return config, root, root_desc["digest"], put


def fake_inspect(*args):
    assert args[:3] == ("skopeo", "inspect", "--raw")
    layout = Path(args[3].removeprefix("oci:"))
    index = json.loads((layout / "index.json").read_text())
    digest = index["manifests"][0]["digest"].split(":")[1]
    return (layout / "blobs/sha256" / digest).read_bytes()


class OCITests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.layout = Path(self.tmp.name) / "amd64"
        self.config, self.root, self.root_digest, self.put_fn = make_layout(self.layout, "amd64")

    def verify(self, root=None, expected=None, source=SOURCE, expected_arches=("amd64",)):
        raw = json.dumps(root or self.root).encode()
        with patch.object(oci, "command", return_value=raw):
            return oci.verify(self.layout, expected or "sha256:" + hashlib.sha256(raw).hexdigest(), source, expected_arches=expected_arches)

    def test_valid_graph_and_bootstrap_rollback_supported(self):
        self.assertEqual(self.verify(), self.config["digest"])
        boot_layout = Path(self.tmp.name) / "boot"
        cfg, _, boot_digest, _ = make_layout(boot_layout, "amd64", rollback="bootstrap")
        with patch.object(oci, "ROLLBACK", "bootstrap"), patch.object(oci, "command", side_effect=fake_inspect):
            self.assertEqual(oci.verify(boot_layout, boot_digest, SOURCE, expected_arches=("amd64",)), cfg["digest"])

    def test_wrong_root_source_or_layer_cannot_pass(self):
        with self.assertRaises(oci.Refused):
            self.verify(expected="sha256:" + "a" * 64)
        with self.assertRaises(oci.Refused):
            self.verify(source="a" * 40)
        path = self.layout / "blobs/sha256" / self.config["digest"].split(":")[1]
        path.write_bytes(b"different bytes")
        with self.assertRaises(oci.Refused):
            self.verify()

    def test_an_image_built_for_another_version_cannot_pass(self):
        for version in ("dev", "9.9.9", "0.6"):
            with self.subTest(version=version):
                other = Path(self.tmp.name) / ("other-" + version)
                _, _, digest, _ = make_layout(other, "amd64", version=version)
                with patch.object(oci, "command", side_effect=fake_inspect), self.assertRaises(oci.Refused):
                    oci.verify(other, digest, SOURCE, expected_arches=("amd64",))

    def test_merge_combines_amd64_and_arm64_and_rejects_tampering(self):
        arm_layout = Path(self.tmp.name) / "arm64"
        arm_cfg, _, arm_digest, _ = make_layout(arm_layout, "arm64")
        out_layout = Path(self.tmp.name) / "merged"
        with patch.object(oci, "command", side_effect=fake_inspect):
            merged_digest = oci.merge(self.layout, self.root_digest, arm_layout, arm_digest, SOURCE, out_layout)
            ids = oci.verify(out_layout, merged_digest, SOURCE, expected_arches=("amd64", "arm64"))
            self.assertEqual(ids, f"{self.config['digest']},{arm_cfg['digest']}")
            with self.assertRaises(oci.Refused):
                oci.verify(self.layout, self.root_digest, SOURCE)

    def test_publication_is_impossible_from_pr_main_dispatch_or_fork(self):
        good = {"GITHUB_REF": "refs/tags/v0.6.1", "GITHUB_EVENT_NAME": "push", "GITHUB_REPOSITORY": "Ulzuhan/statusdrop"}
        with patch.dict(os.environ, good, clear=True):
            self.assertEqual(oci.publication_context(), "0.6.1")
        for key, value in (("GITHUB_REF", "refs/heads/main"), ("GITHUB_EVENT_NAME", "pull_request"),
                           ("GITHUB_EVENT_NAME", "workflow_dispatch"), ("GITHUB_REPOSITORY", "fork/statusdrop")):
            with patch.dict(os.environ, dict(good, **{key: value}), clear=True):
                with self.assertRaises(oci.Refused):
                    oci.publication_context()

    def test_copy_and_immutable_version(self):
        authdir = self.layout / "auth"
        authdir.mkdir()
        (authdir / "config.json").write_text("{}")
        expected = "sha256:" + "c" * 64

        def copier(*args):
            self.assertEqual(args[-2:], ("oci:" + str(self.layout), "docker://ghcr.io/ulzuhan/statusdrop:0.6.1"))
            Path(args[args.index("--digestfile") + 1]).write_text(expected)
            return b""

        with patch.dict(os.environ, {"DOCKER_CONFIG": str(authdir)}), patch.object(oci, "command", side_effect=copier):
            oci.copy(self.layout, expected, "0.6.1")
        with patch.object(subprocess, "run", return_value=subprocess.CompletedProcess([], 1, b"", b"manifest unknown")):
            oci.immutable_version("0.6.1", expected)
        with patch.object(subprocess, "run", return_value=subprocess.CompletedProcess([], 0, b"other", b"")):
            with self.assertRaises(oci.Refused):
                oci.immutable_version("0.6.1", expected)


if __name__ == "__main__":
    unittest.main()
