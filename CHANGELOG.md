# Changelog

## v0.11.8 — Workspace history and alert delivery (2026-12-28)

- Bound memory during parallel workspace history reads and cancel work when a visitor leaves.
- Retry a connection reset while reading an HTTP probe once within its original deadline. Preserve failed HTTP responses and the existing incident thresholds.
- Keep recovery alerts behind pending retries for the same recipient and monitor. Preserve interrupted deliveries across shutdown.
- Add an offline backup check for the installation and workspace databases. See [workspace recovery](docs/workspaces.md#history-requests-and-recovery).

## v0.11.7 — Public status history (2026-12-27)

- Bound memory use when several visitors open status histories at once.
  Read daily totals and live probes from one snapshot, and release queued
  work when a visitor leaves. Existing measurements and retention settings
  are unchanged.

## v0.11.6 — Application navigation (2026-12-27)

- Keep the language and theme controls stationary while the profile loads. Preserve the public status URL separately from the signed-in dashboard, including when scripts are disabled.

## v0.11.5 — Incident recovery (2026-12-22)

- Retry automatic incident closure on the next healthy probe after a
  temporary database error. Respect changes to the auto-resolution policy
  and notify subscribers only once when the incident closes.

## v0.11.4 — Games navigation (2026-12-21)

- Add Games to the app switcher in all four languages.

## v0.11.3 — OneLeft appearance (2026-12-21)

- Carry only the selected language and appearance when opening OneLeft
  from the native app switcher, including when signed in.

## v0.11.2 — OneLeft navigation (2026-12-21)

- Add OneLeft to the app switcher in all four languages.

## v0.11.1 — Monitor status and settings (2026-12-16)

- Show when active monitors have missed three checks. Missing data preserves
  uptime history and does not trigger a new incident or alert.
- Keep custom check intervals when editing monitors. Add HTTPS automatically
  for pasted hostnames and explain workspace limits and duplicate entries
  in English, Spanish, French and German.
- Existing data, published links and domain settings need no migration.

## v0.11.0 — Custom domain requests (2026-12-16)

- Workspace owners can preview a branded address and prepare a quote request
  in English, Spanish, French or German. The owner sends the email.
- Operators can offer requests with a single contact address. This mode
  requires no provider credentials, charges, DNS changes or schema changes.
  Existing status links, subscribers and history stay in place.
- Technical setup is disabled by default and requires an isolated listener
  and explicit workspace and hostname approval. See the
  [custom domain guide](docs/custom-domains.md).

## v0.10.0 — Public page editor (2026-12-16)

- Customize the public page with a logo, colors, an illustrated cover and
  an optional short link. Preview the page and subscriber emails on mobile
  and desktop in English, Spanish, French or German.
- Arrange services in groups, choose public labels and set the default
  history period. Active incidents remain visible when past incidents are hidden.
- Saving a design activates the new public view for that workspace. Existing
  UUID links, private pages, subscriptions and monitoring records remain intact.
  The companion SQLite database gains one table. See the
  [editor guide](docs/workspaces.md#public-page-editor).

## v0.9.0 — Workspace alerts and email subscriptions (2026-12-16)

- Configure outage and latency alerts, reminders, recovery thresholds and
  maintenance windows. Review delivery history for email, Telegram, Discord
  and HTTPS webhooks.
- Subscribe to published services, confirm by email and manage delivery
  preferences in English, Spanish, French or German. Owners can preview
  messages in desktop and mobile layouts.
- Configure SMTP to enable email. The companion database gains the alert
  and subscription tables. Existing measurements stay in place. See
  [workspace operations](docs/workspaces.md) for setup and recovery.

## v0.8.1 — Status navigation (2026-12-16)

- Open the StatusDrop dashboard from the app switcher. Keep System status on
  the public board for visitors and signed-in users in all four languages.

## v0.8.0 — OIDC workspaces (2026-12-16)

- Approved users can monitor HTTPS services in isolated workspaces and share
  public boards or invitation-only team views. Invitations require a verified
  address. The installation administrator retains a separate role.
- The dashboard and reader interfaces support English, Spanish, French and German.
- Workspaces are opt-in. The original status board, checks, incidents, rollups
  and deployment exclusions stay in place. Back up the new sibling SQLite file
  when enabled. See [workspaces](docs/workspaces.md) for activation and rollback.

## v0.7.1 — Deployment windows (2026-12-16)

- Build and test the binary with Go 1.27.5.
- Operators can exclude failed public checks during a deployment for a specific
  monitor. Each window lasts at most 90 seconds. Successful checks, other
  services and existing incidents keep their normal behaviour.
- The optional file is local to the operator. The database and API are unchanged.

## v0.7.0 — Service history and monitor administration (2026-12-14)

- Explore 7, 30 or 90 days of service availability and inspect individual
  days alongside 24-hour metrics. Empty, paused and unmeasured services
  have distinct states. Failed refreshes show the last readings with a warning.
- Manage monitors and follow incident updates in English, Spanish, French
  and German. The public board and the administration forms remain usable
  without JavaScript.
- The binary embeds a React interface. Use `make build` with Node.js 26
  and Go 1.27+ for source builds. Container users need no additional runtime.
- The database schema, probe configuration, OIDC settings and API are unchanged.
  Existing installations retain their monitors and visibility settings.

## v0.6.2 — Shared navigation (2026-12-14)

- Serve the four-language KaiCorp header with native controls. Public status
  and navigation remain usable without JavaScript.

## v0.6.1 — Sign-in After an Expired Session (2026-12-10)

No change to the schema (`statusdrop-sqlite-v1`), the API, sessions or the configuration: 0.6.1 replaces 0.6.0 in place.

- **Sign-in After an Expired Session:** With OIDC configured, the Content-Security-Policy's `form-action` also allows the issuer's origin (`scheme://host`). An `/admin` form posted after the session ended is redirected to `/auth/login` and on to the provider, and browsers check `form-action` on every hop of that redirect, so `form-action 'self'` alone blocked the way back to sign in. Without OIDC it stays `'self'`.

## v0.6.0 — Dual Public/Internal Mode, GoTrue ES256 OIDC, Webhooks, KaiCorp Labs Chrome & CI/CD v2 (2026-12-09)

Upgrading: with OIDC configured, set `STATUSDROP_ADMIN_GROUP` or `STATUSDROP_ADMIN_USERS` first, or StatusDrop will not start. A webhook to a private address now needs `STATUSDROP_WEBHOOK_ALLOW_PRIVATE=true`. `STATUSDROP_ACCOUNT_SESSION_URL` is gone.

- **Dual Visibility (`monitor.public`):** Added backward-compatible SQLite migration (`PRAGMA table_info(monitor)` → `ALTER TABLE monitor ADD COLUMN public INTEGER NOT NULL DEFAULT 1`, store contract `statusdrop-sqlite-v1`). Public `/`, `/api/status.json`, `/badge/{id}.svg`, and `/api/monitors/{id}/uptime` strictly expose `public = 1` monitors and their incidents (404 for private monitors).
- **Admin Diagnostics, Editing & Webhooks:** Expanded `/admin` API and zero-JS UI with `public` visibility toggle, full monitor edit form, visibility filter, latest check diagnostics (`GET /admin/monitors/{id}/checks`), recent closed incidents, and asynchronous HMAC-SHA256 signed webhooks (`STATUSDROP_WEBHOOK_URL`, `STATUSDROP_WEBHOOK_SECRET`, `STATUSDROP_WEBHOOK_TIMEOUT_MS`) for `incident.opened`, `incident.closed`, and `incident.updated`.
- **KaiCorp Labs / GoTrue OIDC Compatibility:** Enabled `ES256` and `RS256` signature verification, `oauth2.AuthStyleInParams` (`client_secret_post`), JWKS-verified `access_token` `groups` fallback when `UserInfo` returns only `sub`, `STATUSDROP_SESSION_TTL_HOURS` (`1-24`) and `/?sso=1`.
- **Administrators Required:** With OIDC configured, StatusDrop refuses to start unless `STATUSDROP_ADMIN_GROUP` or `STATUSDROP_ADMIN_USERS` names the administrators; before, leaving both empty let every signed-in user administer. With neither, only dev mode administers. A signed-in user outside the admin group gets `403` on `/admin`.
- **Monitors Start Internal:** A new store creates `monitor.public` with `DEFAULT 0`, and the form and the JSON API create internal monitors unless told `public = 1`. A store from before 0.6.0 keeps its monitors public through the additive migration.
- **Tighter SSRF Guard:** Probes and the webhook also refuse `0.0.0.0/8`, `192.0.0.0/24`, `198.18.0.0/15`, `240.0.0.0/4`, NAT64 (`64:ff9b::/96`, `64:ff9b:1::/48`) and 6to4 (`2002::/16`), and ignore `HTTP_PROXY` and friends. `STATUSDROP_ALLOW_PRIVATE_TARGETS` now opens private ranges for probes only; the webhook has its own `STATUSDROP_WEBHOOK_ALLOW_PRIVATE`.
- **Sign-in Lands on `/admin`:** `/?sso=1` redirects to `/admin`, and so do the OIDC callback and the dev login. `/admin` sends a browser without a session to `/auth/login`. The unused `STATUSDROP_ACCOUNT_SESSION_URL` was removed.
- **English Interface:** The public page, `/admin`, its notices and automatic incident titles (`<name> is failing`, `Monitor failing`) are in English, with `lang="en"`.
- **KaiCorp Labs Switcher and Footer:** With `KAICORP_FOOTER_LINKS` set, both pages carry the family's app switcher (a native popover, no script) with StatusDrop marked current, and the family's footer links. The switcher asks the other tools for SSO only when the visitor has a session. `/admin` adds Your tools and Your account. The KaiCorp Labs mark is embedded and served at `/static/kaicorp-mark.png`.
- **Documentation in English:** `README.md`, `DEPLOYMENT.md` (with every setting), `SECURITY.md`, `CONTRIBUTING.md` and `.env.example` match the code; `CONTRATOS.md` is now `CONTRACTS.md`. Sessions are documented as they work: they end with the access token from sign-in, capped by `STATUSDROP_SESSION_TTL_HOURS`.
- **Embedded Healthcheck & CI/CD v2:** Added `statusdrop health` CLI subcommand, upgraded `Dockerfile` (`golang:1.27.4-alpine` + `alpine:3.24` with `apk -U upgrade --no-cache` and `uid=10001`), added `VERSION`, `release/deploy.json`, `scripts/{oci-release,rollback-baseline,release-auto}.py`, container/rollback test suites, `scripts/tests/`, `.github/actions/verified-oci`, `.github/workflows/{ci,docker,release-auto}.yml`, and `renovate.json`.
- **Dependencies & Base Images:** Raised go-oidc to v3.22.0, go-jose to v4.1.8 (CVE-2026-116587, HIGH), oauth2 to v0.38.0, chi to v5.5.0 and modernc.org/sqlite to v1.64.0; both base images are pinned by digest. `trivy fs` reports nothing.
- **One Version:** `VERSION` is the only source. The image build passes it to the binary (`internal/buildinfo`, `statusdrop version`), the probe and webhook `User-Agent` (`StatusDrop/X.Y.Z`) and the `org.opencontainers.image.version` label, which `scripts/oci-release.py` verifies before anything is published. `compose.yaml` pins a release and uses `statusdrop health`.
- **Pipeline Fixes:** The container and rollback suites open their temporary `/data` to uid 10001, which a non-root runner cannot `chown`. `scripts/rollback-baseline.py` reads any `X.Y.Z`, tests a candidate against the highest earlier release of any series, and bootstraps only while the repository has no release tag. The weekly automatic release runs DocDrop's full test suite (36 cases), adapted to StatusDrop.

## v0.5.0 — SSRF Dial Guard, Proxy-Safe Rate Limiting, Async Prober, CSRF & Zero-JS Admin UI (2026-12-09)

- **SSRF Protection at Dial Time (`DialContext` `Control`):** Blocked private, loopback, link-local, multicast, unspecified, CGNAT, and broadcast IP ranges (including IPv4-mapped IPv6 and DNS rebinding vectors) by default in `internal/services/prober.go`, with opt-in `STATUSDROP_ALLOW_PRIVATE_TARGETS=true` for intranet setups.
- **Anti-Spoofing & Memory-Bounded Rate Limiter:** Hardened `internal/handlers/ratelimit.go` to ignore `X-Forwarded-For` and `X-Real-IP` unless `RemoteAddr` matches `STATUSDROP_TRUSTED_PROXIES` (parsed right-to-left skipping trusted hops), and bounded the visitor table (`maxVisitors = 10000`) with eviction.
- **Non-Blocking Prober Scheduler & `inFlight` Fixes:** Decoupled `Prober.Start` via asynchronous bounded `dispatchDue` so slow targets never stall the 1s ticker, fixed `ProbeAll` to respect `inFlight`, and used `p.interval` as fallback.
- **CSRF Protection (`http.CrossOriginProtection`):** Enforced Go 1.27 `http.CrossOriginProtection` across `/admin` (API + UI) and `POST /auth/logout`.
- **Mandatory Sealed OIDC State & PKCE:** Removed the unsealed `DevMode` state-cookie fallback in `internal/auth/auth.go` and required all 3 `state:nonce:verifier` parts, plus unified internal helper names in English.
- **SQLite `_txlock=immediate`, Atomic `Prune` & Uptime Cache:** Enabled `_txlock=immediate` in the SQLite DSN, unified `Prune` `SELECT`+`DELETE` inside a single transaction, replaced the global `incidentUpdateMu` retry loop with `db.writeMu`, and added a 5s `CheckVersion`-invalidated cache for `UptimeWindowAll`.
- **Zero-JS `/admin` UI & `/api/status.json` Cleanup:** Added `GET /admin` and `/admin/ui/*` form endpoints (plus footer link to `/admin` and logout button), removed duplicate `p95_ms_24h`, and added `status` (`operational`/`incident`/`paused`/`no_data`) with `up=false` when no checks exist.
- **Config, Build & Test Hygiene:** Removed unused `FooterLinks` and `OIDCProviderName` config fields, dropped redundant `-extldflags '-static'` in `Dockerfile`, and moved `verification_test.go` build/coverage artifacts to `t.TempDir()`.

## v0.4.16 — Production Hardened Release: Security, Concurrency, In-Flight Leak Elimination, Port & Scheme Validation, Config Warnings & Spec Hardening (2026-09-12)

- **POST-Only Logout & CSRF Elimination (RFC 6749 / HTTP 405 Method Not Allowed):** Restricted `/auth/logout` exclusively to HTTP `POST` (`r.Post("/auth/logout", ah.Logout)` in `internal/handlers/router.go` and `internal/handlers/auth.go`). Any non-POST invocation (including `GET`, `HEAD`, `PUT`, `DELETE`) is rejected with `405 Method Not Allowed` by the router-level method handler. `POST /auth/logout` revokes the server-side session row (`DELETE FROM oidc_sessions WHERE id = ?`), clears the session cookie with `MaxAge: -1` and explicit epoch expiry, and redirects to `/` with `303 See Other`, completely eliminating Logout CSRF vulnerabilities.
- **HTTP Strict-Transport-Security (HSTS) Header:** Enforced `Strict-Transport-Security: max-age=31536000; includeSubDomains` in `securityHeaders` (`internal/handlers/router.go`) whenever running in production mode (`!DevMode`). Ensures modern web browsers only connect via HTTPS, preventing SSL-stripping and protocol downgrade attacks across public and admin interfaces.
- **AES-GCM Authenticated OIDC State Cookie Sealing (`statusdrop_oidc_state`):** Sealed the transient OIDC state cookie with authenticated AES-256-GCM using `a.seal()` in `internal/auth/auth.go` and `internal/auth/session.go`. The payload bundles `state:nonce:verifier` with a 12-byte cryptographically secure random IV, guaranteeing integrity and confidentiality during the authorization roundtrip and preventing client-side state manipulation or session fixation.
- **RFC 7636 PKCE S256 Support for OIDC Authorization:** Implemented Proof Key for Code Exchange (RFC 7636) in `internal/auth/auth.go`. StatusDrop generates a 32-byte cryptographic code verifier, derives a base64url SHA-256 code challenge (`code_challenge_method=S256`), passes it to the IdP in `AuthCodeURL`, and validates the exchange with `code_verifier` during token exchange in `HandleCallback`, protecting against authorization code interception attacks.
- **Auth Endpoint IP Rate Limiting (`RateLimitMiddleware`):** Implemented a thread-safe token bucket IP rate limiter (`internal/handlers/ratelimit.go`) configured with a refill rate of 1.0 token/second and burst capacity of 60 tokens, alongside a periodic 5-minute eviction sweep for entries idle > 10 minutes. Applied via `RateLimitMiddleware` across `/auth/login`, `/auth/callback`, and `/api/auth/backchannel-logout`, responding with `429 Too Many Requests` and a `Retry-After: 60` HTTP header upon threshold exhaustion.
- **Constant-Time OIDC State & Nonce Verification:** Secured OIDC state parameter and ID token nonce verification in `internal/auth/auth.go` using `crypto/subtle.ConstantTimeCompare`, eliminating side-channel timing leaks during cryptographic comparison.
- **JSON Content-Type Enforcement on Admin Mutation Endpoints (`415 StatusUnsupportedMediaType`):** Hardened `decodeJSON` in `internal/handlers/admin.go` to strictly require `Content-Type: application/json` on admin mutation endpoints (`POST /admin/monitors`, `PUT /admin/monitors/{id}`, `POST /admin/incidents`, and `POST /admin/incidents/{id}/updates`). Non-JSON or missing content types return `415 StatusUnsupportedMediaType` (`ErrUnsupportedMediaType`), preventing MIME-type confusion attacks and unintended parameter parsing.
- **RFC 6749 OIDC Callback Error Handling:** Added handling for `?error=` and `?error_description=` query parameters returned by identity providers in `HandleCallback` (`internal/handlers/auth.go`), providing diagnostic logging and clean error messages when users or IdPs cancel or deny authorization requests.
- **Immediate SQLite Transactions in Incident Updates (`BEGIN IMMEDIATE`):** Upgraded transaction locking in `database.AddIncidentUpdate` (`internal/database/monitors.go`) to execute `BEGIN IMMEDIATE` on a dedicated SQLite connection under `incidentUpdateMu.Lock()` with exponential backoff retries. This acquires an immediate write lock upon transaction initiation, completely eliminating SQLite lock escalation deadlocks and `SQLITE_BUSY` errors when multiple operators concurrently submit incident progress notes.
- **Prober `ListMonitors` Database Error Observability:** Added explicit error logging (`log.Printf("[PROBER] Failed to list monitors: %v", err)`) in `services.Prober` (`ProbeAll` and `runDue` in `internal/services/prober.go`) when `database.ListMonitors` encounters SQLite read errors, ensuring transient database errors during background polling cycles are immediately surfaced to operators.
- **Prober Deletion Foreign Key Race Handling (`isForeignKeyError`):** Hardened `recordOutcome` in `internal/services/prober.go` against race conditions when a monitor is deleted while its probe is in-flight. If `database.RecordCheck` returns a SQLite foreign key error (`FOREIGN KEY constraint failed`), `isForeignKeyError` detects the condition, logs an informative message, suppresses false error telemetry, and purges the deleted monitor from `inFlight`, `lastRun`, `consecOK`, and `consecFail` scheduling maps.
- **Port Range Validation & Defensive Fallback:** Enforced strict port bounds (`[1, 65535]`) on `STATUSDROP_PORT` in `internal/config/config.go`. Out-of-bounds or non-numeric port configurations now log an explicit operator warning and default safely to `3468`.
- **Configuration Parsing Warning Logs:** Added operator warning logs in `getEnvAsInt` and `getEnvAsBool` (`internal/config/config.go`) whenever non-empty environment values cannot be parsed as valid integers or booleans before applying fallback defaults, preventing silent misconfigurations.
- **Cryptographic Session Secret Production Gate:** Enforced a strict minimum of 32 bytes for `STATUSDROP_SESSION_SECRET` in production mode (`!DevMode`) in `internal/config/config.go`. Weak or short keys cause a fatal startup failure rather than being silently zero-padded. In development mode, short keys log a prominent warning.
- **External URL Scheme Validation (`AccountURL` & `EnrollURL`):** Hardened URL loading and rendering in `internal/config/config.go` and `internal/handlers/public.go` (`isAllowedURL`), strictly restricting `AccountURL` and `EnrollURL` to `http://` or `https://` schemes with non-empty hosts, preventing malicious schemes such as `javascript:` or `data:` from being configured or rendered in public status page footers.
- **Toolchain Documentation Synchronization:** Synchronized `CONTRIBUTING.md` minimum toolchain specification from `Go 1.25+` to `Go 1.27+` to match `go.mod`, `README.md`, `Dockerfile`, and CI workflows.
- **Startup Banner Log Synchronization:** Updated startup log banner in `cmd/statusdrop/main.go` to cleanly reflect the hardened production release.
- **Prober In-Flight Cancellation Leak Elimination (`due[idx:]`):** Fixed an edge-case state leak in `internal/services/prober.go` (`runDue` and `ProbeAll`). When a context cancellation (`ctx.Done()`) occurred during probe dispatch, undispatched monitors remained marked as `inFlight = true`, stranding them from future probes. StatusDrop now purges all remaining un-dispatched monitors in `due[idx:]` from `p.inFlight` under mutex protection upon context cancellation. Additionally, refactored `cleanupStaleLocked` to orthogonally purge each map (`lastRun`, `consecFail`, `consecOK`, `inFlight`) independently, eliminating up to 16 redundant deletion operations per inactive monitor.
- **Defensive ASCII Control Character Sanitization Across Data Models:** Extended strict ASCII control character validation (`< 0x20` and `0x7F` DEL) across all user-supplied metadata fields in `internal/database/monitors.go`: `CreateMonitor` and `UpdateMonitor` for monitor names, `CreateIncidentStrict` for incident titles, and `AddIncidentUpdate` for incident update notes. This shields the database, terminal logs, and JSON APIs against ANSI escape sequence and null byte injections.
- **Target Hostname Whitespace Rejection:** Hardened `database.ValidateMonitor` in `internal/database/monitors.go` to reject HTTP and TCP targets containing internal whitespace in hostnames (`strings.Contains(u.Host, " ")` and `strings.Contains(host, " ")`), preventing malformed targets from triggering cryptic DNS resolution failures.
- **OIDC Discovery Trailing Slash Cleanup (`recortarDiscovery`):** Enhanced `recortarDiscovery` in `internal/config/config.go` to trim trailing slashes after stripping `.well-known/openid-configuration`, guarding against double slashes (`//`) when querying identity provider discovery documents.
- **OIDC Back-Channel Logout Content-Type Enforcement:** Enforced strict `Content-Type: application/x-www-form-urlencoded` validation on `POST /api/auth/backchannel-logout` in `internal/handlers/auth.go`, complying with OpenID Connect Back-Channel Logout 1.0 (Section 2.5).
- **RFC 6265 Cookie Expiration Compatibility:** Added explicit `Expires: time.Now().Add(...)` alongside `MaxAge` in `SetSessionCookie` and `GetAuthURL` in `internal/auth/auth.go`, guaranteeing cookie lifecycle persistence across older HTTP/1.0 agents and embedded webviews.
- **Public Status Page Landmark Accessibility:** Added `role="region" aria-label="Incidencias activas"` to `<div class="incidents">` in `internal/handlers/public.go`, providing screen reader users a designated navigation landmark for active incident alerts (WCAG 2.1 SC 1.3.1 & SC 2.4.1).

## v0.4.15 — Monitor Index Optimization, Prober Mutex Consolidation, OIDC Logout & Focus Styling (2026-09-12)

- **Database Index Optimization (`idx_monitor_created_at`):** Added `CREATE INDEX IF NOT EXISTS idx_monitor_created_at ON monitor(created_at ASC);` in `internal/database/schema.go`. This completely eliminates SQLite's temporary B-tree sorting (`USE TEMP B-TREE FOR ORDER BY`) when listing monitors in `database.ListMonitors`, enabling index-backed sequential scans on monitor retrieval across the dashboard, prober cycles, and status page rendering.
- **Prober Mutex Single-Lock Consolidation (`cleanupStaleLocked`):** Unified `cleanupStaleLocked` within the primary mutex lock critical sections in `runDue` and `ProbeAll` (`internal/services/prober.go`). Extracted a thread-safe wrapper `cleanupStale` for public callers while avoiding redundant consecutive mutex acquisition/release cycles on every 1-second ticker evaluation.
- **OIDC Back-Channel Logout Spec Compliance (`Pragma: no-cache`):** Added `w.Header().Set("Pragma", "no-cache")` alongside `Cache-Control: no-cache, no-store` in `BackchannelLogout` (`internal/handlers/auth.go`), achieving strict compliance with OpenID Connect Back-Channel Logout 1.0 (Section 2.7).
- **Explicit HTTP 200 Status on HEAD Method (`/`):** Added explicit `w.WriteHeader(http.StatusOK)` prior to returning on `GET/HEAD /` in `internal/handlers/public.go`, ensuring deterministic status code delivery before omitting the response body for HEAD requests.
- **Table Keyboard Region Focus Ring Styling Polish:** Enhanced `.table-wrap:focus-visible` with `border-radius: 4px` in `internal/handlers/public.go`, aligning the high-contrast focus indicator with modern aesthetic standards and WCAG 2.1 SC 2.4.7 focus appearance.

## v0.4.14 — Prober In-Flight Protection, Mutex I/O Release & Full ASCII Sanitization (2026-09-11)

- **Prober In-Flight Overlapping Probe Prevention (`inFlight` Map):** Introduced an in-flight tracking map in `internal/services/prober.go`. `runDue` skips monitors with a probe currently in execution and marks dispatched monitors as in-flight under `p.mu`. Cleared upon probe completion in `recordOutcome`. This prevents dog-piling / stampeding on slow or timing-out services (which previously spawned redundant probes on every 1-second tick while in-flight), eliminating concurrency semaphore starvation and duplicate checks.
- **Prober Mutex Critical Section Minimization (SQLite I/O Released from Mutex):** Streamlined `recordOutcome` in `internal/services/prober.go` by restricting `p.mu.Lock()` exclusively to in-memory state mutations (`consecOK`, `consecFail`, `lastRun`, `inFlight`), releasing the mutex before invoking SQLite writes (`CloseIncident`, `CreateIncidentStrict`). This reduces mutex hold times from milliseconds of disk I/O down to nanoseconds.
- **Comprehensive ASCII Control Character Validation (`ValidateMonitor`):** Enhanced `database.ValidateMonitor` in `internal/database/monitors.go` to reject all ASCII control bytes (`< 0x20` and `0x7F` DEL) in monitor targets, strictly enforcing RFC 3986 section 2 URI specifications and guarding against socket/dialer protocol errors.
- **HTML5 Semantic Time on Incident Notes & Tabular Numbers:**
  - *RFC 3339 Update Timestamps:* Rendered update note timestamps within semantic `<time datetime="%s">%s</time>` tags in `internal/handlers/public.go`.
  - *Tabular Figures:* Applied `font-variant-numeric: tabular-nums` to public table styling, ensuring consistent numeral widths and jitter-free alignment across uptime percentages and latency figures.
  - *High-Visibility Focus Ring:* Declared `footer a:focus-visible` outline for keyboard navigation accessibility according to WCAG 2.1 SC 2.4.7.

## v0.4.13 — Monitor Target Sanitization, Prober Mutex Consolidation & HTML5 Semantic Time (2026-09-11)

- **Defensive Monitor Target Sanitization against Control Characters:** Extended `database.ValidateMonitor` in `internal/database/monitors.go` to reject targets containing ASCII control characters (`\r`, `\n`, `\t`, `\x00`). This guards against HTTP header/request splitting and low-level socket protocol errors at monitor creation/update time before reaching probe dispatchers.
- **Prober Concurrency & Mutex Critical Section Optimization:** Refactored `runDue` in `internal/services/prober.go` to snapshot due monitors within a single, unified `p.mu.Lock()` critical section instead of acquiring/releasing locks per monitor iteration. Additionally, encapsulated `p.lastRun[m.ID] = now` inside `recordOutcome` under its existing mutex lock, completely eliminating redundant subsequent mutex locks across both `runDue` and `ProbeAll`.
- **HTML5 Semantic Time & Mobile Browser Theme-Color Polish:**
  - *RFC 3339 `<time datetime="...">`:* Rendered incident opening timestamps inside semantic `<time datetime="%s">%s</time>` elements formatted with standard RFC 3339 timestamps in `internal/handlers/public.go`, enhancing machine-readability and browser accessibility.
  - *Dual `<meta name="theme-color">`:* Added responsive light (`#f6f8fa`) and dark (`#0d1117`) theme color declarations conditioned on `(prefers-color-scheme: ...)`, synchronizing mobile browser status/address bars with the public status page theme.
  - *External Link Hardening (`rel="noopener noreferrer"`):* Enforced `rel="noopener noreferrer"` on external footer links (`AccountURL`, `EnrollURL`), preventing reverse tabnabbing on external redirects.

## v0.4.12 — COOP & CORP Hardening, WCAG 2.1 AA A11y, Prober Outage Optimization & Status Code Bounds (2026-09-11)

- **Browsing Context Isolation & DNS Leak Prevention (`COOP` + `X-DNS-Prefetch-Control`):** Added `Cross-Origin-Opener-Policy: same-origin` and `X-DNS-Prefetch-Control: off` to `securityHeaders` in `internal/handlers/router.go`. COOP isolates the top-level browsing context against cross-window leaks, Spectre timing attacks, and malicious window opener references, while disabling DNS prefetching protects user privacy from ambient domain lookups.
- **Cross-Origin-Resource-Policy (CORP) on Public Telemetry & Badges:** Configured `Cross-Origin-Resource-Policy: cross-origin` across `/badge/{id}.svg`, `/api/status.json`, `/api/monitors/{id}/uptime`, and CORS `OPTIONS` preflight in `internal/handlers/public.go` and `internal/handlers/router.go`. This enables secure embedding and data ingestion into third-party dashboards and doc sites enforcing `Cross-Origin-Embedder-Policy: require-corp`.
- **WCAG 2.1 Level AA Accessibility Enhancements on Public Status Page:**
  - *Color Contrast Compliance (SC 1.4.3):* Elevated footer text color to `#666` in light mode (5.74:1) and `#999` in dark mode (7.6:1), comfortably exceeding the 4.5:1 AA contrast ratio.
  - *Keyboard-Navigable Scrollable Table Region (SC 2.1.1):* Configured `role="region" aria-label="Servicios monitoreados" tabindex="0"` on `.table-wrap` along with a high-visibility focus ring (`:focus-visible`), enabling keyboard-only users to scroll wide monitor tables on mobile or narrowed viewports.
  - *Screen Reader Emoji Isolation:* Wrapped table status emojis (`🟢`, `🔴`, `⏸️`, `⚪`) in `<span aria-hidden="true">%s</span>` to eliminate verbose synthetic speech announcements ("círculo verde grande...") before the semantic status string.
  - *Explicit UTF-8 Favicon Media Type:* Declared `data:image/svg+xml;charset=utf-8,...` ensuring cross-platform SVG emoji rendering across all browser engines.
- **Prober Sustained Outage Query Elimination (`consecFail == failThreshold`):** Refactored `recordOutcome` in `internal/services/prober.go` to trigger `database.OpenIncident` strictly on the exact threshold transition (`p.consecFail[m.ID] == p.failThreshold`). Symmetrical to healthy recovery, this eliminates repeated `CreateIncidentStrict` and `OpenIncidentForMonitor` SQLite queries on every probe cycle during prolonged outages.
- **Defensive Telemetry Status Code Bounds:** Clamped HTTP status codes in `database.RecordCheck` (`code < 0 || code > 999 -> code = 0`), safeguarding queries and reporting against corrupt or out-of-range integer values.

## v0.4.11 — Content-Security-Policy Hardening, Native Color-Scheme, Prober Socket Draining & RFC 6265 Cookie Eviction (2026-09-11)

- **Content-Security-Policy (CSP) Hardening (`base-uri 'none'; form-action 'self'`):** Strengthened CSP directives in `internal/handlers/router.go` by appending `base-uri 'none'; form-action 'self';`. This provides robust defense-in-depth against base-tag hijacking (which could alter target origins for relative URLs) and restricts form submission endpoints strictly to the same origin, adhering to OWASP Secure Headers recommendations.
- **Native Color-Scheme & White-Flash Prevention:** Added `<meta name="color-scheme" content="light dark">` in the `<head>` and `:root{color-scheme:light dark}` in the public stylesheet (`internal/handlers/public.go`). This signals native dark mode support directly to browser rendering engines, eliminating jarring white flashes between the 60-second public status page auto-refresh cycles on dark-themed browsers.
- **Prober Keep-Alive Socket Draining (`CloseIdleTransport`):** Introduced `services.CloseIdleTransport()` called during the graceful shutdown sequence in `cmd/statusdrop/main.go`. This explicitly invokes `tr.CloseIdleConnections()` on the internal HTTP transport, immediately releasing up to 100 pooled keep-alive TCP sockets without waiting for the 90-second idle connection timeout. In addition, added defensive non-negative latency clamping (`latency < 0 -> latency = 0`) to `ProbeHTTPWithContext` and `ProbeTCPWithContext`.
- **RFC 6265 Explicit Cookie Expiration (`Expires: time.Unix(1, 0)`):** Hardened cookie removal in `internal/auth/auth.go` (`ClearSessionCookie`) and `internal/handlers/auth.go` (state cookie deletion) by complementing `MaxAge: -1` with `Expires: time.Unix(1, 0)`. This guarantees immediate browser eviction across older HTTP/1.0 caching proxies, mobile webviews, and legacy clients that ignore negative `Max-Age` headers.

## v0.4.10 — HTTP HEAD Support, 0700 DB Hardening, Concurrency Shutdown & Transactional OIDC Sessions (2026-09-11)

- **HTTP HEAD Method Support across Public & Telemetry Endpoints:** Registered `r.Head` across `/robots.txt`, `/`, `/api/status.json`, `/badge/{id}.svg`, and `/api/monitors/{id}/uptime` in `internal/handlers/router.go`. Handlers omit response body while delivering complete headers. Expanded CORS preflight headers to `Access-Control-Allow-Methods: GET, HEAD, OPTIONS`, ensuring seamless compatibility with markdown image proxies (GitHub Camo, GitLab, Slack) and external monitoring probes.
- **Database Directory Security Hardening (`0700`):** Restricted `os.MkdirAll` directory permissions in `internal/database/db.go` from `0755` to `0700` (`rwx------`) and added `chmod 700 /data` in `Dockerfile`, isolating sensitive OIDC session proofs and internal monitor targets to the StatusDrop process UID (in strict alignment with `DEPLOYMENT.md`).
- **Concurrent Graceful Shutdown with Bounded Prober Timeout:** Modified the shutdown orchestrator in `cmd/statusdrop/main.go` to invoke `stopProber()` immediately upon OS signal reception, canceling active network probes concurrently with HTTP server connection draining, backed by a 5-second defensive timeout fallback.
- **Transactional OIDC Session Persistence (`saveOIDCSession`):** Enclosed the cleanup of expired session tokens and insertion of newly minted sessions within an explicit SQLite transaction (`BeginTx` / `Commit`) in `internal/auth/revocation.go`, guaranteeing atomic session lifecycle changes and eliminating redundant WAL frame commits during login callbacks.

## v0.4.9 — ACID Migrations, Latency Clamping, Table Row A11y & Spanish Prober Incidents (2026-09-11)

- **ACID Transactional SQLite Migrations (`db.Migrate()`):** Wrapped all 19 DDL statements inside an explicit SQLite transaction (`tx, err := db.Begin() ... defer tx.Rollback() ... tx.Commit()`) in `internal/database/schema.go`. SQLite supports transactional DDL natively; this guarantees atomic all-or-nothing schema setup upon server bootstrap and consolidates 19 separate autocommit WAL writes into a single atomic commit.
- **Defensive Telemetry Latency Clamping:** Added non-negative latency clamping (`if latencyMS < 0 { latencyMS = 0 }`) to `RecordCheck` in `internal/database/monitors.go`, shielding the telemetry store and `p95` calculations against negative latencies resulting from clock skew, NTP step shifts, or virtualized hypervisor jitter.
- **WCAG 2.1 Level AA Semantic Row Headers (`<th scope="row">`):** Refactored the public status page monitor table (`internal/handlers/public.go`) to output `<th scope="row">%s</th>` for each monitor name cell, establishing explicit programmatic row associations for screen readers (Success Criterion 1.3.1 Info and Relationships). Decoupled header typography in CSS (`thead th` vs `tbody th`) to maintain clean, crisp styling across light and dark themes.
- **Spanish Incident Title Harmonization:** Harmonized automated incident titles triggered by the prober (`internal/services/prober.go`) to `" presenta fallos"` (and `"Monitor con fallos"` default fallback in `internal/database/monitors.go`), aligning incident alerts with the Spanish-localized public UI and operations dashboard.

## v0.4.8 — SQLite Covering Indexes, Prober ProbeAll Sync, Permissions-Policy & Cache Hardening (2026-09-11)

- **SQLite Covering Indexes (100% Index-Only Scans on Telemetry):** Upgraded `check_` database indexes in `internal/database/schema.go` to `idx_check_ts_covering (ts, monitor_id, ok, latency_ms)` and `idx_check_monitor_ts_covering (monitor_id, ts DESC, ok, latency_ms)`. SQLite executes `SEARCH check_ USING COVERING INDEX` across `UptimeWindowAll`, `DaySeries`, `UptimeWindow`, and `Prune`, eliminating random table lookups into the main `check_` table and serving status page metrics directly from RAM/cache.
- **Prober `ProbeAll` LastRun Synchronization:** Updated `p.lastRun[o.m.ID] = o.ts` in `ProbeAll` (`internal/services/prober.go`) under mutex protection, ensuring on-demand or test probes keep internal scheduling timestamps synchronized with periodic `runDue` ticks.
- **Permissions-Policy Security Hardening:** Added `Permissions-Policy: accelerometer=(), camera=(), geolocation=(), gyroscope=(), magnetometer=(), microphone=(), payment=(), usb=()` to `securityHeaders` middleware in `internal/handlers/router.go`, strengthening defense-in-depth against browser API abuse (OWASP / Mozilla Observatory A+).
- **Public Page Cache Hardening & SEO Meta:** Explicitly set `Cache-Control: no-cache, no-store, must-revalidate` in `h.index` (`internal/handlers/public.go`) preventing CDNs and reverse proxies from caching stale outage status, and added `<meta name="description" ...>` for search crawlers.
- **Orphan Code Elimination:** Removed unused scaffold package `internal/web/doc.go`.

## v0.4.7 — Dynamic SVG Favicon, WCAG Table Accessibility, Prober Memory Cleanup & robots.txt (2026-09-11)

- **Dynamic Data-URI SVG Favicon for Pinned Tabs:** In `internal/handlers/public.go`, embedded a dynamic `<link rel="icon">` using inline SVG data-URIs: rendering `🔴` when active incidents exist and `🟢` when all monitors are operational. Pinned tabs in modern browsers (Chrome, Edge, Firefox, Safari) do not render `<title>` text, making this visual indicator vital for SRE/operations monitoring while eliminating browser 404 requests for `/favicon.ico`.
- **WCAG 2.1 Level AA Table Accessibility:** Added semantic `<th scope="col">` attributes across all columns in the public status table (`Servicio`, `Estado`, `Uptime 24h`, `p95`), ensuring screen readers correctly associate data cells with column headers.
- **Prober Memory Cleanup Completeness:** Extended `cleanupStale` in `internal/services/prober.go` to iterate over `p.consecOK`, ensuring monitors deactivated or removed while healthy do not leak stale entries in memory.
- **Search Engine & Crawler Protection (`/robots.txt`):** Added a dedicated `/robots.txt` route serving `Allow: /` and `Disallow: /admin/`, `Disallow: /auth/`, and `Disallow: /api/auth/` with `Content-Type: text/plain; charset=utf-8` and `Cache-Control: public, max-age=86400`.

## v0.4.6 — Dynamic Tab Alert Title, Custom Branding, Slowloris Hardening & Query DRY (2026-09-11)

- **Dynamic Browser Tab Incident Alerting:** In `internal/handlers/public.go`, the public status page dynamically updates the document `<title>`: if active incidents exist, it renders `<title>🔴 Incidencia activa — {Title}</title>`; when all systems are operational, it renders `<title>{Title}</title>`. In combination with the 60s auto-refresh, operators can instantly detect outages in pinned or background tabs without client-side JavaScript, while screen readers immediately announce active alerts upon navigation.
- **Configurable Custom Branding (`STATUSDROP_TITLE`):** Added `STATUSDROP_TITLE` environment variable (defaulting to `"StatusDrop"`), allowing operators to rebrand the public page title, main `<h1>` heading, and footer brand name to their organization or infrastructure identity.
- **Slowloris DoS Hardening (`ReadHeaderTimeout`):** Configured `ReadHeaderTimeout: 5 * time.Second` on `http.Server` in `cmd/statusdrop/main.go` to mitigate Slowloris denial-of-service attacks (satisfying Go production security guidelines and `gosec` G112).
- **Deduplicated Query Parameter Parsing (`parseDaysQuery`):** Extracted `parseDaysQuery` helper in `internal/handlers/public.go` to cleanly deduplicate `?days=` reading, integer parsing, and bounds clamping (1 to 90, default 30) across `/api/monitors/{id}/uptime` and `/badge/{id}.svg`.

## v0.4.5 — UTF-8 Rune Safety, Prober Shutdown Discard & Strict JSON Decoding (2026-09-11)

- **UTF-8 Rune-Safe String Truncation:** Implemented `TruncateUTF8` in `database` to truncate error messages, incident titles, and update notes at clean rune boundaries (`utf8.RuneStart`), preventing broken multi-byte sequences and database encoding errors from non-ASCII/emoji characters.
- **Incident Title Whitespace & Control Character Normalization:** Applied `strings.Join(strings.Fields(title), " ")` in `database.CreateIncidentStrict`, collapsing redundant whitespaces and stripping newline/tab characters from incident titles.
- **Prober Shutdown Cancellation Discarding:** Filtered out probe failures caused by prober context cancellation during graceful server shutdown or restart, preventing false-positive downtime records and spurious incident creation.
- **Strict Single-Document JSON Decoding:** Added `decodeJSON` helper in admin handlers to reject payloads containing trailing garbage or multiple concatenated JSON documents with `400 Bad Request`.

## v0.4.4 — W3C CORS Preflight OPTIONS, Healthy Prober Query Elimination & Schema Deduplication (2026-09-11)

- **W3C CORS Preflight (`OPTIONS`) Routing:** Added explicit HTTP `OPTIONS` routing on `/api/status.json`, `/badge/{id}.svg`, and `/api/monitors/{id}/uptime` via `h.optionsCORS`, returning `204 No Content` with `Access-Control-Allow-Origin: *`, `Access-Control-Allow-Methods: GET, OPTIONS`, `Access-Control-Allow-Headers: *`, and `Access-Control-Max-Age: 86400` to prevent browser preflight 405 failures.
- **Healthy Prober Query Elimination (~400k Queries/Day Saved):** Refactored `recordOutcome` in `services.Prober` to check for open incidents only on the exact recovery transition (`consecOK == okThreshold`) and clamped consecutive counters, eliminating redundant SQLite queries on healthy monitors during routine probing.
- **SQLite Index Deduplication:** Replaced redundant single-column index `idx_incident_monitor` with `DROP INDEX IF EXISTS idx_incident_monitor;` in `schema.go`, relying on the composite index `idx_incident_monitor_opened (monitor_id, opened_at DESC)` and reducing disk write amplification.
- **Configured Public Footer Links:** Integrated `AccountURL` and `EnrollURL` into the public status page footer when configured (`STATUSDROP_ACCOUNT_URL`, `STATUSDROP_ENROLL_URL`, `STATUSDROP_FOOTER_LINKS`).
- **HEAD Healthcheck Payload Omission:** Optimized `h.healthz` to bypass JSON encoding when servicing `HEAD` requests.

## v0.4.3 — Public CORS Headers, SVG Badge Accessibility, HEAD Healthcheck & Name Sanitization (2026-09-11)

- **HEAD Method for `/healthz`:** Added explicit HTTP `HEAD` route support on `/healthz`, returning `200 OK` with zero response body for cloud load balancers and container orchestration readiness probes (AWS ALB, Kubernetes, GCP Cloud Run) configuring `HEAD` checks to minimize egress.
- **Public CORS Headers:** Added `Access-Control-Allow-Origin: *` and `Access-Control-Allow-Methods: GET, OPTIONS` headers to `/api/status.json`, `/api/monitors/{id}/uptime`, and `/badge/{id}.svg`. This enables cross-origin status ingestion from decoupled single-page apps, static doc sites, and external monitoring dashboards without browser CORS blocking.
- **SVG Badge Accessibility (`<title>` Element):** Embedded an accessible `<title>uptime: %s</title>` element within generated SVG badges, enabling screen readers to announce uptime percentages and browsers/tooltips to expose SVG title metadata.
- **Monitor Name Whitespace and Control Character Normalization:** Applied `strings.Join(strings.Fields(name), " ")` in `database.CreateMonitor` and `database.UpdateMonitor`, cleanly collapsing multiple spaces and stripping newline/carriage-return/tab control characters from service names.

## v0.4.2 — Incident History Indexing, In-Memory SQLite Temp Store, Badge Days Query & Mobile Responsive Table (2026-09-11)

- **Incident History Composite Indexing:** Added `idx_incident_monitor_opened` on `incident(monitor_id, opened_at DESC)` and `idx_incident_opened_at` on `incident(opened_at DESC)`, enabling streaming indexed scans for both global and monitor-specific incident histories without in-memory filesorts.
- **In-Memory SQLite Temp Store for Read-Only Containers:** Appended `&_pragma=temp_store(MEMORY)` to SQLite connection DSN, ensuring all internal temporary tables and sorting buffers reside in RAM and preventing disk I/O errors in hardened `read_only: true` Docker containers.
- **Badge Days Range Support (`?days=`):** Supported dynamic days window (`?days=1-90`, defaulting to 30) on `/badge/{id}.svg`, allowing users to embed 7-day, 30-day, or 90-day SVG badges.
- **Prober State Memory Cleanup:** Expanded `cleanupStale` to comprehensively clean inactive and deleted monitors across `lastRun`, `consecOK`, and `consecFail`.
- **Public Mobile Responsiveness:** Wrapped the status table in `.table-wrap` with horizontal smooth touch scrolling, preventing layout clipping on small mobile viewports (320px-375px).

## v0.4.1 — ACID Incident Updates, Specialized OIDC Logout Queries, Strict Conflict Enforcement & Target Guardrails (2026-09-11)

- **ACID Transaction for Incident Updates:** Enclosed incident note appending in `database.AddIncidentUpdate` within a SQLite transaction (`tx`), eliminating lost-update race conditions when multiple operators publish progress notes simultaneously.
- **Specialized OIDC Backchannel Logout Queries:** Replaced parameterized disjunctions `WHERE (? = '' OR subject = ?) AND (? = '' OR sid = ?)` with explicit query branches (`subject` + `sid`, `subject` only, `sid` only) ensuring deterministic $O(\log N)$ index seek execution on `idx_oidc_sessions_subject` and `idx_oidc_sessions_sid`.
- **Strict Conflict Enforcement on Incident Opening:** Added `database.CreateIncidentStrict` and integrated it with `adminOpenIncident` to guarantee HTTP `409 Conflict` under all concurrency conditions, strictly honoring `CONTRATOS.md`.
- **Target URL Length Guardrail:** Enforced a 2048-character maximum length limit on monitor `target` in `ValidateMonitor`, preventing oversized payload storage and downstream HTTP client latency anomalies.
- **Prober User-Agent Header Modernization:** Updated HTTP probe User-Agent string to `StatusDrop/0.4 (+https://github.com/Ulzuhan/statusdrop)`.
- **Environment Variable Homogenization & Memory Preallocation:** Normalized `STATUSDROP_FOOTER_LINKS` with backwards compatibility fallback for `KAICORP_FOOTER_LINKS`, and preallocated hash map capacity in `database.DaySeries`.

## v0.4.0 — OIDC Session SID Indexing, Query Sort Elimination, Maintenance Backoff & Public Timeline Timestamps (2026-09-11)

- **OIDC Session SID Indexing:** Added `idx_oidc_sessions_sid` index on `oidc_sessions(sid)`, optimizing OIDC Back-Channel Logout 1.0 lookups from full table scans to $O(\log N)$ for identity providers issuing tokens by session ID.
- **Query Sort Elimination in `UptimeWindowAll`:** Removed redundant `ORDER BY monitor_id, ts DESC` from the 24h checks query, allowing SQLite to execute a streaming index scan across `idx_check_ts` without temporary in-memory sorting or B-tree filesorts.
- **Maintenance Backoff Resilience:** Implemented 1-hour retry backoff on `database.Prune` failures in the prober loop, preventing log flooding (up to 3,600 error lines/hour) during transient disk locks or resource contention.
- **Public Timeline Update Timestamps:** Enriched public status page `/` active incident updates with UTC timestamps (`[15:04 UTC]`), providing immediate temporal context for public incident notes with zero JS.
- **Defensive Configuration Bounding:** Enforced strict bounds on `TimeoutMS` (500ms-30s), `FailThreshold` (>=1), `OKThreshold` (>=1), and `RetentionDays` (>=1) during `config.Load`.
- **Cascade Deletion Verification:** Added automated integration test certifying that deleting a monitor cleanly cascades and purges all associated checks and incidents via SQLite foreign key constraints.

## v0.3.9 — Batch Uptime Window Aggregation, Incident Filtering Precision, Atomic Maintenance & Prober Hardening (2026-09-11)

- **Batch Uptime Window Aggregation ($O(1)$ DB Roundtrips):** Implemented `database.UptimeWindowAll` and `UptimeStats` struct, aggregating 24h up/down checks and p95 latencies for all monitors in a single SQLite query. Refactored both `/` and `/api/status.json` to reduce database queries from $N+2$ to a constant 3 queries, dramatically reducing overhead and mutex contention as the monitor portfolio grows.
- **Incident Filter Precision (`?open=true&monitor_id={id}`):** Supported scoped open incident lookup in `GET /admin/incidents` via `database.OpenIncidentForMonitor`, returning solely the target monitor's open incident instead of bypassing the monitor filter. Clamped query `?limit=` gracefully to 500 when exceeded.
- **Admin Incident Input Validation:** Required non-empty `title` (`strings.TrimSpace`) on `POST /admin/incidents`, rejecting blank or whitespace-only submissions with `400 Bad Request` to match update note validation semantics.
- **Unified Maintenance Atomicity in `Prune`:** Moved expired OIDC session and logout JTI deletions into the single ACID transaction (`tx`) inside `database.Prune`, reducing daily maintenance WAL disk commits from 3 to 1.
- **Prober Custom HTTP Status Code Resilience:** Added diagnostic fallback `res.Err = fmt.Sprintf("HTTP %d", resp.StatusCode)` in `ProbeHTTPWithContext` when `http.StatusText` returns empty (e.g. custom CDN/proxy error codes 499, 520-522).
- **Defensive Check Interval Bounding:** Enforced interval bounds (10s to 3600s) on `STATUSDROP_CHECK_INTERVAL_S` during `config.Load` to prevent misconfigured environments from causing monitor creation validation failures.

## v0.3.8 — Incident Timeline Updates, Monitor-Specific Incident Filtering, Connection Pooling & Observability (2026-09-11)

- **Incident Timeline Updates (Progress Notes):** Added `POST /admin/incidents/{id}/updates` endpoint and `database.AddIncidentUpdate` method, allowing operators to append chronological progress notes (`IncidentUpdate` struct with `ts` and `message`) to active or past incidents.
- **Public Timeline Presentation:** Enhanced the public status page `/` active incident display to show the latest operational progress note beneath the incident title with zero JS.
- **Monitor-Scoped Incident Filtering:** Implemented `?monitor_id={id}` query parameter on `GET /admin/incidents` backed by `database.ListIncidentsForMonitor`, enabling single-service incident audit and history inspection.
- **HTTP Keep-Alive Connection Pooling Optimization:** Configured `MaxIdleConnsPerHost: 10` on the prober's shared HTTP transport, ensuring connection reuse across consecutive checks when multiple monitors target services hosted on the same server or ingress controller.
- **Prober Database Error Observability:** Added explicit error logging in `recordOutcome` when `database.RecordCheck` encounters a failure, surfacing transient SQLite disk or locking errors during background polling.

## v0.3.7 — Database-Enforced Non-Stacking Incidents, Atomic UPSERT, Active Healthcheck & REST Pagination (2026-09-11)

- **Database-Enforced Incident Invariant:** Created a unique partial index `idx_open_incident_per_monitor` on `incident(monitor_id) WHERE closed_at IS NULL`. Guarantees at the storage engine level that no monitor can accumulate stacked open incidents, with graceful idempotent fallback in `database.OpenIncident`.
- **Atomic UPSERT Daily Prune:** Refactored `Prune` aggregation to use SQLite's native `INSERT ... ON CONFLICT(monitor_id, day) DO UPDATE SET ...` syntax, eliminating the dual-query UPDATE-check-INSERT pattern and cutting disk operations in half during rollups.
- **Automated Expired Logout JTI Purge:** Included `DELETE FROM oidc_logout_jtis WHERE expires_at <= ?` in the daily `Prune` routine, preventing unbounded accumulation of stale backchannel anti-replay tokens.
- **Active Database Health Checking:** Connected `/healthz` to `h.db.PingContext(r.Context())`, responding `503 Service Unavailable` on database stalls or filesystem corruption to support automated orchestrator container restarts.
- **Incidents REST API Pagination:** Added support for `?limit=N` query parameter in `GET /admin/incidents` (validating limits up to 500), enhancing operator visibility for large incident histories.

## v0.3.6 — Accessible Dark Mode, Paused Monitor State Hygiene, Error Truncation & Memory Pre-allocation (2026-09-11)

- **Accessible Dark Mode & Theme Adaptation:** Added explicit `background: #fff;` and native `@media (prefers-color-scheme: dark)` styling to the public HTML status page `/`, providing an automatic, zero-JS dark theme (`#121212` background, readable `#e0e0e0` text, adjusted incident badges and table borders) and preventing contrast issues across different OS/browser defaults.
- **Prober State Hygiene for Paused Monitors:** Refined `cleanupStale` in the prober to track only `Active == 1` monitors, ensuring that pausing a monitor immediately clears its consecutive failure/success counters and `lastRun` timestamp. Unpausing a monitor evaluates it with a completely clean state.
- **Defensive Error Truncation:** Capped `errStr` in `database.RecordCheck` to a maximum of 500 characters, preventing accidental database bloat from verbose networking or TLS error messages.
- **Heap Allocation Optimization:** Pre-allocated initial capacity for the latency slice in `database.UptimeWindow` (`make([]int, 0, 128)`), eliminating intermediate slice growth reallocations for standard probe windows.
- **Public Handler Error Propagation:** Propagated database errors from `database.UptimeWindow` in `h.index` to return HTTP 500 cleanly rather than ignoring errors.

## v0.3.5 — SQL Engine Aggregation, Open Incident Partial Indexing & Prober Context Timeouts (2026-09-11)

- **SQL Engine DaySeries Aggregation:** Delegated per-day check aggregation in `DaySeries` directly to SQLite using `GROUP BY date(ts, 'unixepoch')`. Reduces row retrieval and memory footprint from up to 700,000 checks to at most 90 rows, drastically improving response times for `/api/monitors/{id}/uptime` and `/badge/{id}.svg`.
- **Open Incidents Partial Index:** Added SQLite partial index `idx_incident_open` on `incident(opened_at DESC) WHERE closed_at IS NULL`. Eliminates table scans on `ListOpenIncidents` for every root page view (`/`) and status polling (`/api/status.json`), keeping public endpoints $O(1)$ regardless of incident history size.
- **Prober Context Timeout Consistency:** Enforced uniform context deadlines in `ProbeTCPWithContext` using `context.WithTimeout`, aligning TCP probing behavior with HTTP probing under cancellation and timeout boundaries.

## v0.3.4 — Graceful Shutdown Inversion, Incident Retrieval, DB Connection Lifetime & Observability (2026-09-11)

- **Graceful Shutdown Order:** Reordered server shutdown sequence in `cmd/statusdrop/main.go` so `server.Shutdown(ctx)` drains incoming HTTP traffic first before stopping background prober goroutines and closing SQLite, preventing race conditions or 502s on process termination.
- **REST Incident Retrieval:** Implemented `GET /admin/incidents/{id}` endpoint and `database.GetIncident`, completing single incident lookup and reusing it in `database.CloseIncident`.
- **Database Connection Lifetime:** Configured `sqlDB.SetConnMaxLifetime(1 * time.Hour)` alongside `SetConnMaxIdleTime(5m)` to ensure clean file descriptor rotation in 24/7 container deployments.
- **Router Deduplication:** Reused instantiated `ah.BackchannelLogout` handler instead of allocating redundant `NewAuthHandler` struct in `router.go`.
- **Prober Prune Observability:** Added explicit error logging (`log.Printf`) when daily `database.Prune` fails during prober execution.
- **Public Handler Error Handling:** Handled database errors from `database.ListOpenIncidents` inside `h.index` gracefully, returning HTTP 500 instead of failing silently.

## v0.3.3 — Database Indexing, REST Completeness, Input Sanitization & UI Polish (2026-09-11)

- **Database Performance & Indexing:** Added index `idx_check_ts` on `check_(ts)` and `idx_oidc_logout_jtis_expiry` on `oidc_logout_jtis(expires_at)`. Prevents expensive full table scans during daily `Prune` on large check datasets.
- **REST CRUD Completeness:** Added `GET /admin/monitors/{id}` endpoint with full 200/404 handling via `database.GetMonitor`, completing standard REST CRUD operations for monitors.
- **Input Sanitization:** Added `strings.TrimSpace(target)` at the beginning of `ValidateMonitor` to gracefully accept and sanitize targets with leading or trailing whitespace before URL or host:port parsing.
- **OIDC Hygiene:** Invalidated the temporary one-time `statusdrop_oidc_state` cookie (`MaxAge: -1`) immediately upon successful callback completion.
- **Public HTML Usability & Design:** Added responsive system-font inline CSS (`system-ui`) and an admin footer link (`/admin/monitors`) to the public status page `/` while strictly maintaining the zero-JS constraint.
- **Prober Defensiveness:** Added fallback default `retentionDays = 90` in `NewProber` when invalid values (< 1) are configured.

## v0.3.2 — Data Atomicity, API Completeness, Streaming Prober & Hardening (2026-09-11)

- **Database Atomicity:** Wrapped `day_rollup` aggregation and check deletion in `Prune` inside a single ACID transaction (`BeginTx`), preventing duplicate check counts in the event of mid-prune server crashes or restarts.
- **Admin API Completeness:** Added `GET /admin/incidents` endpoint with support for optional `?open=true` filter and `ListAllIncidents` database query, fulfilling the full CRUD contract for `/admin/incidents`.
- **Prober Concurrency & Streaming:** Switched prober batch collection from head-of-line blocking (`wg.Wait()`) to channel-based streaming (`outcomesCh`), ensuring completed probes are immediately recorded in SQLite and update `lastRun` without waiting for slow or timed-out probes.
- **HTTP Client Reusability:** Replaced per-probe `&http.Client{}` instantiations with a shared, keep-alive pooled client with `CheckRedirect: ErrUseLastResponse` and context deadlines.
- **Public Status Page Incident Presentation:** Rendered an active incidents banner with monitor name, incident title, and elapsed time on `/`; prioritized open incident state over uptime check counts so that monitors with open incidents always display `🔴 incidencia`.
- **Security & Headers:** Injected `Content-Security-Policy: default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none';` via `securityHeaders`.
- **Auth Tolerance:** Added 60s clock-skew tolerance to session creation timestamp validation (`session.CreatedAt > now + 60`).
- **Cleanliness:** Removed unused `currentSession` function in `admin.go` and synchronized startup banner log to `v0.3.2`.

## v0.3.1 — Polish, Hardening & Go 1.27 Migration (2026-09-10)

- **Go 1.27 Migration:** Toolchain, Dockerfile (multi-arch `TARGETARCH`), and CI updated to Go 1.27.
- **Security & Headers:** Redacted internal target URLs/IPs from `/api/status.json` to prevent network topology leakage; added `POST /auth/logout` endpoint for CSRF-safe logout; added global `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, and `Referrer-Policy: strict-origin-when-cross-origin` headers.
- **Metrics Integrity & Contracts:** Removed duplicate rollup increments to prevent double-counting checks; aligned `DaySeries` and `Prune` cutoffs to midnight UTC; aligned `/api/status.json` with `CONTRATOS.md` adding `up` and `latency_p95_24h` fields.
- **Prober Hardening & Concurrency:** Configured explicit `User-Agent: StatusDrop/0.3 (+https://github.com/Ulzuhan/statusdrop)` to prevent false WAF/CDN blocks; bounded concurrent in-flight probes with a 32-worker semaphore; wired coordinated graceful prober shutdown before database closure; cleaned up stale state on deleted monitors; made incident opening resilient (`>= failThreshold`) so ongoing outages maintain/reopen incidents even after transient DB errors or manual closes.
- **Database & Resources:** Added `SetConnMaxIdleTime(5m)` to connection pool; idiomatically scoped database rows with `defer rows.Close()` in history and prune queries; automated purge of expired `oidc_sessions` during daily `Prune`; pruned dead code (`BumpRollup`, `checkOne`, `openAdmin`).
- **Contracts & Public Page:** Added `<meta http-equiv="refresh" content="60">` to public status HTML; aligned public operational state with active open incidents rather than raw 24h failure count.
- **OIDC & Admin:** Decoupled `a.mu` from network I/O in `HandleCallback` allowing concurrent logins without lock contention; added canonical IPv6 host support in `enOrigen`; made `RequiredGroup` matching case-insensitive (`strings.EqualFold`); unified bootstrap admin rules across `/auth/me` and handlers; fixed token handling when IdP omits `expires_in`; preserved monitor `active` and `interval_s` states when omitted on PUT.

## v0.3.0 — Milestone 2 (2026-09-10)

Added: OIDC login/callback/logout/me plus back-channel logout on the
admin surface, ported from the LinkUp pattern — discovery with internal
base support, sealed AES-GCM session cookies (12h absolute), live
UserInfo group checks per request with no cached-groups fallback,
server-side session rows bound to access-token lifetime, jti
anti-replay on logout tokens, bootstrap rule (no admin group
configured: any authenticated user administers until one is set).
Verified end to end against a synthetic provider in-suite: full code
flow, group gating, live revocation on group removal, backchannel kill
+ replay rejection, forged-token rejection, CSRF/empty-code rejection.

## v0.2.0 — Milestone 1 (2026-09-10)

Added: in-process prober (HTTP without redirect following, TCP), incident
open after `FAIL_THRESHOLD` consecutive failures and close after
`OK_THRESHOLD` consecutive OKs, no incident stacking, real
`/api/status.json` (24h up/down, uptime %, p95), per-day uptime series
(`days=1..90`), SVG badges (`max-age=60`), admin CRUD + manual
incidents behind a deny-by-default guard (DEV_MODE loopback allows,
no OIDC is 401, OIDC-configured is 501 until Milestone 2 group
enforcement), daily prune folding old checks into `day_rollup`
(exact up/down, never double-counted).

## v0.1.0 — Milestone 0 (2026-09-10)

Scaffold: compiles, `/healthz`, SQLite schema, contracts, hardened
Dockerfile/compose, CI. Domain routes return `501 not_implemented`.
