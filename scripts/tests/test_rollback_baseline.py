"""Synthetic baselines and attestation output for StatusDrop; no credentials, network or Docker."""
import copy
import importlib.util
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

SPEC = importlib.util.spec_from_file_location("baseline", Path(__file__).parents[1] / "rollback-baseline.py")
baseline = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(baseline)


class BaselineTests(unittest.TestCase):
    def setUp(self):
        self.data = {"version": "0.6.0", "digest": "sha256:" + "e1" * 32, "source": "9" * 40,
                     "run": 45533242612, "attempt": 1, "store_contract": baseline.CONTRACT}
        d = self.data
        self.record = {"id": d["run"], "run_attempt": d["attempt"], "status": "completed", "conclusion": "success",
                       "event": "push", "path": ".github/workflows/docker.yml", "head_branch": "v" + d["version"],
                       "head_sha": d["source"], "repository": {"full_name": baseline.REPO},
                       "head_repository": {"full_name": baseline.REPO}}
        self.verified = [{"verificationResult": {"signature": {"certificate": {"runInvocationURI":
                         f"https://github.com/{baseline.REPO}/actions/runs/{d['run']}/attempts/{d['attempt']}"}},
                         "statement": {"subject": [{"name": baseline.IMAGE, "digest": {"sha256": d['digest'].split(':')[1]}}]}}}]

    def test_reviewed_record_requires_exact_fields(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "rollback.json"
            for key, value in (("version", "latest"), ("version", "v0.6.0"), ("digest", "sha256:bad"),
                               ("source", "main"), ("run", True), ("attempt", 0), ("store_contract", "new-store")):
                path.write_text(json.dumps(dict(self.data, **{key: value})))
                with self.subTest(key=key), self.assertRaises(baseline.Refused):
                    baseline.baseline(path)

    def test_exact_run_is_bound_to_the_verified_certificate_and_subject(self):
        with patch.object(baseline, "command", side_effect=[self.record, self.verified]) as command:
            baseline.verify(self.data)
        for flag in ("--source-digest", "--source-ref", "--deny-self-hosted-runners", "--signer-workflow"):
            self.assertIn(flag, command.call_args.args)

    def test_red_fork_wrong_tag_source_or_attempt_cannot_become_baseline(self):
        for field, value in (("status", "in_progress"), ("conclusion", "failure"), ("event", "pull_request"),
                             ("head_branch", "main"), ("head_sha", "a" * 40), ("run_attempt", 2),
                             ("head_repository", {"full_name": "fork/statusdrop"})):
            with self.subTest(field=field), patch.object(baseline, "command", return_value=dict(self.record, **{field: value})):
                with self.assertRaises(baseline.Refused):
                    baseline.verify(self.data)


class ResolveTests(unittest.TestCase):
    def tags(self, *pairs):
        return [{"name": name, "commit": {"sha": sha}} for name, sha in pairs]

    def published(self, tag, sha, run_id=7, attempt=1):
        return {"id": run_id, "run_attempt": attempt, "head_sha": sha, "path": ".github/workflows/docker.yml",
                "head_branch": tag}

    def resolve(self, version, tags, *runs):
        with patch.object(baseline, "current_version", return_value=version), \
                patch.object(baseline, "head", return_value="e" * 40), \
                patch.object(baseline, "registry_digest", return_value="sha256:" + "d" * 64), \
                patch.object(baseline, "command", side_effect=[tags, *runs]):
            return baseline.resolve()

    def test_bootstrap_only_while_no_release_tag_exists(self):
        for tags in (self.tags(), self.tags(("v0.6.0", "e" * 40)), self.tags(("latest", "a" * 40))):
            with self.subTest(tags=tags):
                data = self.resolve("0.6.0", tags)
                self.assertTrue(data["bootstrap"])
                self.assertEqual(data["digest"], "bootstrap")
                baseline.verify(data)

    def test_an_older_tag_without_publication_is_refused_not_skipped(self):
        with self.assertRaises(baseline.Refused):
            self.resolve("0.6.0", self.tags(("v0.4.16", "a" * 40)), {"workflow_runs": []})

    def test_a_new_minor_is_tested_against_the_previous_series(self):
        tags = self.tags(("v0.6.3", "c" * 40), ("v0.6.2", "b" * 40))
        data = self.resolve("0.7.0", tags, {"workflow_runs": [self.published("v0.6.3", "c" * 40)]})
        self.assertEqual((data["version"], data["source"]), ("0.6.3", "c" * 40))

    def test_a_version_older_than_every_release_is_refused(self):
        with self.assertRaises(baseline.Refused):
            self.resolve("0.5.0", self.tags(("v0.6.0", "b" * 40)))

    def test_resolves_previous_v0_6_tag(self):
        tags = self.tags(("v0.6.2", "e" * 40), ("v0.6.1", "c" * 40), ("v0.6.0", "b" * 40))
        with patch.object(baseline, "current_version", return_value="0.6.2"), \
                patch.object(baseline, "head", return_value="e" * 40), \
                patch.object(baseline, "registry_digest", return_value="sha256:" + "d" * 64), \
                patch.object(baseline, "command", side_effect=[tags, {"workflow_runs": [self.published("v0.6.1", "c" * 40)]}]):
            data = baseline.resolve()
        self.assertEqual((data["version"], data["source"], data["run"]), ("0.6.1", "c" * 40, 7))


class PolicyTests(unittest.TestCase):
    def policy(self, text, before=baseline.CONTRACT, after=baseline.CONTRACT):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "deploy.json"
            path.write_text(text)
            return baseline.policy(before, after, path)

    def test_changed_store_contract_cannot_be_automatic(self):
        self.assertEqual(self.policy('{"deploy": "auto"}'), "auto")
        with self.assertRaises(baseline.Refused):
            self.policy('{"deploy": "auto"}', after="statusdrop-sqlite-v2")
        self.assertEqual(self.policy('{"deploy": "manual", "reason": "v2"}', after="statusdrop-sqlite-v2"), "manual")

    def test_repository_policy_is_valid(self):
        self.assertIn(baseline.policy(baseline.CONTRACT, baseline.CONTRACT), ("auto", "manual"))
