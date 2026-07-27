package app

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/lemadane/carinderia.pos/internal/config"
)

func TestHTTPHandlersAndPWA(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "carinderia-app-test-*")
	if err != nil {
		t.Fatalf("create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	cfg := &config.Config{
		Env:      "development",
		Addr:     ":8080",
		DataDir:  tempDir,
		BaseURL:  "http://localhost:8080",
		LogLevel: "debug",
	}

	logger := slogNew()
	app, err := Initialize(cfg, logger)
	if err != nil {
		t.Fatalf("app initialize failed: %v", err)
	}
	defer app.Close()

	// 1. Test Public Landing Page (GET /)
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET / expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Carinderia POS") {
		t.Error("landing page does not contain logo brand name")
	}

	// 2. Test PWA manifest
	w = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/manifest.webmanifest", nil)
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /manifest.webmanifest expected 200, got %d", w.Code)
	}
	ct := w.Header().Get("Content-Type")
	if !strings.Contains(ct, "application/manifest+json") {
		t.Errorf("manifest content-type expected application/manifest+json, got %q", ct)
	}

	// 3. Test Service Worker
	w = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/sw.js", nil)
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /sw.js expected 200, got %d", w.Code)
	}
	ct = w.Header().Get("Content-Type")
	if !strings.Contains(ct, "application/javascript") {
		t.Errorf("sw.js content-type expected application/javascript, got %q", ct)
	}

	// 4. Test Offline page
	w = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/offline", nil)
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /offline expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "offline") {
		t.Error("offline page does not contain offline warning")
	}

	// 5. Test Register Tenant POST
	w = httptest.NewRecorder()
	form := url.Values{}
	form.Add("business_name", "Test Diner")
	form.Add("slug", "test-diner")
	form.Add("address", "123 Street")
	form.Add("contact_number", "12345")
	req = httptest.NewRequest("POST", "/tenants/register", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusSeeOther {
		t.Errorf("POST /tenants/register expected 303 redirect, got %d", w.Code)
	}
	loc := w.Header().Get("Location")
	if loc != "/app/test-diner/dashboard" {
		t.Errorf("expected redirect to dashboard, got %q", loc)
	}

	// 6. Test App Dashboard (Resolved slug context)
	w = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/app/test-diner/dashboard", nil)
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET /app/test-diner/dashboard expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Test Diner") {
		t.Error("dashboard does not display business name")
	}

	// 7. Test Missing Tenant resolution
	w = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/app/missing-slug/dashboard", nil)
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404 for missing tenant, got %d", w.Code)
	}

	// 8. Test Product List HTMX Swap
	w = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/app/test-diner/products", nil)
	req.Header.Set("HX-Request", "true")
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("HTMX GET /products expected 200, got %d", w.Code)
	}
	// HTMX request should render rows fragment only, meaning NO <html> layout tags!
	bodyStr := w.Body.String()
	if strings.Contains(bodyStr, "<html") {
		t.Error("HTMX response should not render the full page HTML layout")
	}

	// 9. Test Custom 404 page
	w = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/some-random-unknown-page", nil)
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "404 - Page Not Found") {
		t.Error("response does not contain custom 404 message")
	}

	// 10. Test Custom 405 Method Not Allowed
	w = httptest.NewRecorder()
	req = httptest.NewRequest("POST", "/offline", nil) // /offline only allows GET
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "405 - Method Not Allowed") {
		t.Error("response does not contain custom 405 message")
	}
}

func slogNew() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
}
