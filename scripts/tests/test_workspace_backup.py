"""Test the offline preflight with synthetic databases only."""
from contextlib import closing
from pathlib import Path
import runpy
import sqlite3
import subprocess
import sys
import tempfile
import unittest


SCRIPT = Path(__file__).parents[1] / "verify-workspace-backup.py"
CHECK = runpy.run_path(str(SCRIPT))


class BackupTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        folder = Path(temp.name)
        self.first = folder / "system #1.db"
        self.second = folder / "spaces?1.db"
        for path in self.first, self.second:
            with closing(sqlite3.connect(path)) as db, db:
                spec = dict(CHECK["COMMON"])
                if path == self.second:
                    spec.update(CHECK["SPACES"])
                for name, fields in spec.items():
                    db.execute(f'CREATE TABLE "{name}" ({", ".join(fields.split())})')
                if path == self.second:
                    db.execute("INSERT INTO subscription_key VALUES (1,randomblob(32))")

    def verify(self):
        CHECK["verify"](self.first, self.second)

    def change(self, path, statement):
        with closing(sqlite3.connect(path)) as db, db:
            db.executescript(statement)

    def test_read_only(self):
        before = {p: p.read_bytes() for p in self.first.parent.iterdir()}
        self.verify()
        self.assertEqual(before, {p: p.read_bytes() for p in self.first.parent.iterdir()})

    def test_wrong_pair(self):
        for a, b in ((self.second, self.first), (self.first, self.first)):
            with self.assertRaises(ValueError):
                CHECK["verify"](a, b)
        self.change(self.first, "CREATE TABLE scope(monitor_id)")
        with self.assertRaisesRegex(ValueError, "workspace tables"):
            self.verify()

    def test_sidecars_and_symlinks(self):
        for suffix in ("-wal", "-shm", "-journal"):
            file = self.second.with_name(self.second.name + suffix)
            file.touch()
            with self.assertRaisesRegex(ValueError, "sidecars"):
                self.verify()
            file.unlink()
        alias = self.first.with_suffix(".link")
        alias.symlink_to(self.first)
        with self.assertRaises(ValueError):
            CHECK["verify"](alias, self.second)

    def test_wrong_column(self):
        self.change(self.second, "ALTER TABLE subscriber RENAME COLUMN prefs TO unrelated")
        with self.assertRaisesRegex(ValueError, "column"):
            self.verify()

    def test_missing_revocations(self):
        self.change(self.first, "DROP TABLE oidc_logout_jtis")
        with self.assertRaisesRegex(ValueError, "table"):
            self.verify()

    def test_invalid_key(self):
        self.change(self.second, "UPDATE subscription_key SET secret=zeroblob(31)")
        with self.assertRaisesRegex(ValueError, "subscription key"):
            self.verify()

    def test_scope_and_foreign_keys(self):
        self.change(self.second, "INSERT INTO monitor(id) VALUES ('example')")
        with self.assertRaisesRegex(ValueError, "without a scope"):
            self.verify()
        self.change(self.second, """
            INSERT INTO scope(monitor_id) VALUES ('example');
            CREATE TABLE parent(id TEXT PRIMARY KEY);
            CREATE TABLE child(id TEXT REFERENCES parent(id));
            INSERT INTO child VALUES ('orphan');
        """)
        with self.assertRaisesRegex(ValueError, "foreign key"):
            self.verify()

    def test_unreadable_cli(self):
        self.first.write_bytes(b"invalid private bytes")
        result = subprocess.run([sys.executable, SCRIPT, self.first, self.second],
                                capture_output=True, check=False)
        self.assertEqual(result.returncode, 1)
        self.assertFalse(result.stdout)
        self.assertNotIn(b"private", result.stderr)
        self.assertNotIn(str(self.first).encode(), result.stderr)
