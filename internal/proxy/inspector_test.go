package proxy

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServeHTTPAuthTokenRequired(t *testing.T) {
	ins := &Inspector{
		TargetBase: "http://127.0.0.1:1",
		Ring:       NewRingBuffer(MaxRingEntries),
		AuthToken:  "s3cret",
	}

	// No token -> 401.
	rec := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "http://example.com/internal?foo=bar", nil)
	r.URL.RawQuery = "foo=bar"
	ins.ServeHTTP(rec, r)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("code = %d, want %d (unauthorized)", rec.Code, http.StatusUnauthorized)
	}

	// Wrong token -> 401.
	rec = httptest.NewRecorder()
	r = httptest.NewRequest("GET", "http://example.com/internal?token=wrong", nil)
	r.URL.RawQuery = "token=wrong"
	ins.ServeHTTP(rec, r)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("code = %d, want %d (unauthorized)", rec.Code, http.StatusUnauthorized)
	}

	// Correct token -> passes auth (proxy will fail to reach a backend on
	// 127.0.0.1:1, which is fine for this test; we only care about auth).
	rec = httptest.NewRecorder()
	r = httptest.NewRequest("GET", "http://example.com/internal?token=s3cret", nil)
	r.URL.RawQuery = "token=s3cret"
	ins.ServeHTTP(rec, r)
	if rec.Code == http.StatusUnauthorized {
		t.Fatalf("code = %d, want auth to pass with correct token", rec.Code)
	}
}
