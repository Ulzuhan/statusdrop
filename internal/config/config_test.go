package config

import (
	"strings"
	"testing"
)

func TestPortClamping(t *testing.T) {
	tests := []struct {
		name     string
		envVal   string
		expected int
	}{
		{"zero port clamps to default", "0", 3468},
		{"negative port clamps to default", "-1", 3468},
		{"too large port clamps to default", "65536", 3468},
		{"valid port 8080 preserved", "8080", 8080},
		{"valid port 1 preserved", "1", 1},
		{"valid port 65535 preserved", "65535", 65535},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("STATUSDROP_PORT", tt.envVal)
			t.Setenv("STATUSDROP_DEV_MODE", "true")
			t.Setenv("STATUSDROP_HOST", "127.0.0.1")
			cfg := Load()
			if cfg.Port != tt.expected {
				t.Fatalf("Port = %d, want %d", cfg.Port, tt.expected)
			}
		})
	}
}

func TestExternalURLSchemeValidation(t *testing.T) {
	tests := []struct {
		name       string
		accountURL string
		enrollURL  string
		wantAcct   string
		wantEnroll string
	}{
		{
			name:       "javascript scheme rejected",
			accountURL: "javascript:alert(1)",
			enrollURL:  "javascript:eval('x')",
			wantAcct:   "",
			wantEnroll: "",
		},
		{
			name:       "data scheme rejected",
			accountURL: "data:text/html,<script>alert(1)</script>",
			enrollURL:  "data:text/plain,foo",
			wantAcct:   "",
			wantEnroll: "",
		},
		{
			name:       "ftp scheme rejected",
			accountURL: "ftp://example.com/account",
			enrollURL:  "ftp://example.com/enroll",
			wantAcct:   "",
			wantEnroll: "",
		},
		{
			name:       "valid https URLs preserved",
			accountURL: "https://auth.example.com/account",
			enrollURL:  "https://auth.example.com/enroll",
			wantAcct:   "https://auth.example.com/account",
			wantEnroll: "https://auth.example.com/enroll",
		},
		{
			name:       "valid http URLs preserved",
			accountURL: "http://localhost:8080/account",
			enrollURL:  "http://localhost:8080/enroll",
			wantAcct:   "http://localhost:8080/account",
			wantEnroll: "http://localhost:8080/enroll",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("STATUSDROP_ACCOUNT_URL", tt.accountURL)
			t.Setenv("STATUSDROP_ENROLL_URL", tt.enrollURL)
			t.Setenv("STATUSDROP_DEV_MODE", "true")
			t.Setenv("STATUSDROP_HOST", "127.0.0.1")
			cfg := Load()
			if cfg.AccountURL != tt.wantAcct {
				t.Fatalf("AccountURL = %q, want %q", cfg.AccountURL, tt.wantAcct)
			}
			if cfg.EnrollURL != tt.wantEnroll {
				t.Fatalf("EnrollURL = %q, want %q", cfg.EnrollURL, tt.wantEnroll)
			}
		})
	}
}

