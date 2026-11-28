package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestShortenAndRedirect(t *testing.T) {
	h := NewStore().Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/shorten", strings.NewReader(`{"url":"https://example.com/a"}`)))
	var out map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || len(out["code"]) != 6 {
		t.Fatalf("bad response: %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/"+out["code"], nil))
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://example.com/a" {
		t.Fatalf("redirect failed: %d %s", rec.Code, rec.Header().Get("Location"))
	}
}

func TestRejectsBadURL(t *testing.T) {
	rec := httptest.NewRecorder()
	NewStore().Handler().ServeHTTP(rec, httptest.NewRequest("POST", "/shorten", strings.NewReader(`{"url":"ftp://x"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUnknownCode(t *testing.T) {
	rec := httptest.NewRecorder()
	NewStore().Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/nope", nil))
	if rec.Code != 404 {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}
