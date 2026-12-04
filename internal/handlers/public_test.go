package handlers

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/config"
	"github.com/Ulzuhan/statusdrop/internal/database"
)

func TestBadgeFor(t *testing.T) {
	tests := []struct {
		up, down  int
		wantLabel string
		wantColor string
	}{
		{0, 0, "unknown", "#9f9f9f"},
		{1000, 0, "100.0%", "#4c1"},    // >= 99.9
		{995, 5, "99.5%", "#97ca00"},   // >= 99.0
		{960, 40, "96.0%", "#dfb317"},  // >= 95.0
		{800, 200, "80.0%", "#e05d44"}, // default
	}

	for _, tt := range tests {
		label, color := badgeFor(tt.up, tt.down)
		if label != tt.wantLabel || color != tt.wantColor {
			t.Fatalf("badgeFor(%d, %d) = (%s, %s), want (%s, %s)",
				tt.up, tt.down, label, color, tt.wantLabel, tt.wantColor)
		}
	}
}

func TestIsAllowedURL(t *testing.T) {
	if isAllowedURL("") {
		t.Fatalf("expected empty string to be disallowed")
	}
	if isAllowedURL("   ") {
		t.Fatalf("expected whitespace to be disallowed")
	}
	if isAllowedURL("javascript:alert(1)") {
		t.Fatalf("expected javascript: scheme to be disallowed")
	}
	if isAllowedURL("data:text/html;base64,PHNjcmlwdD4=") {
		t.Fatalf("expected data: scheme to be disallowed")
	}
	if isAllowedURL("http://") {
		t.Fatalf("expected hostless http:// to be disallowed")
	}
	if isAllowedURL("ftp://files.example.com") {
		t.Fatalf("expected ftp:// to be disallowed")
	}
	if !isAllowedURL("http://example.com") {
		t.Fatalf("expected http://example.com to be allowed")
	}
	if !isAllowedURL("https://example.com/path?arg=1") {
		t.Fatalf("expected https:// to be allowed")
	}
}

func TestAuthMeUnauthorized(t *testing.T) {
	cfg := config.Load()
	cfg.DevMode = false
	cfg.DBPath = filepath.Join(t.TempDir(), "auth_me.db")
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("Open db: %v", err)
	}
	defer db.Close()

	r := NewRouter(cfg, db, auth.NewAuthService(cfg, db))
	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /auth/me without session = %d, want 401", rec.Code)
	}
}

func TestLogoutWithInvalidCookie(t *testing.T) {
	cfg := config.Load()
	cfg.DevMode = false
	cfg.DBPath = filepath.Join(t.TempDir(), "logout_err.db")
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("Open db: %v", err)
	}
	defer db.Close()

	r := NewRouter(cfg, db, auth.NewAuthService(cfg, db))
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: "statusdrop_session", Value: "invalid-cookie-data"})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("POST /auth/logout = %d, want 303", rec.Code)
	}
}

func TestRequireAdminHTMLRedirect(t *testing.T) {
	cfg := config.Load()
	cfg.DevMode = false
	cfg.DBPath = filepath.Join(t.TempDir(), "admin_html.db")
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("Open db: %v", err)
	}
	defer db.Close()

	r := NewRouter(cfg, db, auth.NewAuthService(cfg, db))
	req := httptest.NewRequest(http.MethodGet, "/admin/monitors", nil)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("unauthenticated HTML request = %d, want 303 SeeOther to login", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/auth/login" {
		t.Fatalf("expected redirect to /auth/login, got %q", loc)
	}
}