func TestConfigDefaultsAndParsing(t *testing.T) {
	t.Setenv("STATUSDROP_DEV_MODE", "true")
	t.Setenv("STATUSDROP_HOST", "127.0.0.1")
	t.Setenv("STATUSDROP_TITLE", "  My Status Drop  ")
	t.Setenv("STATUSDROP_CHECK_INTERVAL_S", "5") // below min 10
	t.Setenv("STATUSDROP_TIMEOUT_MS", "40000")   // above max 30000
	t.Setenv("STATUSDROP_FAIL_THRESHOLD", "0")   // below min 1
	t.Setenv("STATUSDROP_OK_THRESHOLD", "0")     // below min 1
	t.Setenv("STATUSDROP_RETENTION_DAYS", "0")   // below min 1
	t.Setenv("STATUSDROP_ADMIN_USERS", "alice, bob , charlie")

	cfg := Load()
	if cfg.Title != "My Status Drop" {
		t.Fatalf("Title = %q, want 'My Status Drop'", cfg.Title)
	}
	if cfg.CheckIntervalS != 10 {
		t.Fatalf("CheckIntervalS = %d, want 10", cfg.CheckIntervalS)
	}
	if cfg.TimeoutMS != 30000 {
		t.Fatalf("TimeoutMS = %d, want 30000", cfg.TimeoutMS)
	}
	if cfg.FailThreshold != 3 {
		t.Fatalf("FailThreshold = %d, want 3", cfg.FailThreshold)
	}
	if cfg.OKThreshold != 2 {
		t.Fatalf("OKThreshold = %d, want 2", cfg.OKThreshold)
	}
	if cfg.RetentionDays != 90 {
		t.Fatalf("RetentionDays = %d, want 90", cfg.RetentionDays)
	}
	if !cfg.AdminUsers["alice"] || !cfg.AdminUsers["bob"] || !cfg.AdminUsers["charlie"] {
		t.Fatalf("AdminUsers malformed: %v", cfg.AdminUsers)
	}
	if !cfg.IsAdmin("alice", nil) {
		t.Fatalf("expected alice to be admin")
	}
	if cfg.IsAdmin("eve", nil) {
		t.Fatalf("expected eve to not be admin")
	}
}

func TestDiscoveryURLTrimming(t *testing.T) {
	raw := "https://idp.example.com/.well-known/openid-configuration"
	if got := trimDiscoverySuffix(raw); got != "https://idp.example.com" {
		t.Fatalf("trimDiscoverySuffix = %q, want https://idp.example.com", got)
	}
}

func TestLoopbackHostDetection(t *testing.T) {
	if !isLoopbackHost("127.0.0.1") || !isLoopbackHost("localhost") || !isLoopbackHost("::1") {
		t.Fatalf("expected loopback hosts to match")
	}
	if isLoopbackHost("0.0.0.0") || isLoopbackHost("192.168.1.1") {
		t.Fatalf("expected non-loopback hosts not to match")
	}
}

func TestSessionSecretHandling(t *testing.T) {
	// 1. Short secret in DevMode -> zero padded to 32 bytes
	t.Setenv("STATUSDROP_DEV_MODE", "true")
	t.Setenv("STATUSDROP_HOST", "127.0.0.1")
	t.Setenv("STATUSDROP_SESSION_SECRET", "short-secret")
	cfgDev := Load()
	if len(cfgDev.SessionSecret) != 32 {
		t.Fatalf("expected 32-byte padded secret, got %d bytes", len(cfgDev.SessionSecret))
	}
	if !strings.HasPrefix(string(cfgDev.SessionSecret), "short-secret") {
		t.Fatalf("expected padded secret to start with short-secret")
	}

	// 2. Sufficient secret (>=32 bytes)
	t.Setenv("STATUSDROP_SESSION_SECRET", "this-is-a-sufficiently-long-secret-key-for-prod!!")
	cfgLong := Load()
	if string(cfgLong.SessionSecret) != "this-is-a-sufficiently-long-secret-key-for-prod!!" {
		t.Fatalf("expected secret to match")
	}

	// 3. Empty secret in Prod -> generated ephemeral 32-byte key
	t.Setenv("STATUSDROP_DEV_MODE", "false")
	t.Setenv("STATUSDROP_SESSION_SECRET", "")
	cfgProd := Load()
	if len(cfgProd.SessionSecret) != 32 {
		t.Fatalf("expected 32-byte ephemeral secret, got %d bytes", len(cfgProd.SessionSecret))
	}
}

func TestMalformedEnvParsing(t *testing.T) {
	t.Setenv("STATUSDROP_DEV_MODE", "true")
	t.Setenv("STATUSDROP_HOST", "127.0.0.1")
	t.Setenv("STATUSDROP_CHECK_INTERVAL_S", "not_a_number")
	cfg := Load()
	if cfg.CheckIntervalS != 30 {
		t.Fatalf("expected fallback 30 for invalid check interval, got %d", cfg.CheckIntervalS)
	}
	if cfg.AllowPrivateTargets {
		t.Fatalf("expected AllowPrivateTargets default to be false")
	}
}

