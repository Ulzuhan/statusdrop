# StatusDrop

**Status page + uptime en ~10MB.** Self-hosted, un binario Go, sin telemetría.

[![CI](https://github.com/Ulzuhan/statusdrop/actions/workflows/ci.yml/badge.svg)](https://github.com/Ulzuhan/statusdrop/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/go-1.27%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Uptime Kuma es Node pesado para decir "todo bien". StatusDrop: probes HTTP/TCP
cada 30s, página pública sin JS, `/api/status.json`, badges SVG, incidentes.

## Estado

**v0.4.16 Milestone 2:** Eliminación de fuga de estado `inFlight` en cancelación de contexto en el prober, sanitización defensiva completa de caracteres de control en nombres, títulos y notas, validación de espacios en hosts, conformidad estricta OIDC en Content-Type (`application/x-www-form-urlencoded`) y expiración explícita de cookies conforme a RFC 6265.
OIDC con grupos en vivo + back-channel logout en `/admin` (discovery, sesiones selladas AES-GCM, UserInfo por request).
Ver [CONTRATOS.md](CONTRATOS.md) y [CHANGELOG](CHANGELOG.md).

## Quick start

```bash
cp .env.example .env
make run                  # http://127.0.0.1:3468
```

NOTA egress: es la excepción a denegar salida por defecto — necesita 443
saliente hacia los targets que configures. Ver [DEPLOYMENT.md](DEPLOYMENT.md).

## License

MIT. See [LICENSE](LICENSE).
