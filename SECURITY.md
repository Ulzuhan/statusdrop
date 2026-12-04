# Security policy

## Reporting a vulnerability

Open a [private security advisory](https://github.com/Ulzuhan/statusdrop/security/advisories/new).
Do not open a public issue. Expect acknowledgement within 72h.

## In scope

- SSRF via monitor targets (private ranges, redirect bypass).
- Reaching another account's monitors.
- Forging session cookies.
- Badge/status JSON leaking internal targets that should stay private.

## Out of scope

- `STATUSDROP_DEV_MODE` outside loopback (refuses to start).
- A monitored site being down (that is the product working).
- Scanner output without a working demonstration.
