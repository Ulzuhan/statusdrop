# StatusDrop

**Status page + uptime en ~10MB.** Self-hosted, un binario Go, sin telemetría.

[![CI](https://github.com/Ulzuhan/statusdrop/actions/workflows/ci.yml/badge.svg)](https://github.com/Ulzuhan/statusdrop/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/go-1.27%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Uptime Kuma es Node pesado para decir "todo bien". StatusDrop: probes HTTP/TCP
cada 30s, página pública sin JS, `/api/status.json`, badges SVG, incidentes.

## Estado

**v0.6.0:** Modo dual (status page pública para monitores `public=1` + monitorización/alertas internas en `/admin` para `public=0` con historial de checks y webhooks HMAC-SHA256), compatibilidad OIDC completa con KaiCorp Labs GoTrue (`ES256`/`RS256`, `client_secret_post`, `groups` en `access_token`, `?sso=1`, `STATUSDROP_SESSION_TTL_HOURS`), subcomando `statusdrop health` y pipeline CI/CD v2 multi-arch sin rebuilds (`ubuntu-24.04` + `ubuntu-24.04-arm`, Trivy gate, atestación Sigstore y `release-auto`).
Ver [CONTRATOS.md](CONTRATOS.md) y [CHANGELOG.md](CHANGELOG.md).

## Quick start

```bash
cp .env.example .env
make run                  # http://127.0.0.1:3468
```

NOTA egress: es la excepción a denegar salida por defecto — necesita 443
saliente hacia los targets que configures. Ver [DEPLOYMENT.md](DEPLOYMENT.md).

## License

MIT. See [LICENSE](LICENSE).
