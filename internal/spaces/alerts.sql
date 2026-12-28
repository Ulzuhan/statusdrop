-- Only installed on the workspace database. A trigger records new samples in
-- the same commit as the probe. Existing history is deliberately never replayed.
CREATE TABLE IF NOT EXISTS alert_rule (
 space_id TEXT REFERENCES space(id), id TEXT, spec TEXT NOT NULL, PRIMARY KEY(space_id,id)
);
CREATE TABLE IF NOT EXISTS channel (
 space_id TEXT REFERENCES space(id), kind TEXT, destination TEXT NOT NULL, lang TEXT NOT NULL,
 PRIMARY KEY(space_id,kind)
);
CREATE TABLE IF NOT EXISTS maintenance (
 space_id TEXT REFERENCES space(id), id TEXT, spec TEXT NOT NULL, starts INTEGER, ends INTEGER,
 PRIMARY KEY(space_id,id)
);
CREATE TABLE IF NOT EXISTS streak (
 space_id TEXT, rule TEXT, monitor TEXT, failures INTEGER, successes INTEGER, notified INTEGER,
 PRIMARY KEY(space_id,rule,monitor),
 FOREIGN KEY(space_id,rule) REFERENCES alert_rule(space_id,id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS sample_event (
 seq INTEGER PRIMARY KEY, space_id TEXT, rule TEXT, monitor TEXT, ts INTEGER, ok INTEGER, ms INTEGER,
 FOREIGN KEY(space_id,rule) REFERENCES alert_rule(space_id,id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS subscriber (
 id TEXT PRIMARY KEY, space_id TEXT REFERENCES space(id), email TEXT NOT NULL,
 prefs TEXT NOT NULL, requested INTEGER NOT NULL, confirmed INTEGER NOT NULL DEFAULT 0,
 UNIQUE(space_id,email)
);
CREATE TABLE IF NOT EXISTS delivery (
 seq INTEGER PRIMARY KEY AUTOINCREMENT, space_id TEXT REFERENCES space(id), kind TEXT NOT NULL,
 monitor TEXT NOT NULL DEFAULT '', channel TEXT NOT NULL DEFAULT 'email', ref TEXT NOT NULL DEFAULT '',
 recipient TEXT NOT NULL DEFAULT '', created INTEGER NOT NULL, due INTEGER NOT NULL DEFAULT 0,
 attempts INTEGER NOT NULL DEFAULT 0, state TEXT NOT NULL DEFAULT 'queued', lang TEXT NOT NULL DEFAULT 'en'
);
CREATE INDEX IF NOT EXISTS delivery_queue ON delivery(due,seq) WHERE state='queued';
-- Only unresolved transitions can delay another message for this recipient.
CREATE INDEX IF NOT EXISTS delivery_transitions ON delivery(space_id,monitor,channel,recipient,seq)
 WHERE state='queued' AND kind IN ('down','slow','up');
CREATE INDEX IF NOT EXISTS delivery_history ON delivery(space_id,seq);
CREATE INDEX IF NOT EXISTS delivery_recipient ON delivery(recipient) WHERE recipient!='';

CREATE TRIGGER IF NOT EXISTS observe_check AFTER INSERT ON check_ BEGIN
 INSERT INTO sample_event(space_id,rule,monitor,ts,ok,ms)
 SELECT r.space_id,r.id,NEW.monitor_id,NEW.ts,NEW.ok,NEW.latency_ms
 FROM scope s JOIN alert_rule r ON s.space_id=r.space_id JOIN monitor m ON m.id=s.monitor_id
 WHERE s.monitor_id=NEW.monitor_id AND m.active=1 AND json_extract(r.spec,'$.on')
 AND NEW.monitor_id IN (SELECT value FROM json_each(r.spec,'$.ids'));
END;
CREATE TRIGGER IF NOT EXISTS reset_monitor AFTER UPDATE OF target,active,interval_s ON monitor
WHEN OLD.target!=NEW.target OR OLD.active!=NEW.active OR OLD.interval_s!=NEW.interval_s BEGIN
 DELETE FROM sample_event WHERE monitor=NEW.id;
 DELETE FROM streak WHERE monitor=NEW.id;
 DELETE FROM delivery WHERE monitor=NEW.id AND state='queued' AND recipient='';
END;
CREATE TRIGGER IF NOT EXISTS unpublish_alerts AFTER UPDATE OF published ON scope WHEN NEW.published=0 BEGIN
 DELETE FROM delivery WHERE monitor=NEW.monitor_id AND recipient!='' AND state='queued';
END;
CREATE TRIGGER IF NOT EXISTS forget_subscriber AFTER DELETE ON subscriber BEGIN
 DELETE FROM delivery WHERE recipient=OLD.id;
END;

-- Only published services generate subscriber mail. Recheck both permissions
-- and preferences immediately before transport, including on retries.
CREATE VIEW IF NOT EXISTS incident_audience AS
 SELECT s.monitor_id, s.space_id, u.id FROM scope s JOIN subscriber u ON u.space_id=s.space_id
 WHERE s.published=1 AND u.confirmed>0 AND json_extract(u.prefs,'$.updates')
 AND s.monitor_id IN (SELECT value FROM json_each(u.prefs,'$.ids'))
 AND NOT EXISTS(SELECT 1 FROM maintenance w WHERE w.space_id=s.space_id
 AND unixepoch()>=w.starts AND unixepoch()<w.ends
 AND s.monitor_id IN (SELECT value FROM json_each(w.spec,'$.ids')));
CREATE TRIGGER IF NOT EXISTS announce_issue AFTER INSERT ON incident WHEN NEW.closed_at IS NULL BEGIN
 INSERT INTO delivery(space_id,kind,monitor,ref,recipient,created)
 SELECT space_id,'down',monitor_id,NEW.id,id,unixepoch() FROM incident_audience WHERE monitor_id=NEW.monitor_id;
END;
CREATE TRIGGER IF NOT EXISTS announce_resolution AFTER UPDATE OF closed_at ON incident
WHEN OLD.closed_at IS NULL AND NEW.closed_at IS NOT NULL BEGIN
 INSERT INTO delivery(space_id,kind,monitor,ref,recipient,created)
 SELECT space_id,'up',monitor_id,NEW.id,id,unixepoch() FROM incident_audience WHERE monitor_id=NEW.monitor_id;
END;
CREATE INDEX IF NOT EXISTS subscriber_requests ON subscriber(email,requested);
CREATE TABLE IF NOT EXISTS subscription_key (id INTEGER PRIMARY KEY, secret BLOB NOT NULL);
INSERT OR IGNORE INTO subscription_key VALUES (1, randomblob(32));
