package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEnvOrDefault(t *testing.T) {
	t.Setenv("HTTP_PORT", "")
	if got := envOrDefault("HTTP_PORT", defaultHTTPPort); got != defaultHTTPPort {
		t.Fatalf("expected default port %q, got %q", defaultHTTPPort, got)
	}

	t.Setenv("HTTP_PORT", "9000")
	if got := envOrDefault("HTTP_PORT", defaultHTTPPort); got != "9000" {
		t.Fatalf("expected env port 9000, got %q", got)
	}
}

func TestVersionFromEnv(t *testing.T) {
	t.Setenv("GIT_SHA", "")
	if got := versionFromEnv(); got != "dev" {
		t.Fatalf("expected default version dev, got %q", got)
	}

	t.Setenv("GIT_SHA", "abc123")
	if got := versionFromEnv(); got != "abc123" {
		t.Fatalf("expected version abc123, got %q", got)
	}
}

func TestNewMuxHealthAndVersion(t *testing.T) {
	mux := newMux(func() string { return "sha-test" })

	healthReq := httptest.NewRequest(http.MethodGet, "/health", nil)
	healthRec := httptest.NewRecorder()
	mux.ServeHTTP(healthRec, healthReq)
	if healthRec.Code != http.StatusOK {
		t.Fatalf("expected /health status 200, got %d", healthRec.Code)
	}
	if body := healthRec.Body.String(); body != "ok" {
		t.Fatalf("expected /health body ok, got %q", body)
	}

	versionReq := httptest.NewRequest(http.MethodGet, "/version", nil)
	versionRec := httptest.NewRecorder()
	mux.ServeHTTP(versionRec, versionReq)
	if versionRec.Code != http.StatusOK {
		t.Fatalf("expected /version status 200, got %d", versionRec.Code)
	}
	if body := versionRec.Body.String(); body != "sha-test" {
		t.Fatalf("expected /version body sha-test, got %q", body)
	}
}

func TestRunUsesConfiguredPortAndReturnsNil(t *testing.T) {
	t.Setenv("HTTP_PORT", "8088")
	t.Setenv("GIT_SHA", "run-sha")

	called := false
	var gotAddr string
	err := run(func(addr string, handler http.Handler) error {
		called = true
		gotAddr = addr

		req := httptest.NewRequest(http.MethodGet, "/version", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Body.String() != "run-sha" {
			t.Fatalf("expected /version to return run-sha, got status=%d body=%q", rec.Code, rec.Body.String())
		}
		return nil
	})

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !called {
		t.Fatal("expected listenAndServe to be called")
	}
	if gotAddr != ":8088" {
		t.Fatalf("expected addr :8088, got %q", gotAddr)
	}
}

func TestRunReturnsListenError(t *testing.T) {
	wantErr := errors.New("listen failed")
	err := run(func(string, http.Handler) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected %v, got %v", wantErr, err)
	}
}
