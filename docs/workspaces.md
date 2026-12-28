# StatusDrop workspaces

The opt-in feature uses the installation's existing OpenID Connect client configuration and a separate store for all user-owned monitors. The default remains off. Build the interface with `npm --prefix web ci` and `npm --prefix web run build` before compiling the Go binary. Both dashboard and reader pages require JavaScript.

## Identity and consent

Use a dedicated client approved for regular users. In KaiCorp Account the tool group is `statusdrop` and the separate, non-requestable administrator group is `statusdrop-admins`. The old admin-only client's binding alone cannot admit regular users. Keep that client and its configuration available for rollback. Do not expose administrator membership through self-service.

For an isolated Account environment, register a confidential OAuth client with an exact `/auth/callback` redirect, code flow, PKCE S256 and the signed `/api/auth/backchannel-logout` endpoint. The following catalog entry illustrates the tool configuration for KaiCorp Account. Provision roles separately. Never repurpose an existing admin grant.

```sql
INSERT INTO account.grupos(nombre,titulo,descripcion,url,tipo,solicitable,orden)
VALUES ('statusdrop','StatusDrop','Monitor your services and share their status.',
        'https://status.kaicorplabs.com','herramienta',true,80)
ON CONFLICT (nombre) DO NOTHING;
```

Bind the new client with Account's `account vincular statusdrop <client_id>` operation. The installation owner needs membership in both groups. Confirm the signed groups include both for the owner and only the tool group for an ordinary user. An existing installation with an admin-only tool group must keep that group non-requestable.

```dotenv
STATUSDROP_WORKSPACES=true
STATUSDROP_REQUIRED_GROUP=statusdrop
STATUSDROP_ADMIN_GROUP=statusdrop-admins
```

Set the existing issuer, client ID, client secret, redirect URI, public URL, session secret and account URL for that environment. The subject key uses the issuer URL and OIDC subject. Keep the issuer spelling stable. Invitations use verified email, expire after seven days and require explicit acceptance. Afterwards access belongs to the subject. The invitation appears in the matching user's dashboard. With SMTP enabled, StatusDrop also emails a link to the dashboard.

## Storage and recovery

The existing database at `STATUSDROP_DB_PATH` retains installation monitors, deployment exclusions, checks, incidents, rollups and server-side authentication. The sibling file `<STATUSDROP_DB_PATH>.spaces.db` holds workspace metadata, grants, user monitors, samples and incidents. Keep both on persistent storage. Back up both via SQLite online backup or while stopped. Copying only an open main file can omit WAL data. To disable workspaces, turn off the flag and restart. Revert the OIDC client and group configuration together if restoring the old admin-only entry point. Keep the sibling database for reactivation.

The original prober keeps its private-target setting, hook and deployment file. The separate user prober always uses the restricted dialer with no installation webhook. User monitors require a public HTTPS hostname on port 443 without credentials, query parameters or fragments. Limits are 20 monitors and 50 readers or pending invitations per workspace, one personal workspace and five additional workspaces per owner. Probe frequency is 30 to 3600 seconds. Pausing and unpublishing preserve recorded measurements. Manual incidents require manual resolution.

The signed-in workspace list returns the current limits for named workspaces,
monitors, readers and invitation emails per 24 hours. Paused monitors count
toward the limit. An active monitor with no sample for three expected
intervals carries `stale: true`. This flag does not create incidents or
alerts. The check interval and target remain private to the owner.

## HTTP interface

