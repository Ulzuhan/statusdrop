package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpointFromEnv(t *testing.T) {
	t.Setenv("STATUSDROP_PORT", "")
	if got := healthEndpointFromEnv(); got != "http://127.0.0.1:3468/healthz" {
		t.Fatalf("default health URL = %q", got)
	}
	t.Setenv("STATUSDROP_PORT", "8085")
	if got := healthEndpointFromEnv(); got != "http://127.0.0.1:8085/healthz" {
		t.Fatalf("custom health URL = %q", got)
	}
}

func TestCheckHealth(t *testing.T) {
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer okSrv.Close()
	if err := checkHealth(okSrv.URL); err != nil {
		t.Fatalf("expected nil error on 200 OK, got %v", err)
	}

	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer badSrv.Close()
	if err := checkHealth(badSrv.URL); err == nil {
		t.Fatalf("expected error on 503")
	}
}
