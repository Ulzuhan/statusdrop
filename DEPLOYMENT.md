# Deploying StatusDrop

One container runs the Go binary with its embedded interface and prober.
SQLite persists on a volume. The Docker build compiles the React interface in
a separate Node.js stage. When building from source outside Docker, use
`make build` to include the interactive dashboard.

```
internet ──▶ reverse proxy (TLS) ──▶ 127.0.0.1:3468 ──▶ statusdrop ──▶ /data/statusdrop.db
                                                         statusdrop ──443 out──▶ your targets
```

```bash
cp .env.example .env      # fill it in, see below
sudo install -d -m 0700 -o 10001 -g 10001 /srv/statusdrop/data
docker compose up -d
curl -s http://127.0.0.1:3468/api/status.json
```

`compose.yaml` runs the image read-only, without capabilities, as uid 10001,
with `statusdrop health` as its healthcheck. Pin a release and its digest in
production.

Backup: `sqlite3 statusdrop.db ".backup copy.db"`, then
`PRAGMA integrity_check` on the copy. Never `cp` a live database with its WAL.

## Who sees what

- **Public, no sign-in:** `/`, `/api/status.json`, `/badge/{id}.svg` and
  `/api/monitors/{id}/uptime` show only monitors made public, and the
  incidents of those monitors. An internal monitor answers `404` there.
- **`/admin`:** every monitor, its check history, incidents and settings. It
  requires a session and an administrator.

A new monitor is internal until someone makes it public, from the form or with
`"public": 1` in the JSON API. A database from before 0.6.0 keeps its monitors
public, as they were.

## Egress and probes

StatusDrop is the exception to a default-deny egress policy: allow 443 out
(and the TCP ports you monitor) to the targets you configure.

Probes never follow redirects and ignore `HTTP_PROXY`. The check runs when the
connection is made, after DNS, so rebinding cannot get past it. Blocked by
default: loopback, private (RFC 1918 and `fc00::/7`), link-local, multicast,
unspecified, `0.0.0.0/8`, CGNAT `100.64.0.0/10`, `192.0.0.0/24`,
`198.18.0.0/15`, `240.0.0.0/4` with broadcast, NAT64 (`64:ff9b::/96`,
`64:ff9b:1::/48`) and 6to4 (`2002::/16`), including IPv4-mapped IPv6.

- `STATUSDROP_ALLOW_PRIVATE_TARGETS=true` lets probes reach those ranges, to
  monitor an intranet.
- `STATUSDROP_WEBHOOK_ALLOW_PRIVATE=true` does the same for the webhook,
  separately. Opening one never opens the other.

## Deployment windows

To exclude a short planned interruption, atomically replace a file named
`<STATUSDROP_DB_PATH>.deployments.json` beside the database. Use a regular
file up to 64 KiB, readable by the application. Map public monitor IDs to
Unix seconds in UTC. The start is inclusive and the end exclusive.

```json
{"8fe171ef-fffb-4908-9271-9a5ed0721acd":{"start":1800000000,"end":1800000090}}
```

Publish the window at cutover. Shorten it to the actual end on success or
rollback and keep it available for in-flight probes. A window over 90 seconds
is invalid. With a file present, a fast failed public probe waits up to two
seconds for the deployment signal before recording the result. Missing or
invalid data keeps the failure. Only failed probes overlapping a valid window
for that monitor are excluded from statistics and incident counters. A
successful probe still counts. Removing the file disables this feature.

## Behind a reverse proxy

Set `STATUSDROP_TRUSTED_PROXIES` to the proxy's IP or CIDR (for example
`127.0.0.1` or `10.0.0.0/8`). Only then does the sign-in rate limit read the
client from `X-Forwarded-For`, right to left, skipping trusted hops. Without it
the forwarding headers are ignored, so nobody can spoof their address.

## Identity provider

Any OpenID Connect provider works: Authentik, Keycloak, Zitadel or Supabase
Auth (GoTrue). It guards `/admin` only.

- **Discovery** at `<issuer>/.well-known/openid-configuration`. Set
  `STATUSDROP_OIDC_ISSUER` to that issuer. If StatusDrop reaches the provider
  by an internal address, set `STATUSDROP_OIDC_INTERNAL_BASE` as well.
- **The client:** Authorization Code with PKCE S256, the secret sent in the
  request body (`client_secret_post`), ID tokens signed `ES256` or `RS256`.
  Register `https://status.example.com/auth/callback` as redirect URI and
  `https://status.example.com/api/auth/backchannel-logout` as back-channel
  logout URI.
- **Groups:** read from UserInfo when it carries `groups`, otherwise from the
  access token, verified against the provider's keys. Supabase GoTrue works
  this way: its UserInfo returns only `sub`.

### Administrators

Name them, or StatusDrop refuses to start: with OIDC configured, it needs
`STATUSDROP_ADMIN_GROUP` or `STATUSDROP_ADMIN_USERS`.

- `STATUSDROP_ADMIN_GROUP`: members of this group administer. Case does not
  matter. When it is set, `STATUSDROP_ADMIN_USERS` is ignored.
- `STATUSDROP_ADMIN_USERS`: a comma-separated list, matched against
  `preferred_username`, else the email, else the subject.