func TestSecurityEnvParsing(t *testing.T) {
	t.Setenv("STATUSDROP_DEV_MODE", "true")
	t.Setenv("STATUSDROP_HOST", "127.0.0.1")
	t.Setenv("STATUSDROP_ALLOW_PRIVATE_TARGETS", "true")
	t.Setenv("STATUSDROP_TRUSTED_PROXIES", "127.0.0.1, 10.0.0.0/8, ::1, not-an-ip, 2001:db8::/32")

	cfg := Load()
	if !cfg.AllowPrivateTargets {
		t.Fatalf("expected AllowPrivateTargets to be true")
	}
	if len(cfg.TrustedProxies) != 4 {
		t.Fatalf("expected 4 valid trusted proxies (ignoring invalid entry), got %d: %v", len(cfg.TrustedProxies), cfg.TrustedProxies)
	}
}

func TestSessionTTLAndWebhookConfig(t *testing.T) {
	t.Setenv("STATUSDROP_DEV_MODE", "true")
	t.Setenv("STATUSDROP_HOST", "127.0.0.1")
	t.Setenv("STATUSDROP_SESSION_TTL_HOURS", "2")
	t.Setenv("STATUSDROP_WEBHOOK_URL", "https://hooks.example.com/status")
	t.Setenv("STATUSDROP_WEBHOOK_SECRET", "top-secret-hmac")
	t.Setenv("STATUSDROP_WEBHOOK_TIMEOUT_MS", "2500")

	cfg := Load()
	if cfg.SessionTTLHours != 2 {
		t.Fatalf("SessionTTLHours = %d, want 2", cfg.SessionTTLHours)
	}
	if cfg.WebhookURL != "https://hooks.example.com/status" {
		t.Fatalf("WebhookURL = %q", cfg.WebhookURL)
	}
	if cfg.WebhookSecret != "top-secret-hmac" {
		t.Fatalf("WebhookSecret = %q", cfg.WebhookSecret)
	}
	if cfg.WebhookTimeoutMS != 2500 {
		t.Fatalf("WebhookTimeoutMS = %d, want 2500", cfg.WebhookTimeoutMS)
	}

	// Clamping bounds
	t.Setenv("STATUSDROP_SESSION_TTL_HOURS", "0")
	t.Setenv("STATUSDROP_WEBHOOK_TIMEOUT_MS", "100")
	t.Setenv("STATUSDROP_WEBHOOK_URL", "javascript:alert(1)")
	cfgLow := Load()
	if cfgLow.SessionTTLHours != 1 || cfgLow.WebhookTimeoutMS != 5000 || cfgLow.WebhookURL != "" {
		t.Fatalf("unexpected lower bounds clamping: %+v", cfgLow)
	}

	t.Setenv("STATUSDROP_SESSION_TTL_HOURS", "48")
	t.Setenv("STATUSDROP_WEBHOOK_TIMEOUT_MS", "99999")
	cfgHigh := Load()
	if cfgHigh.SessionTTLHours != 24 || cfgHigh.WebhookTimeoutMS != 30000 {
		t.Fatalf("unexpected upper bounds clamping: %+v", cfgHigh)
	}
}

func TestAnOIDCDeploymentMustNameItsAdministrators(t *testing.T) {
	oidc := Config{OIDCIssuerURL: "https://account.example.com/auth/v1", OIDCClientID: "statusdrop", AdminUsers: map[string]bool{}}
	cases := []struct {
		name    string
		mutate  func(*Config)
		refused bool
	}{
		{"neither group nor users", func(*Config) {}, true},
		{"admin group", func(c *Config) { c.AdminGroup = "statusdrop-admins" }, false},
		{"admin users", func(c *Config) { c.AdminUsers = map[string]bool{"jose": true} }, false},
		{"dev mode", func(c *Config) { c.DevMode = true }, false},
		{"no OIDC", func(c *Config) { c.OIDCIssuerURL, c.OIDCClientID = "", "" }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := oidc
			tc.mutate(&c)
			if err := c.adminProblem(); (err != nil) != tc.refused {
				t.Fatalf("adminProblem() = %v, refused want %t", err, tc.refused)
			}
		})
	}
}

