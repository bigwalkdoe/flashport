package tunnel

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bigwalkdoe/flashport-mcp/internal/proxy"
)

func stubManager(url string, startErr error) *Manager {
	m := NewManager()
	m.start = func(ctx context.Context, tid string, opts StartOptions, ins *proxy.Inspector) (string, error) {
		return url, startErr
	}
	return m
}

func TestStartTunnelDefaults(t *testing.T) {
	m := stubManager("http://example.test", nil)
	tr, err := m.StartTunnel(context.Background(), StartOptions{Port: 3000})
	if err != nil {
		t.Fatalf("StartTunnel: %v", err)
	}
	defer func() { _ = m.KillTunnel(tr.ID) }()

	if tr.Mode != ModePublic {
		t.Errorf("mode = %q, want %q", tr.Mode, ModePublic)
	}
	if tr.URL != "http://example.test" {
		t.Errorf("url = %q", tr.URL)
	}
	if tr.MaxRequests != 0 {
		t.Errorf("max_requests = %d, want 0", tr.MaxRequests)
	}
	ttl := time.Until(tr.ExpiresAt)
	if ttl < 14*time.Minute || ttl > 15*time.Minute {
		t.Errorf("ttl = %v, want ~15m", ttl)
	}
	if got := len(m.List()); got != 1 {
		t.Errorf("List() = %d tunnels, want 1", got)
	}
}

func TestStartTunnelClampsTTL(t *testing.T) {
	tests := []struct {
		name   string
		ttlMin int
		want   time.Duration
	}{
		{"zero defaults to 15", 0, 15 * time.Minute},
		{"negative defaults to 15", -5, 15 * time.Minute},
		{"above max clamps to 60", 999, 60 * time.Minute},
		{"in range preserved", 5, 5 * time.Minute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := stubManager("http://example.test", nil)
			tr, err := m.StartTunnel(context.Background(), StartOptions{Port: 3000, TTLMins: tt.ttlMin})
			if err != nil {
				t.Fatalf("StartTunnel: %v", err)
			}
			defer func() { _ = m.KillTunnel(tr.ID) }()

			got := time.Until(tr.ExpiresAt)
			if got < tt.want-time.Minute || got > tt.want {
				t.Errorf("ttl = %v, want ~%v", got, tt.want)
			}
		})
	}
}

func TestStartTunnelValidation(t *testing.T) {
	m := stubManager("http://example.test", nil)
	for _, port := range []int{0, -1, 65536} {
		if _, err := m.StartTunnel(context.Background(), StartOptions{Port: port}); err == nil {
			t.Errorf("port %d: expected error", port)
		}
	}

	// Unknown modes are rejected by the real backend dispatcher before any
	// network work happens.
	realMgr := NewManager()
	if _, err := realMgr.StartTunnel(context.Background(), StartOptions{Port: 3000, Mode: "bogus"}); err == nil {
		t.Error("unknown mode: expected error")
	}
}

func TestStartTunnelBackendError(t *testing.T) {
	m := stubManager("", errors.New("boom"))
	if _, err := m.StartTunnel(context.Background(), StartOptions{Port: 3000}); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err = %v, want boom", err)
	}
	if got := len(m.List()); got != 0 {
		t.Errorf("List() = %d tunnels, want 0", got)
	}
}

func TestStartTunnelMaxRequestsKillsTunnel(t *testing.T) {
	m := stubManager("http://example.test", nil)
	tr, err := m.StartTunnel(context.Background(), StartOptions{Port: 3000, MaxRequests: 2})
	if err != nil {
		t.Fatalf("StartTunnel: %v", err)
	}
	ins := tr.GetInspector()
	if ins.OnRequest == nil {
		t.Fatal("OnRequest hook not installed")
	}

	ins.OnRequest()
	if m.Get(tr.ID) == nil {
		t.Fatal("tunnel killed after 1 of 2 requests")
	}
	ins.OnRequest()
	if m.Get(tr.ID) != nil {
		t.Fatal("tunnel still alive after reaching max_requests")
	}
}

func TestStartTunnelCleansUpWhenContextCanceled(t *testing.T) {
	m := stubManager("http://example.test", nil)
	ctx, cancel := context.WithCancel(context.Background())
	tr, err := m.StartTunnel(ctx, StartOptions{Port: 3000})
	if err != nil {
		t.Fatalf("StartTunnel: %v", err)
	}
	cancel()

	deadline := time.Now().Add(2 * time.Second)
	for m.Get(tr.ID) != nil && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if m.Get(tr.ID) != nil {
		t.Fatal("tunnel was not cleaned up after context cancellation")
	}
}

