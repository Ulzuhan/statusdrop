# Contracts — StatusDrop v0.7.1

The following routes describe the default configuration. See [workspaces](docs/workspaces.md) for opt-in APIs, storage and the dashboard destination after SSO.

## Routes

| Method | Path | Auth | Contract |
|---|---|---|---|
| `GET`, `HEAD` | `/healthz` | no | `200 {"status":"ok"}` (`HEAD`: 200, empty body) |
| `GET`, `HEAD` | `/robots.txt` | no, cached 24 h | `200 text/plain; charset=utf-8`: allows `/`, disallows `/admin/`, `/auth/`, `/api/auth/` |
| `GET`, `HEAD` | `/static/kaicorp-mark.png` | no, cached 24 h | the KaiCorp Labs mark, embedded in the binary |
| `GET`, `HEAD` | `/static/ui/site.css`, `/static/ui/app.js` | no | Embedded styles and React module. The script is omitted for Go-only builds without a bundle. |
| `GET`, `HEAD` | `/` | no, no-store | HTML for public monitors and their open incidents. Updates every 60 s while visible. Favicon is red for an incident, green for full operational coverage, neutral otherwise. `/?sso=1` redirects `302` to `/admin`. |
| `GET`, `HEAD`, `OPTIONS` | `/api/status.json` | no, cached 15 s, CORS `*`, CORP cross-origin | `{"monitors":[{"id","name","kind","active","up","status","up_24h","down_24h","uptime_pct_24h","latency_p95_24h","incident"}],"incidents":[...]}`, only `public = 1` |
| `GET`, `HEAD`, `OPTIONS` | `/api/monitors/{id}/uptime?days=90` | no, CORS `*`, CORP cross-origin | series for a badge; `404` if the monitor does not exist or has `public = 0` |
| `GET`, `HEAD`, `OPTIONS` | `/badge/{id}.svg` | no, cached 60 s, CORS `*`, CORP cross-origin | `up 99.9%` (`?days=1-90`, default 30, with `<title>`); `404` if the monitor does not exist or has `public = 0` |
| `GET`, `POST` | `/admin`, `/admin/ui/*` | session + administrator + CSRF | HTML panel with native forms and React dialogs, `?visibility=public\|internal` filter, visibility column (Public/Internal), last check, monitor editing, open and recently closed incidents, sign-out. Without a session, a browser (`Accept: text/html`) gets `303` to `/auth/login`, anything else `401`; a user who is not an administrator gets `403` |
| `CRUD` | `/admin/monitors`, `/admin/monitors/{id}/checks`, `/admin/incidents` | session + administrator + CSRF | JSON API for monitors (`public` 0\|1, `0` when omitted), check history (`?limit=1-200`) and incidents, behind `http.CrossOriginProtection`. Mutations require `Content-Type: application/json` (`415`) and strict decoding (`400`) |
| `GET` | `/auth/login`, `/auth/callback` | rate limited per IP (`429`, `Retry-After: 60`) | Authorization Code with mandatory PKCE S256, `client_secret_post`, `ES256`/`RS256`, state cookie sealed with AES-256-GCM. The callback lands on `/admin` |
| `GET` | `/auth/me` | — | the current session, if any |
| `POST` | `/auth/logout` | CSRF | `POST` only (`405` otherwise): deletes the server-side session and clears the cookies |
| `POST` | `/api/auth/backchannel-logout` | provider signature, rate limited | signed `logout_token` (`ES256`/`RS256`) with `sub` and/or `sid`, `application/x-www-form-urlencoded`, replay protection on `jti`, `Cache-Control: no-store`, `Pragma: no-cache` |

Every response carries `Content-Security-Policy: default-src 'self';
style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors
'none'; base-uri 'none'; form-action 'self';` and, outside dev mode, HSTS.
With OIDC configured, `form-action` also allows the issuer's origin
(`scheme://host`): an `/admin` form posted after the session ended is
redirected through `/auth/login` to the provider, and browsers check
`form-action` on every hop.

## Display preferences

The public board and administration panel accept `lang=en`, `es`, `fr` or
`de` and `kc_theme=system`, `light` or `dark`. Defaults are English and the
system theme. The public snapshot omits targets and private monitors.
With JavaScript disabled the browser refreshes the public HTML every minute.
The interactive board uses the same public API for its 7, 30 and 90 day
histories. Percentages divide successful checks by all recorded checks.
An unmeasured interval has no percentage. Days use UTC. When an active
monitor misses three expected intervals, the public snapshot reports
`no_data` and `up: false` until a new sample arrives. Pauses and open
incidents retain priority. Recorded counts and percentages do not change.

## Sessions and administrators

