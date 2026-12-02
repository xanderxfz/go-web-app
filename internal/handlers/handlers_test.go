package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	assets "go-web-app"
)

func TestTemplatesParsed(t *testing.T) {
	if tmpl == nil {
		t.Fatal("embedded templates were not parsed")
	}
}

func TestIndexRenders(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	Index(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("expected text/html content type, got %q", ct)
	}
	if body := rec.Body.String(); !strings.Contains(body, "DEADDOG") {
		t.Fatal("expected index page to contain DEADDOG")
	}
}

func TestAboutRenders(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/about", nil)
	About(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "About") {
		t.Fatal("expected about page to contain About")
	}
}

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	Health(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if body := strings.TrimSpace(rec.Body.String()); body != `{"status":"ok"}` {
		t.Fatalf("unexpected health body: %q", body)
	}
}

func TestEmbeddedStaticFiles(t *testing.T) {
	// input.css is committed to the repo, so it must be embedded.
	if _, err := assets.Static.Open("static/css/input.css"); err != nil {
		t.Fatalf("expected static/css/input.css to be embedded: %v", err)
	}
}
