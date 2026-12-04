# Deploying StatusDrop

One container. Go binary + in-process prober, SQLite on a volume.

```
internet ──▶ reverse proxy (TLS) ──▶ 127.0.0.1:3468 ──▶ statusdrop ──▶ /data/statusdrop.db
                                    statusdrop ──443/out──▶ your targets
```

StatusDrop is the exception to default-deny egress: allow 443 out to the
targets you configure. Probes never follow
redirects to private ranges.

OIDC only guards `/admin`. Status page, `/api/status.json` and badges are public.

## Identity provider

Any OIDC-conformant provider works: Authentik, Keycloak, Zitadel, or
Supabase Auth (self-hosted GoTrue). Requirements, not options:

- Standard discovery at `<issuer>/.well-known/openid-configuration`.
  Set `STATUSDROP_OIDC_ISSUER` to that issuer; only this line changes
  when you switch providers.
- A `groups` array claim for group administration (Authentik: profile
  mapping; Supabase: custom access-token hook). Without it, fall back
  to `STATUSDROP_ADMIN_USERS`, or leave both empty while solo — then
  any authenticated user administers, and you must set a group as soon
  as the install is shared.
- `STATUSDROP_REQUIRED_GROUP` (optional): membership checked live on
  every request. Removing someone from the group locks them out
  immediately; no session survives it.
- Register redirect URI `https://status.example.com/auth/callback` and
  back-channel logout URI `https://status.example.com/api/auth/backchannel-logout`.
- Sessions live 12h absolute, no sliding renewal. Rotating
  `STATUSDROP_SESSION_SECRET` kills every session at once.

```bash
sudo install -d -m 0700 -o 10001 -g 10001 /srv/statusdrop/data
docker compose up -d
curl -s http://127.0.0.1:3468/api/status.json
```

Backup: `sqlite3 .backup` + `integrity_check`. Never `cp` live WAL.
