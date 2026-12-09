package auth

import (
	"net/url"
	"testing"
)

func TestReplaceOriginStandard(t *testing.T) {
	got, err := replaceOrigin("https://auth.internal:8443/auth/realms/master", "https://sso.example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "https://sso.example.com/auth/realms/master"
	if got != want {
		t.Fatalf("replaceOrigin = %q, want %q", got, want)
	}
}

func TestReplaceOriginIPv6WithPort(t *testing.T) {
	got, err := replaceOrigin("https://auth.internal/auth/token", "https://[fd00::1]:8443")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "https://[fd00::1]:8443/auth/token"
	if got != want {
		t.Fatalf("replaceOrigin IPv6 with port = %q, want %q", got, want)
	}
	// Verify result is a valid parseable URL with intact IPv6 brackets
	u, err := url.Parse(got)
	if err != nil {
		t.Fatalf("result URL failed to parse: %v", err)
	}
	if u.Hostname() != "fd00::1" || u.Port() != "8443" {
		t.Fatalf("parsed host mismatch: hostname=%q port=%q", u.Hostname(), u.Port())
	}
}

func TestReplaceOriginIPv6WithoutPort(t *testing.T) {
	got, err := replaceOrigin("https://auth.internal/auth/token", "https://[::1]")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "https://[::1]/auth/token"
	if got != want {
		t.Fatalf("replaceOrigin IPv6 without port = %q, want %q", got, want)
	}
}

func TestIsValidIssuer(t *testing.T) {
	public := "https://sso.example.com"
	internal := "http://auth.internal:8080"
	if !isValidIssuer(public, public, internal) {
		t.Fatalf("isValidIssuer should accept public issuer")
	}
	if !isValidIssuer("http://auth.internal:8080/", public, internal) {
		t.Fatalf("isValidIssuer should accept internal base with trailing slash")
	}
	if isValidIssuer("https://attacker.com", public, internal) {
		t.Fatalf("isValidIssuer should reject untrusted issuer")
	}
}