- With OIDC configured, StatusDrop refuses to start unless
  `STATUSDROP_ADMIN_GROUP` or `STATUSDROP_ADMIN_USERS` names the
  administrators. With neither, only dev mode administers.
- The session cookie carries identity; the access token stays server-side,
  sealed, in `oidc_sessions`. Each request re-authorizes against UserInfo with
  it, and fails closed when the provider does not answer.
- Groups come from UserInfo, or, when UserInfo has no `groups` (Supabase
  GoTrue), from the access token verified against JWKS.
- A session expires with its access token, and never later than
  `STATUSDROP_SESSION_TTL_HOURS` (1 to 24, default 12). There is no refresh.

## Storage

- **Visibility (`monitor.public`):** a new store creates the column with
  `DEFAULT 0`, so monitors start internal. A store from before 0.6.0 gains it
  through an idempotent additive migration
  (`ALTER TABLE monitor ADD COLUMN public INTEGER NOT NULL DEFAULT 1`), which
  keeps its existing monitors public. Store contract `statusdrop-sqlite-v1`:
  an earlier release can run on the same database.
- **Transactions:** every transaction starts `IMMEDIATE` (`_txlock=immediate`).
  `/` and `/api/status.json` cache `UptimeWindowAll` for 5 s, invalidated by
  `db.CheckVersion()`.
- **Retention:** raw checks for `STATUSDROP_RETENTION_DAYS`, then
  `day_rollup`. A single writer: checks and migrations run in the same process.

## Outbound connections

- **Dial-time SSRF guard:** probes and the webhook refuse loopback, private,
  link-local, multicast, unspecified and the reserved ranges listed in
  [DEPLOYMENT.md](DEPLOYMENT.md#egress-and-probes), after DNS resolution and
  for IPv4-mapped IPv6. `STATUSDROP_ALLOW_PRIVATE_TARGETS` opens them for
  probes and `STATUSDROP_WEBHOOK_ALLOW_PRIVATE` for the webhook, separately.
  Neither client uses a proxy from the environment.
- **Webhooks:** a bounded queue (64 events) with short retries for
  `incident.opened`, `incident.updated` and `incident.closed` to
  `STATUSDROP_WEBHOOK_URL`, signed `X-StatusDrop-Signature: sha256=<hex>` when
  `STATUSDROP_WEBHOOK_SECRET` is set.
- **Rate limiting:** `X-Forwarded-For` and `X-Real-IP` count only when
  `RemoteAddr` is in `STATUSDROP_TRUSTED_PROXIES`; at most 10,000 tracked
  visitors.

## Prober

- An optional [deployment window](DEPLOYMENT.md#deployment-windows) excludes
  a matching failed public probe from samples and incident streaks. It never
  creates a successful sample, resets a streak or closes an incident. The
  monitor stays active and the next check runs on its usual schedule.

- `Start` dispatches probes asynchronously (`dispatchDue`), at most 32 at once,
  so slow monitors never stall the 1 s ticker; `inFlight` prevents a second
  probe of a monitor still running. HTTP does not follow redirects; timeout
  `STATUSDROP_TIMEOUT_MS`; idle connections close on shutdown.
- A GET that encounters a connection reset while reading, before an HTTP
  response is available, can make one extra application attempt after an
  80–179 ms delay. The retry uses a new connection pool, the same dial
  policy and the original deadline. A returned HTTP status always counts
  as the result. Both attempts contribute to one latency measurement.
- `STATUSDROP_FAIL_THRESHOLD` failures in a row open an incident titled
  "<name> is failing" (`CreateIncidentStrict`: a unique index never stacks two
  open incidents, and it reopens if an operator closes one while the target is
  still down). `STATUSDROP_OK_THRESHOLD` successes in a row close it. If reading
  or closing the incident fails, the next successful probe retries the transition.
  A new failure resets the streak. The policy for manual incidents still applies
  on every retry. Only the successful transition queues a recovery event. Probes
  cancelled by shutdown are discarded, not counted as failures.
- `statusdrop health` asks `http://127.0.0.1:<STATUSDROP_PORT>/healthz`
  (3 s timeout), for a `HEALTHCHECK` with no other tools.

## Retention sizing

Run `STATUSDROP_VOLUME_TEST=1 go test -count=1 -v -run '^TestRetentionVolume$' ./internal/database`
with at least 2 GiB free in the temporary directory. This optional test builds
a synthetic 91-day history for 13 monitors at 30-second intervals. It checks
the retained window and availability, repeats the purge and measures SQLite
storage including the WAL. Budget for peak space before pruning and the
retained deployment snapshots. Measure your own traffic before changing a
retention period.
