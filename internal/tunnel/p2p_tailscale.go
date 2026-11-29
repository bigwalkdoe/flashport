package tunnel

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/bigwalkdoe/flashport-mcp/internal/proxy"
	"tailscale.com/tsnet"
)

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

	ln, err := srv.Listen("tcp", ":443")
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

	// URL is https://<hostname> (tailnet domain)
	urlStr := fmt.Sprintf("https://%s", hn)
	return urlStr, nil
}