- `/app` requires a live OIDC session. `/?sso=1` enters this dashboard when enabled. The profile menu links administrators to `/admin`.
- `/s/{space}` displays explicitly published services. `/s/{space}/feed.xml` exposes the same public incidents in RSS. Empty public pages have no public data.
- `/team/{space}` displays the services selected for accepted readers. Links grant no membership. Both reader routes serve generic HTML shells. The JSON APIs enforce access on every request.
- `GET /api/spaces` lists the caller's spaces and pending invitations. `POST /api/spaces` creates a named space or idempotently obtains the personal space.
- `GET /api/spaces/{space}?days=1` is owner-only. Readers use `GET /api/boards/{public|team}/{space}`. Neither reader projection contains targets, check errors, addresses of members, or settings.
- `POST /api/spaces/{space}/{action}` accepts `monitor`, `pause`, `resume`, `incident`, `update`, `resolve`, `rename`, `page`, `invite`, `accept` and `remove`. Mutations require a session, same-origin protection, JSON, and `X-StatusDrop: 1`. Owner changes include the current settings revision. A stale edit returns 409. Newly public services require explicit confirmation.
- Display options are `lang=en|es|fr|de` and `kc_theme=system|dark|light`. Labels and timestamps are localized. User-entered names, titles and updates keep their original text.

## Public page editor

Owners open **Status pages → Customize** or `/app?view=editor&space={uuid}`. The editor uses the same monitors, incident records and maintenance windows as the public reader. Changes stay in the current tab until saved. The first save activates the new reader for that space. Spaces without a saved design retain the previous reader. The team page keeps separate titles, permissions and selections.

- `POST /api/spaces/{uuid}/design` accepts `revision`, `name`, `selected`, `confirm` and `design`. The server saves the public selection, title, ordered groups and appearance in one transaction. Making a service public requires confirmation. A stale revision returns 409. An invalid or occupied alias returns 422. The companion SQLite database gains a `page_design` table. Existing measurements and grants stay in place.
- `POST /api/spaces/{uuid}/design-preview` accepts the draft and a language with `id` set to `confirm`, `down` or `up`. It renders a sample email without saving the draft or contacting SMTP. Both actions allow a 360 KiB body. The editor accepts PNG, JPEG and WebP files up to 2 MiB. The server decodes and re-encodes a PNG up to 240 × 240 pixels. Subscriber messages embed the logo inline. Internal notifications retain technical names.
- A design supports up to six ordered groups, public service names, a color, an optional illustrated cover and light, dark or automatic appearance. The history period defaults to 7, 30 or 90 days. Hiding past incidents keeps open incidents visible. Disabling new signups preserves existing subscriptions and management links. Unpublishing a service stops public delivery for that service.
- Optional public aliases use 3–48 lowercase ASCII letters, digits and single internal hyphens. UUIDs are reserved. Both `/s/{alias}` and `/s/{uuid}` work, including their RSS feeds. Changing the alias releases the previous one. Share the UUID for a permanent link. Confirmation and management links always use the UUID. If the operator offers [custom domains](custom-domains.md), owners can request a quote from the public page card or editor. Only explicitly approved workspaces can configure their assigned subdomain. Alias and UUID links remain available during setup and after removal.

## Workspace alerts

Open `/app?view=alertas` to configure rules and `/app?view=correos` to preview the HTML produced by the delivery renderer. Preview links are inactive. Choose `lang` for the interface and set the delivery language separately on each channel or subscription.

- Owners can create up to 20 rules. Each rule evaluates consecutive samples independently for each selected monitor. A failed probe interrupts a latency streak. Configure one to five triggering and recovery samples, optional recovery notices, and reminders at 15, 30, 60 or 120 minutes. Editing a rule or pausing a monitor resets its counters. Only new samples are evaluated.
- Email goes to the verified owner address. The other destinations are a Telegram bot token and chat ID joined by a slash, a Discord webhook, or an HTTPS endpoint on port 443. Webhook JSON includes `event`, `space`, `rule`, `monitor`, `timestamp` and localized `text`. Internal messages include the monitor target. The server masks stored endpoints in API responses. These credentials are stored in the workspace SQLite file. Protect both the file and backups accordingly.
- A test contacts the active channels for the chosen rule without creating an incident. The dashboard lists the last 80 team deliveries. Sent means the receiving server accepted the request. The worker retries after 30 seconds, two minutes and ten minutes. Delivery can repeat if the process exits between remote acceptance and recording the result. Run one dispatcher per workspace database. While an opening or slow response is awaiting retry, the worker holds later transitions on that monitor for the same subscription or rule and channel. Other recipients can continue. A send interrupted by process shutdown stays queued without consuming a retry.
- Maintenance uses UTC. Checks, uptime history and incident tracking continue while notices are muted. Announcing a window shows its schedule and published services on the public page. The private maintenance name stays internal. Creating or updating an announcement queues mail for confirmed subscribers to the affected public services. Cancellation removes the notice and pending deliveries. It cannot recall an accepted message.

