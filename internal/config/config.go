package config

import (
	"crypto/rand"
	"errors"
	"log"
	"net/mail"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/Ulzuhan/statusdrop/internal/domains"
	"github.com/google/uuid"
)

type Config struct {
	Workspaces          bool
	DomainContact       string
	DomainGrants        map[string]string
	Title               string
	Port                int
	Host                string
	PublicURL           string
	SessionSecret       []byte
	OIDCClientID        string
	OIDCClientSecret    string
	OIDCIssuerURL       string
	OIDCInternalBase    string
	OIDCRedirectURI     string
	EnrollURL           string
	AccountURL          string
	FooterLinks         bool
	DBPath              string
	AdminUsers          map[string]bool
	AdminGroup          string
	RequiredGroup       string
	DevMode             bool
	AllowPrivateTargets bool
	WebhookAllowPrivate bool
	TrustedProxies      []netip.Prefix
	SessionTTLHours     int
	WebhookURL          string
	WebhookSecret       string
	WebhookTimeoutMS    int
	CheckIntervalS      int
	TimeoutMS           int
	FailThreshold       int
	OKThreshold         int
	RetentionDays       int
}

// A quote address only advertises the service. Each technical activation
// needs an explicit workspace and host, even if the listener is running.
func (c *Config) loadDomainAccess() error {
	contact := strings.TrimSpace(os.Getenv("STATUSDROP_DOMAIN_CONTACT"))
	if contact != "" {
		a, err := mail.ParseAddress(contact)
		if err != nil || a.Address != contact || strings.ContainsAny(contact, "?#%&,;<>\\\"") {
			return errors.New("STATUSDROP_DOMAIN_CONTACT requires one plain email address")
		}
	}
	c.DomainContact = contact
	c.DomainGrants = make(map[string]string)
	for _, item := range strings.Split(os.Getenv("STATUSDROP_DOMAIN_GRANTS"), ",") {
		if strings.TrimSpace(item) == "" {
			continue
		}
		id, name, _ := strings.Cut(strings.TrimSpace(item), "=")
		host, err := domains.Normalize(name)
		if uuid.Validate(id) != nil || err != nil || c.DomainGrants[id] != "" {
			return errors.New("STATUSDROP_DOMAIN_GRANTS requires one workspace-uuid=subdomain entry per approved workspace")
		}
		c.DomainGrants[id] = host
	}
	return nil
}

