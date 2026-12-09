# Security policy

## Reporting a vulnerability

Open a [private security advisory](https://github.com/Ulzuhan/statusdrop/security/advisories/new).
Do not open a public issue. Expect acknowledgement within 72 hours.

## In scope

- SSRF through a monitor target or the webhook: reaching a private, loopback,
  link-local, metadata or other reserved range (see
  [DEPLOYMENT.md](DEPLOYMENT.md#egress-and-probes)), through IPv4-mapped IPv6,
  NAT64, 6to4, DNS rebinding, a redirect or a proxy, while
  `STATUSDROP_ALLOW_PRIVATE_TARGETS` and `STATUSDROP_WEBHOOK_ALLOW_PRIVATE`
  are off.
- An internal monitor (`public = 0`), its target or its incidents showing on
  `/`, `/api/status.json`, a badge or the uptime series.
- Reaching `/admin` without being an administrator, or without the required
  group.
- A session that outlives its access token, `STATUSDROP_SESSION_TTL_HOURS`,
  sign-out or a back-channel logout.
- Forging a session cookie, or getting past the CSRF checks or the sign-in
  rate limit.
- A webhook delivered without its HMAC signature when a secret is set.

## Out of scope

- `STATUSDROP_DEV_MODE` off loopback without OIDC: it refuses to start.
- A monitored site being down: that is the product working.
- Scanner output without a working demonstration.
