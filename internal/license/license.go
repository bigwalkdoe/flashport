// Package license provides optional enforcement for paid builds.
//
// Enforcement is opt-in: set DEVTOOLS_ENFORCE=1 to require a valid key from
// DEVTOOLS_LICENSE_KEY against LICENSE_SERVER before the MCP server starts.
package license

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type response struct {
	Valid bool `json:"valid"`
}

type request struct {
	Key     string `json:"key"`
	Product string `json:"product"`
}

func validateServer(server string) (*url.URL, error) {
	u, err := url.Parse(server)
	if err != nil {
		return nil, fmt.Errorf("invalid LICENSE_SERVER URL: %w", err)
	}
	host := u.Hostname()
	isLocal := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if u.Scheme != "https" && !isLocal {
		return nil, fmt.Errorf("LICENSE_SERVER must use https (got scheme %q)", u.Scheme)
	}
	return u, nil
}

// Check returns nil when enforcement is disabled or the key validates.
func Check() error {
	if os.Getenv("DEVTOOLS_ENFORCE") != "1" {
		return nil
	}
	key := os.Getenv("DEVTOOLS_LICENSE_KEY")
	if key == "" {
		return fmt.Errorf("DEVTOOLS_ENFORCE=1 but DEVTOOLS_LICENSE_KEY is not set")
	}
	server := os.Getenv("LICENSE_SERVER")
	if server == "" {
		server = "https://arcvanti-devtools.fly.dev"
	}
	base, err := validateServer(strings.TrimRight(server, "/"))
	if err != nil {
		return err
	}
	endpoint := strings.TrimRight(base.String(), "/") + "/license/validate"

	payload, err := json.Marshal(request{Key: key, Product: "flashport"})
	if err != nil {
		return fmt.Errorf("marshal license request: %w", err)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build license request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("license server unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("license validation failed with HTTP status %d", resp.StatusCode)
	}
	var r response
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return fmt.Errorf("invalid license server response: %w", err)
	}
	if !r.Valid {
		return fmt.Errorf("invalid or expired license key")
	}
	return nil
}
