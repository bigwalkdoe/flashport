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

	// Correct token -> passes auth, reaches backend, and is captured.
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("hello-from-backend"))
	}))
	defer backend.Close()

	insAuth := &Inspector{
		TargetBase: backend.URL,
		Ring:       NewRingBuffer(MaxRingEntries),
		AuthToken:  "s3cret",
	}
	rec = httptest.NewRecorder()
	r = httptest.NewRequest("GET", "http://backend.local/anything?foo=bar", nil)
	r.URL.RawQuery = "token=s3cret"
	insAuth.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, want 200 (auth passed, backend reached)", rec.Code)
	}
	if body := rec.Body.String(); body != "hello-from-backend" {
		t.Fatalf("body = %q, want hello-from-backend", body)
	}
	if entries := insAuth.Ring.List(10, false); len(entries) != 1 {
		t.Fatalf("captured entries = %d, want 1", len(entries))
	}
}
