package tunnel

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/bigwalkdoe/flashport-mcp/internal/proxy"
	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tsnet"
)

// tsnetStartTimeout bounds how long we wait for the ephemeral node to
// authenticate before giving up, so a bad auth key fails fast.
const tsnetStartTimeout = 60 * time.Second

func startP2PTunnel(ctx context.Context, tid string, port int, ins *proxy.Inspector) (string, error) {
	authKey := os.Getenv("TS_AUTHKEY")
	if authKey == "" {
		authKey = os.Getenv("FLASHPORT_TS_KEY")
	}
	if authKey == "" {
		return "", fmt.Errorf("missing TS_AUTHKEY or FLASHPORT_TS_KEY for p2p mode")
	}
	hn := fmt.Sprintf("flashport-%d-%s", port, tid)
	if len(hn) > 63 {
		hn = hn[:63]
	}
	srv := &tsnet.Server{
		Hostname:  hn,
		AuthKey:   authKey,
		Ephemeral: true,
	}
	// cleanup on ctx done
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()

	// Wait until the node is authenticated so we can report its real
	// tailnet address instead of a hostname that may not resolve yet.
	upCtx, cancel := context.WithTimeout(ctx, tsnetStartTimeout)
	defer cancel()
	st, err := srv.Up(upCtx)
	if err != nil {
		_ = srv.Close()
		return "", fmt.Errorf("tsnet startup failed: %w", err)
	}
	urlStr, err := tailnetURL(st)
	if err != nil {
		_ = srv.Close()
		return "", err
	}

	// Serve plain HTTP: traffic inside the tailnet is already encrypted by
	// WireGuard, so requiring tailnet HTTPS certificates would add setup
	// friction without protecting the wire.
	ln, err := srv.Listen("tcp", ":80")
	if err != nil {
		_ = srv.Close()
		return "", fmt.Errorf("tsnet listen failed: %w", err)
	}
	go func() {
		hs := &http.Server{
			Handler:           ins,
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      60 * time.Second,
			IdleTimeout:       60 * time.Second,
		}
		_ = hs.Serve(ln)
	}()

	return urlStr, nil
}

// tailnetURL builds the URL peers should use to reach the tsnet node.
// Prefers the node's MagicDNS FQDN and falls back to its tailnet IP.
func tailnetURL(st *ipnstate.Status) (string, error) {
	if st == nil || st.Self == nil {
		return "", fmt.Errorf("tailscale status unavailable")
	}
	if dns := strings.TrimSuffix(st.Self.DNSName, "."); dns != "" {
		return "http://" + dns, nil
	}
	if len(st.Self.TailscaleIPs) > 0 {
		return "http://" + st.Self.TailscaleIPs[0].String(), nil
	}
	return "", fmt.Errorf("tailscale node has no DNS name or IP address yet")
}
