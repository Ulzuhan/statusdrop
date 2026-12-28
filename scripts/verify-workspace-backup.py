#!/usr/bin/env python3
"""Inspect two detached SQLite online backups before staging a workspace restore."""
import argparse
from contextlib import closing
from pathlib import Path
import sqlite3
import sys


# Validate the columns used by the current release. Extra columns are fine.
COMMON = {
    "monitor": "id name kind target interval_s active public created_at",
    "check_": "id monitor_id ts ok latency_ms code err",
    "incident": "id monitor_id opened_at closed_at title updates",
    "day_rollup": "monitor_id day up down p95_ms",
    "oidc_sessions": "id subject sid username access_token expires_at",
    "oidc_logout_jtis": "jti expires_at",
}
SPACES = {
    "space": "id owner name personal public_title team_title revision",
    "scope": "monitor_id space_id published shared",
    "reader": "id space_id email subject expires",
    "manual_issue": "incident_id",
    "page_design": "space_id slug spec",
    "alert_rule": "space_id id spec",
    "streak": "space_id rule monitor failures successes notified",
    "sample_event": "seq space_id rule monitor ts ok ms",
    "channel": "space_id kind destination lang",
    "maintenance": "space_id id spec starts ends",
    "delivery": "seq space_id kind monitor channel ref recipient created due attempts state lang",
    "subscriber": "id space_id email prefs requested confirmed",
    "subscription_key": "id secret",
}


def inspect(path, *, workspaces):
    if path.is_symlink() or not path.is_file() or path.stat().st_size == 0:
        raise ValueError("expected a non-empty, regular snapshot")
    for suffix in ("-wal", "-shm", "-journal"):
        sibling = path.with_name(path.name + suffix)
        if sibling.exists() or sibling.is_symlink():
            raise ValueError("expected a detached SQLite backup without sidecars")
    # The inputs must be closed snapshots, never live files. immutable avoids
    # creating WAL sidecars or taking write locks on the backup directory.
    uri = path.resolve().as_uri() + "?mode=ro&immutable=1"
    with closing(sqlite3.connect(uri, uri=True)) as db:
        db.execute("PRAGMA query_only=ON")
        db.execute("PRAGMA trusted_schema=OFF")
        if db.execute("PRAGMA integrity_check").fetchone() != ("ok",):
            raise ValueError("SQLite integrity check failed")
        if db.execute("PRAGMA foreign_key_check").fetchone() is not None:
            raise ValueError("broken foreign key")
        tables = {row[0] for row in db.execute("SELECT name FROM sqlite_schema WHERE type='table'")}
        required = dict(COMMON)
        if workspaces:
            required.update(SPACES)
        elif SPACES.keys() & tables:
            raise ValueError("workspace tables found in installation snapshot")
        for table, fields in required.items():
            if table not in tables:
                raise ValueError("missing required table")
            columns = {r[0] for r in db.execute("SELECT name FROM pragma_table_info(?)", (table,))}
            if not set(fields.split()) <= columns:
                raise ValueError("missing required column")
        if not workspaces:
            return
        if db.execute("SELECT 1 FROM monitor m LEFT JOIN scope s ON m.id=s.monitor_id "
                      "WHERE s.monitor_id IS NULL LIMIT 1").fetchone():
            raise ValueError("workspace monitor without a scope")
        if db.execute("SELECT count(*) FROM subscription_key WHERE id=1 "
                      "AND typeof(secret)='blob' AND length(secret)=32").fetchone() != (1,):
            raise ValueError("missing subscription key")


def verify(installation, workspaces):
    if installation.samefile(workspaces):
        raise ValueError("expected two distinct snapshots")
    inspect(installation, workspaces=False)
    inspect(workspaces, workspaces=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("installation", type=Path)
    parser.add_argument("workspaces", type=Path)
    args = parser.parse_args()
    try:
        verify(args.installation, args.workspaces)
    except ValueError as exc:
        print(f"Backup pair rejected: {exc}", file=sys.stderr)
        return 1
    except (OSError, sqlite3.Error):
        print("Backup pair rejected: missing, unreadable or invalid database", file=sys.stderr)
        return 1
    print("OK: installation and workspace snapshots passed the structural checks")
    return 0


if __name__ == "__main__":
    sys.exit(main())
