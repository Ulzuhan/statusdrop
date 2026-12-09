# CONTRATOS — StatusDrop v0.6.0

## Rutas

| Método | Ruta | Auth | Contrato |
|---|---|---|---|
| `GET`, `HEAD` | `/healthz` | no | `200 {"status":"ok"}` (HEAD retorna 200 con body vacío) |
| `GET`, `HEAD` | `/robots.txt` | no, cache 24h | `200 text/plain; charset=utf-8`, directivas de rastreo (Allow: /, Disallow: /admin/, /auth/, /api/auth/; HEAD retorna 200 con body vacío) |
| `GET`, `HEAD` | `/` | no, cache no-store | HTML pública sin JS, solo monitores con `public = 1` y sus incidencias activas; auto-refresh 60s, alerta dinámica en `<title>` y favicon SVG (`🔴`/`🟢`), WCAG 2.1 AA, modo oscuro nativo. Soporta `?sso=1` (redirige a `/admin` si hay sesión admin o a `/auth/login` si OIDC está configurado) |
| `GET`, `HEAD`, `OPTIONS` | `/api/status.json` | no, cache 15s, CORS *, CORP cross-origin | `{"monitors":[{"id","name","kind","active","up","status","up_24h","down_24h","uptime_pct_24h","latency_p95_24h","incident"}],"incidents":[...]}` filtrado estrictamente a `public = 1` |
| `GET`, `HEAD`, `OPTIONS` | `/api/monitors/{id}/uptime?days=90` | no, CORS *, CORP cross-origin | serie para badge (`404` si el monitor no existe o es `public = 0`) |
| `GET`, `HEAD`, `OPTIONS` | `/badge/{id}.svg` | no, cache 60s, CORS *, CORP cross-origin | `up 99.9%` (`?days=1-90`, default 30, `<title>`; `404` si el monitor no existe o es `public = 0`) |
| `GET`, `POST` | `/admin`, `/admin/ui/*` | sesión OIDC + grupo admin + CSRF | panel HTML sin JS (`GET /admin`, `GET /admin/`) con filtro `?visibility=public\|internal`, columna de visibilidad (`Público`/`Interno`), estado del último check, edición de monitor, incidencias activas y cerradas recientes, y cierre de sesión (`POST /auth/logout`) |
| `CRUD` | `/admin/monitors`, `/admin/monitors/{id}/checks`, `/admin/incidents` | sesión OIDC + grupo admin + CSRF | API JSON para monitores (`public` 0\|1), historial de checks (`?limit=1-200`) e incidencias, protegida por `http.CrossOriginProtection`. Mutaciones JSON exigen `Content-Type: application/json` (`415`) y decodificación estricta (`400`) |
| `GET` | `/auth/login`, `/auth/callback`, `/auth/me` | — | Authorization Code con PKCE S256 obligatorio, `client_secret_post` (`oauth2.AuthStyleInParams`), verificación `ES256`/`RS256`, state cookie sellada AES-256-GCM, groups desde `UserInfo` o fallback verificado desde JWT `access_token` (GoTrue), TTL configurable `STATUSDROP_SESSION_TTL_HOURS` (1-24h, default 12h), rate limiting por IP (`429`, `Retry-After: 60`) |
| `POST` | `/auth/logout` | CSRF | cierre de sesión exclusivo `POST` (`405` otros métodos) con `http.CrossOriginProtection`, revocación en SQLite y limpieza de cookies |
| `POST` | `/api/auth/backchannel-logout` | firma IdP | `logout_token` firmado (`ES256`/`RS256`) con `sub` y/o `sid`, `Content-Type: application/x-www-form-urlencoded`, anti-replay `jti`, `Pragma: no-cache`, `Cache-Control: no-store`, rate limiting por IP |

## Autenticación, Webhooks y Almacenamiento

- **Modo dual y compatibilidad SQLite:** Migración aditiva idempotente (`PRAGMA table_info(monitor)` → `ALTER TABLE monitor ADD COLUMN public INTEGER NOT NULL DEFAULT 1`), contrato `statusdrop-sqlite-v1` compatible con retorno a versiones anteriores sobre la misma base.
- **Webhooks asíncronos:** Cola acotada (64 eventos) con reintentos cortos para `incident.opened`, `incident.closed` e `incident.updated` (`STATUSDROP_WEBHOOK_URL`), firma opcional `X-StatusDrop-Signature: sha256=<hex>` (`STATUSDROP_WEBHOOK_SECRET`) y protección SSRF de `DialContext` aplicada también a las entregas.
- **Protección SSRF en `DialContext`:** Bloquea por defecto IPs privadas, loopback, link-local, multicast, unspecified, CGNAT y broadcast salvo `STATUSDROP_ALLOW_PRIVATE_TARGETS=true`.
- **Rate Limiting seguro:** Ignora `X-Forwarded-For` y `X-Real-IP` salvo que `RemoteAddr` pertenezca a `STATUSDROP_TRUSTED_PROXIES`, y acota `visitors` a `10000` entradas.
- **SQLite `_txlock=immediate` y caché 24h:** Todas las transacciones arrancan con bloqueo `IMMEDIATE`; `/` y `/api/status.json` cachean `UptimeWindowAll` 5s invalidado por `db.CheckVersion()`.
- **CLI healthcheck:** `statusdrop health` consulta `http://127.0.0.1:<STATUSDROP_PORT>/healthz` (timeout 3s) para `HEALTHCHECK` sin dependencias externas.

## Prober

- `Start` dispara sondas de forma asíncrona (`dispatchDue`) acotadas por semáforo (`maxConcurrentProbes = 32`) para que monitores lentos no bloqueen el ticker de 1s; `inFlight` evita sondas duplicadas mientras una sigue en ejecución; HTTP sin follow redirect, timeout `STATUSDROP_TIMEOUT_MS`, `CloseIdleTransport` en apagado.
- Transición en fallos y recuperación: `consecFail >= FAIL_THRESHOLD` intenta abrir incidente (`CreateIncidentStrict`, garantizando por índice único no apilar incidentes abiertos y reabrir si un operador cierra manualmente mientras el target sigue caído); `consecOK == OK_THRESHOLD` cierra el incidente abierto. Sondas canceladas por parada del proceso se descartan sin contar como fallo.
- Covering indexes en `check_`, raw `RETENTION_DAYS`, luego `day_rollup`. Un solo writer: checks + migración en mismo proceso.


