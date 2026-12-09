"""Synthetic history and GitHub answers for StatusDrop's weekly automatic release."""
import importlib.util
import json
from pathlib import Path
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).parents[2]
SPEC = importlib.util.spec_from_file_location("release_auto", ROOT / "scripts/release-auto.py")
release = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(release)
REPO = release.REPO


def sha(n):
    return f"{n:040x}"


class FakeGit:
    def __init__(self):
        self.history, self.files, self.subjects, self.contents = [], {}, {}, {}
        self.tag_map = {}

    def commit(self, files, subject="cambio", **contents):
        commit = sha(len(self.history) + 1)
        self.history.append(commit)
        self.files[commit] = files
        self.subjects[commit] = subject
        for path, text in contents.items():
            self.contents[(commit, path.replace("__", "/").replace("_json", ".json"))] = text
        return commit

    def tag(self, name, commit):
        self.tag_map[name] = commit

    def head(self):
        return self.history[-1]

    def tags(self):
        return dict(self.tag_map)

    def is_ancestor(self, ancestor, commit):
        return self.history.index(ancestor) <= self.history.index(commit)

    def commits(self, base, head):
        if head.endswith("^"):
            head = self.history[self.history.index(head[:-1]) - 1]
        return self.history[self.history.index(base) + 1:self.history.index(head) + 1]

    def changed(self, base, head):
        if base.endswith("^"):
            return list(self.files[head])
        seen = []
        for commit in self.commits(base, head):
            seen += [f for f in self.files[commit] if f not in seen]
        return seen

    def show(self, commit, path):
        for c in reversed(self.history[:self.history.index(commit) + 1]):
            if (c, path) in self.contents:
                return self.contents[(c, path)]
        raise release.Refused("missing " + path)

    def subject(self, commit):
        return self.subjects[commit]


class FakeAPI:
    def __init__(self):
        self.pulls = {}
        self.open = []
        self.ci = {}

    def merged(self, commit, number, author, merger, title="Update dependency x to v1.2.3", labels=()):
        self.pulls[commit] = {
            "number": number, "title": title, "user": {"login": author},
            "merged_by": {"login": merger}, "merge_commit_sha": commit,
            "merged_at": "2026-12-09T05:00:00Z", "base": {"ref": "main"},
            "labels": [{"name": n} for n in labels],
        }

    def __call__(self, path, method="GET", body=None):
        if path.startswith(f"repos/{REPO}/commits/"):
            commit = path.split("/")[4]
            pull = self.pulls.get(commit)
            return [] if pull is None else [{k: v for k, v in pull.items() if k != "merged_by"}]
        if path.startswith(f"repos/{REPO}/pulls/"):
            number = int(path.rsplit("/", 1)[1])
            return next(p for p in self.pulls.values() if p["number"] == number)
        if path.startswith(f"repos/{REPO}/pulls?state=open"):
            return self.open
        if "/actions/workflows/ci.yml/runs" in path:
            commit = path.split("head_sha=")[1].split("&")[0]
            states = self.ci.get(commit, [])
            state = states.pop(0) if len(states) > 1 else (states[0] if states else None)
            if state is None:
                return {"workflow_runs": []}
            status, conclusion = ("in_progress", None) if state == "pending" else ("completed", state)
            return {"workflow_runs": [{"id": 1, "head_sha": commit, "path": ".github/workflows/ci.yml",
                                       "status": status, "conclusion": conclusion}]}
        raise AssertionError("unexpected call " + path)


AUTO = '{"deploy": "auto"}'


class DecideTests(unittest.TestCase):
    def setUp(self):
        self.git, self.api = FakeGit(), FakeAPI()
        self.tagged = self.git.commit(["VERSION", "CHANGELOG.md"], "0.6.0: release",
                                      VERSION="0.6.0\n", release__deploy_json=AUTO)
        self.git.tag("v0.6.0", self.tagged)

    def renovate(self, number, files=("go.mod", "go.sum")):
        commit = self.git.commit(list(files))
        self.api.merged(commit, number, "renovate[bot]", "renovate[bot]", f"Update module x{number} to v1.0.{number}")
        return commit

    def human(self, number, files, author="Ulzuhan", title="Cambio"):
        commit = self.git.commit(list(files))
        self.api.merged(commit, number, author, "Ulzuhan", title)
        return commit

    def decide(self, **kwargs):
        self.api.ci.setdefault(self.git.head(), ["success"])
        return release.decide(self.git, self.api, sleep=lambda s: None, **kwargs)

    def test_renovate_automerges_make_patch_release(self):
        self.renovate(10)
        self.renovate(11, [".github/workflows/ci.yml"])
        d = self.decide()
        self.assertEqual(d["result"], "release")
        self.assertEqual(d["version"], "0.6.1")

    def test_docs_and_tests_only_skip(self):
        self.human(12, ["README.md", "tests/public_test.go"])
        d = self.decide()
        self.assertEqual(d["result"], "skip")

    def test_human_code_change_skips(self):
        self.human(13, ["internal/handlers/public.go"])
        d = self.decide()
        self.assertEqual(d["result"], "skip")

    def test_persistence_or_release_dir_change_is_red(self):
        self.renovate(14, ["internal/database/monitors.go"])
        d = self.decide()
        self.assertEqual(d["result"], "red")

    def test_prepare_writes_version_and_changelog(self):
        self.renovate(15)
        d = self.decide()
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "VERSION").write_text("0.6.0\n")
            (root / "CHANGELOG.md").write_text("# Changelog\n\n## v0.6.0\n\n- Inicial.\n")
            release.prepare(root, d, "2026-12-14")
            self.assertEqual((root / "VERSION").read_text(), "0.6.1\n")
            self.assertIn("## 0.6.1 — 2026-12-14", (root / "CHANGELOG.md").read_text())

    def test_check_tag_accepts_app_release_pr_only(self):
        self.renovate(16)
        rel = self.git.commit(["VERSION", "CHANGELOG.md"], "Preparar v0.6.1 (#17)", VERSION="0.6.1\n")
        self.api.merged(rel, 17, "kaicorp-release[bot]", "kaicorp-release[bot]",
                        "Preparar v0.6.1", labels=("release-automatica",))
        self.assertEqual(release.check_tag(self.git, self.api, rel), "0.6.1")
        with self.assertRaises(release.Refused):
            release.check_tag(self.git, self.api, self.tagged)

    def test_outside_image_files_do_not_include_ci_or_scripts_on_build_path(self):
        for forbidden in (".github/workflows/ci.yml", ".github/workflows/docker.yml",
                          "scripts/oci-release.py", "scripts/test-container.sh"):
            self.assertFalse(release.outside_image(forbidden), forbidden)


if __name__ == "__main__":
    unittest.main()
