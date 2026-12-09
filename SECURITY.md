# Security policy

## Reporting a vulnerability

Open a [private security advisory](https://github.com/Ulzuhan/statusdrop/security/advisories/new).
Do not open a public issue. Expect acknowledgement within 72h.

## In scope

- SSRF via monitor targets (private/loopback/link-local/metadata ranges, IPv4-mapped IPv6, DNS rebinding, redirect bypass). By default, `DialContext` `Control` blocks connections to private and reserved IPs unless `STATUSDROP_ALLOW_PRIVATE_TARGETS=true` is explicitly set for intranet monitoring.
- Reaching another account's monitors.
- Forging session cookies or bypassing CSRF / rate-limiter protections.
- Badge/status JSON or public `/` leaking private/internal monitors (`public = 0`) or internal targets.
- Webhook SSRF or missing HMAC signature verification when configured.

## Out of scope

- `STATUSDROP_DEV_MODE` outside loopback (refuses to start).
- A monitored site being down (that is the product working).
- Scanner output without a working demonstration.