func Load() *Config {
	title := strings.TrimSpace(getEnv("STATUSDROP_TITLE", "StatusDrop"))
	if title == "" {
		title = "StatusDrop"
	}
	cfg := &Config{
		Workspaces:       getEnvAsBool("STATUSDROP_WORKSPACES", false),
		Title:            title,
		Port:             getEnvAsInt("STATUSDROP_PORT", 3468),
		Host:             getEnv("STATUSDROP_HOST", "0.0.0.0"),
		PublicURL:        strings.TrimRight(getEnv("STATUSDROP_PUBLIC_URL", "http://localhost:3468"), "/"),
		OIDCClientID:     getEnv("STATUSDROP_OIDC_CLIENT_ID", ""),
		OIDCClientSecret: getEnv("STATUSDROP_OIDC_CLIENT_SECRET", ""),
		OIDCIssuerURL:    trimDiscoverySuffix(strings.TrimSpace(getEnv("STATUSDROP_OIDC_ISSUER", getEnv("STATUSDROP_OIDC_DISCOVERY_URL", "")))),
		OIDCInternalBase: strings.TrimRight(getEnv("STATUSDROP_OIDC_INTERNAL_BASE", ""), "/"),
		OIDCRedirectURI:  getEnv("STATUSDROP_OIDC_REDIRECT_URI", "http://localhost:3468/auth/callback"),
		EnrollURL:        getEnv("STATUSDROP_ENROLL_URL", ""),
		AccountURL:       getEnv("STATUSDROP_ACCOUNT_URL", ""),
		// KaiCorp Labs deployments set it: app switcher and footer of the family.
		FooterLinks:         strings.TrimSpace(getEnv("KAICORP_FOOTER_LINKS", "")) != "",
		DBPath:              getEnv("STATUSDROP_DB_PATH", "./data/statusdrop.db"),
		AdminGroup:          strings.TrimSpace(getEnv("STATUSDROP_ADMIN_GROUP", "")),
		RequiredGroup:       strings.TrimSpace(getEnv("STATUSDROP_REQUIRED_GROUP", "")),
		DevMode:             getEnvAsBool("STATUSDROP_DEV_MODE", false),
		AllowPrivateTargets: getEnvAsBool("STATUSDROP_ALLOW_PRIVATE_TARGETS", false),
		WebhookAllowPrivate: getEnvAsBool("STATUSDROP_WEBHOOK_ALLOW_PRIVATE", false),
		TrustedProxies:      parseTrustedProxies(getEnv("STATUSDROP_TRUSTED_PROXIES", "")),
		SessionTTLHours:     getEnvAsInt("STATUSDROP_SESSION_TTL_HOURS", 12),
		WebhookURL:          getEnv("STATUSDROP_WEBHOOK_URL", ""),
		WebhookSecret:       os.Getenv("STATUSDROP_WEBHOOK_SECRET"),
		WebhookTimeoutMS:    getEnvAsInt("STATUSDROP_WEBHOOK_TIMEOUT_MS", 5000),
		CheckIntervalS:      getEnvAsInt("STATUSDROP_CHECK_INTERVAL_S", 30),
		TimeoutMS:           getEnvAsInt("STATUSDROP_TIMEOUT_MS", 8000),
		FailThreshold:       getEnvAsInt("STATUSDROP_FAIL_THRESHOLD", 3),
		OKThreshold:         getEnvAsInt("STATUSDROP_OK_THRESHOLD", 2),
		RetentionDays:       getEnvAsInt("STATUSDROP_RETENTION_DAYS", 90),
	}
	if err := cfg.loadDomainAccess(); err != nil {
		log.Fatalf("[FATAL] %v", err)
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		log.Printf("[WARN] STATUSDROP_PORT %d out of valid range [1, 65535]; defaulting to 3468", cfg.Port)
		cfg.Port = 3468
	}
	cfg.AccountURL = validateHTTPURL("STATUSDROP_ACCOUNT_URL", cfg.AccountURL)
	cfg.EnrollURL = validateHTTPURL("STATUSDROP_ENROLL_URL", cfg.EnrollURL)
	cfg.WebhookURL = validateHTTPURL("STATUSDROP_WEBHOOK_URL", cfg.WebhookURL)
	if cfg.SessionTTLHours < 1 {
		cfg.SessionTTLHours = 1
	} else if cfg.SessionTTLHours > 24 {
		cfg.SessionTTLHours = 24
	}
	if cfg.WebhookTimeoutMS < 500 {
		cfg.WebhookTimeoutMS = 5000
	} else if cfg.WebhookTimeoutMS > 30000 {
		cfg.WebhookTimeoutMS = 30000
	}
	if cfg.CheckIntervalS < 10 {
		cfg.CheckIntervalS = 10
	} else if cfg.CheckIntervalS > 3600 {
		cfg.CheckIntervalS = 3600
	}
	if cfg.TimeoutMS < 500 {
		cfg.TimeoutMS = 8000
	} else if cfg.TimeoutMS > 30000 {
		cfg.TimeoutMS = 30000
	}
	if cfg.FailThreshold < 1 {
		cfg.FailThreshold = 3
	}
	if cfg.OKThreshold < 1 {
		cfg.OKThreshold = 2
	}
	if cfg.RetentionDays < 1 {
		cfg.RetentionDays = 90
	}
	cfg.AdminUsers = parseUsers(getEnv("STATUSDROP_ADMIN_USERS", ""))

	secretStr := os.Getenv("STATUSDROP_SESSION_SECRET")
	if secretStr == "" {
		if !cfg.DevMode {
			log.Println("[WARN] STATUSDROP_SESSION_SECRET is not set. Generating an ephemeral 32-byte secret (sessions will reset on restart).")
		}
		cfg.SessionSecret = make([]byte, 32)
		_, _ = rand.Read(cfg.SessionSecret)
	} else if len(secretStr) < 32 {
		if !cfg.DevMode {
			log.Fatalf("[FATAL] STATUSDROP_SESSION_SECRET must be at least 32 bytes in production mode (provided %d bytes). Refusing to start with weak key.", len(secretStr))
		}
		log.Printf("[WARN] STATUSDROP_SESSION_SECRET is short (%d bytes < 32 bytes); zero-padding in dev mode.", len(secretStr))
		padded := make([]byte, 32)
		copy(padded, secretStr)
		cfg.SessionSecret = padded
	} else {
		cfg.SessionSecret = []byte(secretStr)
	}

	cfg.refuseUnsafeDevMode()
	if err := cfg.adminProblem(); err != nil {
		log.Fatalf("[FATAL] %v. Refusing to start.", err)
	}
	return cfg
}