func TestKillTunnel(t *testing.T) {
	m := NewManager()
	var canceled int
	ins := proxy.NewInspector(3000)
	ins.Ring.Add(&proxy.CapturedRequest{RequestID: "req_1"})

	m.tunnels["fp_a"] = &Tunnel{ID: "fp_a", inspector: ins, cancel: func() { canceled++ }}
	m.tunnels["fp_b"] = &Tunnel{ID: "fp_b", cancel: func() { canceled++ }}

	if err := m.KillTunnel("fp_a"); err != nil {
		t.Fatalf("KillTunnel(fp_a): %v", err)
	}
	if canceled != 1 {
		t.Errorf("cancel calls = %d, want 1", canceled)
	}
	if m.Get("fp_a") != nil {
		t.Error("fp_a still registered")
	}
	if ins.Ring.Get("req_1") != nil {
		t.Error("ring buffer was not cleared")
	}
	if err := m.KillTunnel("fp_a"); err == nil {
		t.Error("killing an unknown tunnel: expected error")
	}

	if err := m.KillTunnel("all"); err != nil {
		t.Fatalf("KillTunnel(all): %v", err)
	}
	if canceled != 2 {
		t.Errorf("cancel calls = %d, want 2", canceled)
	}
	if got := len(m.List()); got != 0 {
		t.Errorf("List() = %d tunnels, want 0", got)
	}
}

// TestTunnelEndToEndCaptureInspectReplayAndKill exercises the full
// tunnel lifecycle through the real Manager -> Inspector -> Ring -> Replay
// wiring: start tunnel against a live backend, capture a token-authenticated
// request, inspect it from the ring, replay it, and finally exercise the
// max_requests auto-kill path.
func TestTunnelEndToEndCaptureInspectReplayAndKill(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("hello-from-backend"))
	}))
	defer backend.Close()

	m := NewManager()
	m.start = func(ctx context.Context, tid string, opts StartOptions, ins *proxy.Inspector) (string, error) {
		ins.TargetBase = backend.URL
		return backend.URL, nil
	}
	tr, err := m.StartTunnel(context.Background(), StartOptions{Port: 3000, MaxRequests: 2, AuthToken: "s3cret"})
	if err != nil {
		t.Fatalf("StartTunnel: %v", err)
	}
	defer func() { _ = m.KillTunnel(tr.ID) }()

	ins := tr.GetInspector()
	if ins.TargetBase != backend.URL {
		t.Fatalf("inspector target = %q, want %q", ins.TargetBase, backend.URL)
	}
	if ins.AuthToken != "s3cret" {
		t.Fatalf("inspector auth token = %q, want %q", ins.AuthToken, "s3cret")
	}

	// Capture request 1 through the inspector (token-authenticated). The
	// inspector's OnRequest hook fires automatically inside ServeHTTP; with
	// max_requests=2 the tunnel must stay alive after the first request.
	rec := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "http://backend.local/anything?foo=bar", nil)
	r.URL.RawQuery = "token=s3cret"
	ins.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("capture: code = %d, want %d (auth passed, backend reached)", rec.Code, http.StatusOK)
	}
	if body := rec.Body.String(); body != "hello-from-backend" {
		t.Fatalf("capture: body = %q, want %q", body, "hello-from-backend")
	}

	// Inspect: the captured request should be in the ring.
	entries := ins.Ring.List(10, false)
	if len(entries) != 1 {
		t.Fatalf("ring entries = %d, want 1", len(entries))
	}
	cap := entries[0]
	if cap.ResponseStatus != http.StatusOK {
		t.Fatalf("captured response status = %d, want %d", cap.ResponseStatus, http.StatusOK)
	}

	// Replay the captured request back to the backend.
	status, hdrs, body, _, err := ins.Replay(cap, "")
	if err != nil {
		t.Fatalf("Replay: %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("replay: status = %d, want %d", status, http.StatusOK)
	}
	if body != "hello-from-backend" {
		t.Fatalf("replay: body = %q, want %q", body, "hello-from-backend")
	}
	if len(hdrs) == 0 {
		t.Fatal("replay: expected response headers to be returned")
	}

	// Tunnel should still be alive: one captured request consumed one of
	// max_requests=2 (the hook fired from inside ServeHTTP).
	if m.Get(tr.ID) == nil {
		t.Fatal("tunnel should still be alive after 1 of 2 requests")
	}

	// Capture request 2 -> hits max_requests -> auto-kill.
	rec2 := httptest.NewRecorder()
	r2 := httptest.NewRequest("GET", "http://backend.local/second", nil)
	r2.URL.RawQuery = "token=s3cret"
	ins.ServeHTTP(rec2, r2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("capture2: code = %d, want %d", rec2.Code, http.StatusOK)
	}
	if m.Get(tr.ID) != nil {
		t.Fatal("tunnel should have been killed after reaching max_requests")
	}
	if got := len(m.List()); got != 0 {
		t.Errorf("List() = %d tunnels after kill, want 0", got)
	}
}
