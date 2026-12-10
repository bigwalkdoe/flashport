// Package license provides optional enforcement for paid builds.
//
// Enforcement is opt-in: set DEVTOOLS_ENFORCE=1 to require a valid key from
// DEVTOOLS_LICENSE_KEY against LICENSE_SERVER before the MCP server starts.
package license

import (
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
		server = "https://licenses.example.com"
	}
	u := strings.TrimRight(server, "/") + "/license/validate?key=" + url.QueryEscape(key) + "&product=flashport"
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(u)
	if err != nil {
		return fmt.Errorf("license server unreachable: %w", err)
	}
	defer resp.Body.Close()
	var r response
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return fmt.Errorf("invalid license server response: %w", err)
	}
	if !r.Valid {
		return fmt.Errorf("invalid or expired license key")
	}
	return nil
}
