# Deploying StatusDrop

One container. Go binary + in-process prober, SQLite on a volume.

```
internet ──▶ reverse proxy (TLS) ──▶ 127.0.0.1:3468 ──▶ statusdrop ──▶ /data/statusdrop.db
                                    statusdrop ──443/out──▶ your targets
```

StatusDrop is the exception to default-deny egress: allow 443 out to the
targets you configure. Probes never follow redirects, and `DialContext`
blocks private, loopback, link-local, and cloud-metadata IP ranges by
default (protecting against DNS rebinding). Set
`STATUSDROP_ALLOW_PRIVATE_TARGETS=true` only if you intentionally monitor
internal/intranet services.

If StatusDrop runs behind a reverse proxy, set `STATUSDROP_TRUSTED_PROXIES`
to the proxy IP/CIDR (for example `127.0.0.1` or `10.0.0.0/8`) so auth rate
limiting extracts the real client IP from `X-Forwarded-For` right-to-left;
otherwise forwarding headers are ignored to prevent IP spoofing.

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

- `STATUSDROP_SESSION_TTL_HOURS` (opcional, `1-24`, default `12`): vida absoluta de sesión.
- `STATUSDROP_WEBHOOK_URL` / `STATUSDROP_WEBHOOK_SECRET` (opcionales): notificaciones asíncronas `incident.opened`, `incident.closed`, `incident.updated` firmadas con HMAC-SHA256 (`X-StatusDrop-Signature`).
- `STATUSDROP_ALLOW_PRIVATE_TARGETS` (default `false`): permite sondeos y webhooks hacia rangos privados/loopback si se monitoriza una intranet.
- `STATUSDROP_TRUSTED_PROXIES`: CIDRs/IPs de reverse proxies confiables para extraer IP real desde `X-Forwarded-For`.
- OIDC compatible con `ES256` y `RS256`, PKCE S256 y `client_secret_post`; lee `groups` desde `UserInfo` o, si el proveedor solo devuelve `sub` (Supabase GoTrue), desde el JWT `access_token` verificado contra JWKS.

```bash
sudo install -d -m 0700 -o 10001 -g 10001 /srv/statusdrop/data
docker compose up -d
curl -s http://127.0.0.1:3468/api/status.json
```

Backup: `sqlite3 .backup` + `integrity_check`. Never `cp` live WAL.
