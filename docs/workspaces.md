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

Set the existing issuer, client ID, client secret, redirect URI, public URL, session secret and account URL for that environment. The subject key uses the issuer URL and OIDC subject. Keep the issuer spelling stable. Invitations use verified email, expire after seven days and require explicit acceptance. Afterwards access belongs to the subject. The invitation appears in the matching user's dashboard. No invitation emails are sent.

## Storage and recovery

The existing database at `STATUSDROP_DB_PATH` retains installation monitors, deployment exclusions, checks, incidents, rollups and server-side authentication. The sibling file `<STATUSDROP_DB_PATH>.spaces.db` holds workspace metadata, grants, user monitors, samples and incidents. Keep both on persistent storage. Back up both via SQLite online backup or while stopped. Copying only an open main file can omit WAL data. To disable workspaces, turn off the flag and restart. Revert the OIDC client and group configuration together if restoring the old admin-only entry point. Keep the sibling database for reactivation.

The original prober keeps its private-target setting, hook and deployment file. The separate user prober always uses the restricted dialer with no installation webhook. User monitors require a public HTTPS hostname on port 443 without credentials, query parameters or fragments. Limits are 20 monitors and 50 readers or pending invitations per workspace, one personal workspace and five additional workspaces per owner. Probe frequency is 30 to 3600 seconds. Pausing and unpublishing preserve recorded measurements. Manual incidents require manual resolution.

## HTTP interface

- `/app` requires a live OIDC session. `/?sso=1` enters this dashboard when enabled. The profile menu links administrators to `/admin`.
- `/s/{space}` displays explicitly published services. `/s/{space}/feed.xml` exposes the same public incidents in RSS. Empty public pages have no public data.
- `/team/{space}` displays the services selected for accepted readers. Links grant no membership. Both reader routes serve generic HTML shells. The JSON APIs enforce access on every request.
- `GET /api/spaces` lists the caller's spaces and pending invitations. `POST /api/spaces` creates a named space or idempotently obtains the personal space.
- `GET /api/spaces/{space}?days=1` is owner-only. Readers use `GET /api/boards/{public|team}/{space}`. Neither reader projection contains targets, check errors, addresses of members, or settings.
- `POST /api/spaces/{space}/{action}` accepts `monitor`, `pause`, `resume`, `incident`, `update`, `resolve`, `rename`, `page`, `invite`, `accept` and `remove`. Mutations require a session, same-origin protection, JSON, and `X-StatusDrop: 1`. Owner changes include the current settings revision. A stale edit returns 409. Newly public services require explicit confirmation.
- Display options are `lang=en|es|fr|de` and `kc_theme=system|dark|light`. Labels and timestamps are localized. User-entered names, titles and updates keep their original text.
