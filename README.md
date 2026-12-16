# StatusDrop

**A status page and uptime monitor.** Self-hosted, one Go binary,
no telemetry.

[![CI](https://github.com/Ulzuhan/statusdrop/actions/workflows/ci.yml/badge.svg)](https://github.com/Ulzuhan/statusdrop/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/go-1.27%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Track HTTP and TCP services, follow incident updates and share availability
through `/api/status.json` or SVG badges. Probes run every 30 seconds by default.

- **[User workspaces](docs/workspaces.md).** Optional OIDC dashboards, team-only pages, public sharing, RSS, alert rules and email subscriptions. User data has its own SQLite file.
- **Service history.** Compare 7, 30 or 90 days of checks, select a day and
  inspect the last 24 hours of availability and p95 latency. Days without
  measurements stay distinct from successful checks.
- **Four languages.** The status page and administration panel support English,
  Spanish, French and German. Go renders the initial status and admin forms.
  React adds interactive history, filters and dialogs. The basic pages work
  with JavaScript disabled.
- **Public or internal, per monitor.** The public page, the JSON API and the
  badges show only monitors made public. Everything else, with its check
  history, stays in `/admin`. New monitors start internal.
- **Sign-in only for `/admin`,** through any OpenID Connect provider, limited
  to an admin group or a list of users. StatusDrop refuses to start with OIDC
  and no administrators named.
- **Probes that cannot be aimed inward.** Private, loopback, link-local,
  CGNAT, NAT64, 6to4 and other reserved ranges are blocked when the
  connection is made, so DNS rebinding and redirects cannot reach them.
- **Optional signed webhooks** for `incident.opened`, `incident.updated` and
  `incident.closed`.

## Quick start

Install Go 1.27+ and Node.js 26 with npm for a source build. The compiled
binary serves the embedded interface without a Node.js runtime.

```bash
STATUSDROP_DEV_MODE=true STATUSDROP_HOST=127.0.0.1 make run   # http://127.0.0.1:3468
```

Dev mode with no OIDC signs you in as an administrator, and refuses to listen
anywhere but loopback. For a real install, copy `.env.example` to `.env`, which
`compose.yaml` reads, and follow [DEPLOYMENT.md](DEPLOYMENT.md).

StatusDrop is the exception to a default-deny egress policy: it needs 443 out
to the targets you configure. See [DEPLOYMENT.md](DEPLOYMENT.md).

## Documentation

- [DEPLOYMENT.md](DEPLOYMENT.md): running it, the identity provider, every
  setting.
- [CONTRACTS.md](CONTRACTS.md): routes, storage and prober behaviour.
- [SECURITY.md](SECURITY.md): reporting a vulnerability.
- [CHANGELOG.md](CHANGELOG.md).

## License

MIT. See [LICENSE](LICENSE).