## Email and public subscriptions

Configure an SMTP relay with `STATUSDROP_SMTP_ADDR` (host and port) and `STATUSDROP_SMTP_FROM` (bare sender address). Set `STATUSDROP_SMTP_USER` and `STATUSDROP_SMTP_PASSWORD` for authenticated relays. Use an HTTPS `STATUSDROP_PUBLIC_URL` for links. The client requires STARTTLS except for a numeric loopback relay in development mode. Leaving the SMTP address empty disables email and public signup. RSS and dashboard invitations remain available.

The public page at `/s/{space}` accepts subscriptions for published services only. Visitors can choose incident opening and recovery, planned maintenance, or both. Published incidents trigger public mail. Technical thresholds apply to team channels. Each subscription requires explicit confirmation within 24 hours. A new request for an existing subscription sends a management link without overwriting preferences. These links grant access to just that subscription. Unsubscribing invalidates the links and deletes the subscription and its queued messages. Each space supports up to 1,000 confirmed and pending subscriptions combined.

- Owner actions include `rule`, `rule-delete`, `test`, `channel`, `maintenance` and `maintenance-delete`. The preview API is `GET /api/spaces/{space}/preview?lang=en&kind=confirm`.
- The public interface posts JSON with `X-StatusDrop: 1` to `/api/subscriptions/{space}/{action}`. The actions are `subscribe`, `confirm`, `manage`, `save` and `cancel`. Mail links place tokens in the fragment. Opening a link alone never confirms or cancels a subscription.
- The companion database stores the signing key, delivery queue, streaks and preferences. Include the installation and workspace files in the same backup generation as described below. The worker purges expired requests and delivery entries older than 30 days. Existing uptime records keep their configured retention.

## History requests and recovery

Board requests, feeds and email previews share up to four concurrent workspace readers. Each reader uses one SQLite snapshot for the access checks and the history. The 12-second budget includes queue time. A timeout returns HTTP 503 with `Retry-After: 2`. A disconnected client releases its place. The retention interval and the daily totals are unchanged.

Back up both databases with the SQLite online backup API. An alternative is to stop every writer before copying the complete volume, including any journal and WAL files. Encrypt and restrict access to copies. Keep the two files from one trusted backup generation together. Check the manifest and checksums first.

For detached snapshots from the current schema, run this read-only preflight in an isolated staging directory.

```sh
python3 scripts/verify-workspace-backup.py snapshot/statusdrop.db snapshot/statusdrop-spaces.db
```

The preflight checks integrity, foreign keys, required fields, workspace ownership of monitors and the presence of a subscription signing key. It rejects a missing or swapped database and files with journal sidecars. It cannot establish the origin, age or pairing of two valid snapshots. Never point it at live files or discard a WAL to get a passing result. For a stopped volume copy, open a disposable clone with SQLite and export clean snapshots first.

Rehearse with outgoing email, third-party notifications and probes isolated. Restore to an empty directory and use the installation filename followed by `.spaces.db` for its companion. Check public and team selections, grants, history and pending deliveries before reconnecting any sender. When reverting only the application version, retain the current volume and keep a single active writer. Restoring older data could lose later checks or reinstate cancelled subscriptions.
