package license

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidateServerRejectsNonHTTPS(t *testing.T) {
	if _, err := validateServer("http://example.com"); err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateServerAllowsLocalhostHTTP(t *testing.T) {
	if _, err := validateServer("http://localhost:8080"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCheckPostsKeyInBody(t *testing.T) {
	var got request
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		defer r.Body.Close()
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode: %v", err)
		}
		_ = json.NewEncoder(w).Encode(response{Valid: true})
	}))
	defer srv.Close()

	t.Setenv("DEVTOOLS_ENFORCE", "1")
	t.Setenv("DEVTOOLS_LICENSE_KEY", "test-key-123")
	t.Setenv("LICENSE_SERVER", srv.URL)

	if err := Check(); err != nil {
		t.Fatalf("Check() error: %v", err)
	}
	if path != "/license/validate" {
		t.Fatalf("path=%q", path)
	}
	if got.Key != "test-key-123" || got.Product != "flashport" {
		t.Fatalf("got=%+v", got)
	}
}