func TestIsAdminIsClosedWithoutARule(t *testing.T) {
	c := Config{AdminUsers: map[string]bool{}}
	if c.IsAdmin("anyone", []string{"statusdrop-admins"}) {
		t.Fatal("no admin rule outside dev mode must not grant administration")
	}
	c.DevMode = true
	if !c.IsAdmin("dev-user", nil) {
		t.Fatal("dev mode without a rule administers, for local runs")
	}
	c = Config{AdminGroup: "statusdrop-admins", AdminUsers: map[string]bool{"jose": true}}
	if c.IsAdmin("jose", []string{"other"}) {
		t.Fatal("with an admin group, membership decides, not the user list")
	}
	if !c.IsAdmin("lab", []string{" StatusDrop-Admins "}) {
		t.Fatal("the admin group compares trimmed and case-insensitively")
	}
}

func TestProbesAndWebhookOpenPrivateRangesSeparately(t *testing.T) {
	t.Setenv("STATUSDROP_DEV_MODE", "true")
	t.Setenv("STATUSDROP_HOST", "127.0.0.1")
	if cfg := Load(); cfg.AllowPrivateTargets || cfg.WebhookAllowPrivate {
		t.Fatalf("both must default to false: probes %t, webhook %t", cfg.AllowPrivateTargets, cfg.WebhookAllowPrivate)
	}
	t.Setenv("STATUSDROP_ALLOW_PRIVATE_TARGETS", "true")
	if cfg := Load(); !cfg.AllowPrivateTargets || cfg.WebhookAllowPrivate {
		t.Fatalf("probes on must leave the webhook closed: probes %t, webhook %t", cfg.AllowPrivateTargets, cfg.WebhookAllowPrivate)
	}
	t.Setenv("STATUSDROP_ALLOW_PRIVATE_TARGETS", "false")
	t.Setenv("STATUSDROP_WEBHOOK_ALLOW_PRIVATE", "true")
	if cfg := Load(); cfg.AllowPrivateTargets || !cfg.WebhookAllowPrivate {
		t.Fatalf("webhook on must leave probes closed: probes %t, webhook %t", cfg.AllowPrivateTargets, cfg.WebhookAllowPrivate)
	}
}

func TestDomainAccess(t *testing.T) {
	const id = "c218ef7b-bb0c-416c-8140-8954e8e84a2f"
	for _, tt := range []struct {
		email, grants string
		valid         bool
	}{
		{"", "", true},
		{"sales@example.org", "", true},
		{"sales@example.org", id + "=Status.Example.org", true},
		{"sales@example.org?bcc=someone@example.org", "", false},
		{"sales@example.org,another@example.org", "", false},
		{"", id + "=example.org", false},
		{"", "*=status.example.org", false},
		{"", id + "=status.example.org," + id + "=other.example.org", false},
	} {
		t.Setenv("STATUSDROP_DOMAIN_CONTACT", tt.email)
		t.Setenv("STATUSDROP_DOMAIN_GRANTS", tt.grants)
		var c Config
		if err := c.loadDomainAccess(); (err == nil) != tt.valid {
			t.Fatalf("%+v: %v", tt, err)
		}
		if tt.valid && (c.DomainContact != tt.email || (tt.grants == "" && len(c.DomainGrants) != 0) || (tt.grants != "" && c.DomainGrants[id] != "status.example.org")) {
			t.Fatalf("unexpected settings for %+v", tt)
		}
	}
}
