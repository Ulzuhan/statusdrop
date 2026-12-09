package database

import "fmt"

func (db *DB) Migrate() error {
	preQueries := []string{
		`CREATE TABLE IF NOT EXISTS oidc_sessions (
			id TEXT PRIMARY KEY, subject TEXT NOT NULL, sid TEXT NOT NULL,
			username TEXT NOT NULL, access_token TEXT NOT NULL, expires_at INTEGER NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_oidc_sessions_subject ON oidc_sessions(subject);`,
		`CREATE INDEX IF NOT EXISTS idx_oidc_sessions_sid ON oidc_sessions(sid);`,
		`CREATE INDEX IF NOT EXISTS idx_oidc_sessions_expiry ON oidc_sessions(expires_at);`,
		`CREATE TABLE IF NOT EXISTS oidc_logout_jtis (jti TEXT PRIMARY KEY, expires_at INTEGER NOT NULL);`,
		`CREATE INDEX IF NOT EXISTS idx_oidc_logout_jtis_expiry ON oidc_logout_jtis(expires_at);`,
		`CREATE TABLE IF NOT EXISTS monitor (
			id TEXT PRIMARY KEY, name TEXT NOT NULL, kind TEXT NOT NULL DEFAULT 'http',
			target TEXT NOT NULL, interval_s INTEGER NOT NULL DEFAULT 30, active INTEGER NOT NULL DEFAULT 1,
			public INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_monitor_created_at ON monitor(created_at ASC);`,
		`CREATE TABLE IF NOT EXISTS check_ (
			id INTEGER PRIMARY KEY AUTOINCREMENT, monitor_id TEXT NOT NULL REFERENCES monitor(id) ON DELETE CASCADE,
			ts INTEGER NOT NULL, ok INTEGER NOT NULL, latency_ms INTEGER NOT NULL DEFAULT 0,
			code INTEGER NOT NULL DEFAULT 0, err TEXT NOT NULL DEFAULT ''
		);`,
		`CREATE INDEX IF NOT EXISTS idx_check_monitor_ts_covering ON check_(monitor_id, ts DESC, ok, latency_ms);`,
		`DROP INDEX IF EXISTS idx_check_monitor_ts;`,
		`CREATE INDEX IF NOT EXISTS idx_check_ts_covering ON check_(ts, monitor_id, ok, latency_ms);`,
		`DROP INDEX IF EXISTS idx_check_ts;`,
		`CREATE TABLE IF NOT EXISTS incident (
			id TEXT PRIMARY KEY, monitor_id TEXT NOT NULL REFERENCES monitor(id) ON DELETE CASCADE,
			opened_at INTEGER NOT NULL, closed_at INTEGER, title TEXT NOT NULL DEFAULT '',
			updates TEXT NOT NULL DEFAULT '[]'
		);`,
		`CREATE INDEX IF NOT EXISTS idx_incident_monitor_opened ON incident(monitor_id, opened_at DESC);`,
		`DROP INDEX IF EXISTS idx_incident_monitor;`,
		`CREATE INDEX IF NOT EXISTS idx_incident_opened_at ON incident(opened_at DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_incident_open ON incident(opened_at DESC) WHERE closed_at IS NULL;`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_open_incident_per_monitor ON incident(monitor_id) WHERE closed_at IS NULL;`,
		`CREATE TABLE IF NOT EXISTS day_rollup (
			monitor_id TEXT NOT NULL REFERENCES monitor(id) ON DELETE CASCADE,
			day TEXT NOT NULL, up INTEGER NOT NULL DEFAULT 0, down INTEGER NOT NULL DEFAULT 0,
			p95_ms INTEGER NOT NULL DEFAULT 0, PRIMARY KEY (monitor_id, day)
		);`,
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin migration tx: %w", err)
	}
	defer tx.Rollback()

	for _, q := range preQueries {
		if _, err := tx.Exec(q); err != nil {
			return fmt.Errorf("migration query failed (%s): %w", q, err)
		}
	}

	hasPublic, err := func() (bool, error) {
		rows, err := tx.Query(`PRAGMA table_info(monitor);`)
		if err != nil {
			return false, err
		}
		defer rows.Close()
		for rows.Next() {
			var cid, notnull, pk int
			var name, colType string
			var dflt *string
			if err := rows.Scan(&cid, &name, &colType, &notnull, &dflt, &pk); err != nil {
				return false, err
			}
			if name == "public" {
				return true, nil
			}
		}
		return false, rows.Err()
	}()
	if err != nil {
		return fmt.Errorf("inspect monitor columns: %w", err)
	}
	if !hasPublic {
		// A store from before 0.6.0 only had public monitors: they stay
		// public. A new store creates the column private by default above.
		if _, err := tx.Exec(`ALTER TABLE monitor ADD COLUMN public INTEGER NOT NULL DEFAULT 1;`); err != nil {
			return fmt.Errorf("add monitor.public column: %w", err)
		}
	}
	if _, err := tx.Exec(`CREATE INDEX IF NOT EXISTS idx_monitor_public_created_at ON monitor(public, created_at ASC);`); err != nil {
		return fmt.Errorf("create monitor public index: %w", err)
	}
	return tx.Commit()
}