// adminProblem says why this configuration would let every signed-in user
// administer, or nil. With OIDC on, someone must be named: an admin group
// (STATUSDROP_ADMIN_GROUP) or admin users (STATUSDROP_ADMIN_USERS). Dev mode
// is exempt, so a local run never needs a provider group.
func (c *Config) adminProblem() error {
	if c.DevMode || !c.IsOIDCConfigured() || c.AdminGroup != "" || len(c.AdminUsers) > 0 {
		return nil
	}
	return errors.New("OIDC is configured but neither STATUSDROP_ADMIN_GROUP nor STATUSDROP_ADMIN_USERS is set, so every signed-in user would administer")
}

func (c *Config) refuseUnsafeDevMode() {
	if !c.DevMode || c.IsOIDCConfigured() {
		return
	}
	if isLoopbackHost(c.Host) {
		return
	}
	log.Fatalf("[FATAL] STATUSDROP_DEV_MODE is on, OIDC is not configured and the server would listen on %q. Refusing to start.", c.Host)
}

func isLoopbackHost(host string) bool {
	switch strings.ToLower(strings.TrimSpace(host)) {
	case "127.0.0.1", "localhost", "::1", "[::1]":
		return true
	}
	return false
}

func trimDiscoverySuffix(raw string) string {
	const suffix = ".well-known/openid-configuration"
	trimmed := strings.TrimSuffix(strings.TrimSpace(raw), "/")
	if strings.HasSuffix(trimmed, suffix) {
		return strings.TrimRight(strings.TrimSuffix(trimmed, suffix), "/")
	}
	return trimmed
}

func parseTrustedProxies(raw string) []netip.Prefix {
	var prefixes []netip.Prefix
	for _, entry := range strings.Split(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if p, err := netip.ParsePrefix(entry); err == nil {
			prefixes = append(prefixes, netip.PrefixFrom(p.Addr().Unmap(), p.Bits()))
			continue
		}
		if addr, err := netip.ParseAddr(entry); err == nil {
			addr = addr.Unmap()
			prefixes = append(prefixes, netip.PrefixFrom(addr, addr.BitLen()))
			continue
		}
		log.Printf("[WARN] ignoring invalid STATUSDROP_TRUSTED_PROXIES entry %q", entry)
	}
	return prefixes
}

func (c *Config) IsOIDCConfigured() bool {
	return c.OIDCIssuerURL != "" && c.OIDCClientID != ""
}

// IsAdmin applies the admin group when there is one, otherwise the admin
// users. With neither, only dev mode administers: Load refuses that
// configuration with OIDC on, and this keeps the rule closed if it is reached.
func (c *Config) IsAdmin(username string, groups []string) bool {
	if c.AdminGroup != "" {
		for _, g := range groups {
			if strings.EqualFold(strings.TrimSpace(g), c.AdminGroup) {
				return true
			}
		}
		return false
	}
	if len(c.AdminUsers) == 0 {
		return c.DevMode
	}
	return c.AdminUsers[username]
}

func parseUsers(s string) map[string]bool {
	m := make(map[string]bool)
	for _, u := range strings.Split(s, ",") {
		if u = strings.TrimSpace(u); u != "" {
			m[u] = true
		}
	}
	return m
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func validateHTTPURL(key, raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil || (strings.ToLower(u.Scheme) != "http" && strings.ToLower(u.Scheme) != "https") || u.Host == "" {
		log.Printf("[WARN] %s has invalid scheme or URL %q; must be http:// or https://", key, raw)
		return ""
	}
	return trimmed
}

func getEnvAsInt(key string, fallback int) int {
	if s := os.Getenv(key); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil {
			log.Printf("[WARN] %s=%q is not a valid integer; using default %d", key, s, fallback)
			return fallback
		}
		return v
	}
	return fallback
}

func getEnvAsBool(key string, fallback bool) bool {
	if s := os.Getenv(key); s != "" {
		v, err := strconv.ParseBool(s)
		if err != nil {
			log.Printf("[WARN] %s=%q is not a valid boolean; using default %t", key, s, fallback)
			return fallback
		}
		return v
	}
	return fallback
}