- `STATUSDROP_REQUIRED_GROUP` (optional): without this group, no session is
  accepted at all.

A signed-in user who is not an administrator gets `403` on `/admin`.

### Sessions

StatusDrop keeps the access token server-side, sealed, and asks UserInfo with
it on every request. A revoked token or a deleted user loses access at once,
and so does everyone while the provider does not answer: nothing is granted
from a cached copy. With GoTrue, where groups live in the access token, a
change of groups takes effect when that token expires.

A session lasts as long as the access token issued at sign-in, and never longer
than `STATUSDROP_SESSION_TTL_HOURS` (1 to 24, default 12). Tokens are not
refreshed: when it expires, you sign in again. Signing out and a back-channel
logout from the provider end a session; rotating `STATUSDROP_SESSION_SECRET`
ends all of them.

`/?sso=1` and every sign-in land on `/admin`. Without a session, `/admin`
sends a browser to `/auth/login`.

## Webhooks

`STATUSDROP_WEBHOOK_URL` receives `incident.opened`, `incident.updated` and
`incident.closed` as JSON, from a bounded queue of 64 events with short
retries. With `STATUSDROP_WEBHOOK_SECRET`, each request carries
`X-StatusDrop-Signature: sha256=<hex>`, an HMAC-SHA256 of the body.

## KaiCorp Labs

Set `KAICORP_FOOTER_LINKS` to any value to show the KaiCorp Labs app switcher
in the header and the family's links in the footer. Without it, the footer
only credits KaiCorp Labs.

## Settings

| Variable | Default | Meaning |
|---|---|---|
| `STATUSDROP_TITLE` | `StatusDrop` | Page title and heading |
| `STATUSDROP_HOST` | `0.0.0.0` | Listen address |
| `STATUSDROP_PORT` | `3468` | Listen port |
| `STATUSDROP_PUBLIC_URL` | `http://localhost:3468` | Public base URL |
| `STATUSDROP_DB_PATH` | `./data/statusdrop.db` | SQLite file (`/data/statusdrop.db` in the image) |
| `STATUSDROP_SESSION_SECRET` | random per start | 32 bytes or more; shorter refuses to start outside dev mode |
| `STATUSDROP_SESSION_TTL_HOURS` | `12` | Longest session, 1 to 24 |
| `STATUSDROP_OIDC_ISSUER` | — | Provider issuer |
| `STATUSDROP_OIDC_INTERNAL_BASE` | — | Internal address of the provider |
| `STATUSDROP_OIDC_CLIENT_ID`, `STATUSDROP_OIDC_CLIENT_SECRET` | — | OIDC client |
| `STATUSDROP_OIDC_REDIRECT_URI` | `http://localhost:3468/auth/callback` | Must match the provider |
| `STATUSDROP_ADMIN_GROUP` | — | Group that administers |
| `STATUSDROP_ADMIN_USERS` | — | Users who administer, if there is no group |
| `STATUSDROP_REQUIRED_GROUP` | — | Group every session needs |
| `STATUSDROP_ACCOUNT_URL` | — | "Account" link on the public page, "Your account" in `/admin` |
| `STATUSDROP_ENROLL_URL` | — | "Sign up" link on the public page |
| `STATUSDROP_CHECK_INTERVAL_S` | `30` | Default probe interval, 10 to 3600 |
| `STATUSDROP_TIMEOUT_MS` | `8000` | Probe timeout, 500 to 30000 |
| `STATUSDROP_FAIL_THRESHOLD` | `3` | Failures in a row that open an incident |
| `STATUSDROP_OK_THRESHOLD` | `2` | Successes in a row that close it |
| `STATUSDROP_RETENTION_DAYS` | `90` | Days of raw checks before daily rollups |
| `STATUSDROP_ALLOW_PRIVATE_TARGETS` | `false` | Probes may reach private ranges |
| `STATUSDROP_WEBHOOK_URL` | — | Incident webhook |
| `STATUSDROP_WEBHOOK_SECRET` | — | HMAC key for the webhook |
| `STATUSDROP_WEBHOOK_TIMEOUT_MS` | `5000` | Webhook timeout, 500 to 30000 |
| `STATUSDROP_WEBHOOK_ALLOW_PRIVATE` | `false` | The webhook may reach private ranges |
| `STATUSDROP_TRUSTED_PROXIES` | — | Proxies allowed to set `X-Forwarded-For` |
| `KAICORP_FOOTER_LINKS` | — | KaiCorp Labs switcher and footer |
| `STATUSDROP_DEV_MODE` | `false` | Development only; without OIDC it refuses any host but loopback |

## Weekly automatic release

The schedule targets Monday at 14:17 UTC. The first scheduled attempt
reports the approximate delay in the job summary. Check the event creation
time separately from the runner start time before retrying.

Only `release` can open a pull request. With a valid `manual` policy and a
reason in `release/deploy.json`, an image change reports `manual` and the
review instructions. A `skip` explains why there is nothing to release
automatically. Neither outcome requests a write token. An explicit dry run
still checks read access. Invalid policies and failed safety checks remain
errors. The tag check verifies the policy at the release commit and at the
checked-out tip of `main`.
