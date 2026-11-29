package tunnel

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/bigwalkdoe/flashport-mcp/internal/proxy"
)

type Mode string

const (
	ModePublic Mode = "public"
	ModeP2P    Mode = "p2p"
)

type Tunnel struct {
	ID          string    `json:"tunnel_id"`
	Port        int       `json:"port"`
	Mode        Mode      `json:"mode"`
	URL         string    `json:"url"`
	ExpiresAt   time.Time `json:"expires_at"`
	MaxRequests int       `json:"max_requests,omitempty"`
	reqCount    int

	inspector *proxy.Inspector
	cancel    context.CancelFunc
}

func (t *Tunnel) GetInspector() *proxy.Inspector {
	return t.inspector
}

type Manager struct {
	mu      sync.Mutex
	tunnels map[string]*Tunnel
	start   func(ctx context.Context, tid string, opts StartOptions, ins *proxy.Inspector) (string, error)
}

func NewManager() *Manager {
	return &Manager{tunnels: make(map[string]*Tunnel), start: startBackend}
}

func startBackend(ctx context.Context, tid string, opts StartOptions, ins *proxy.Inspector) (string, error) {
	switch opts.Mode {
	case ModePublic:
		return startPublicTunnel(ctx, opts.Port, ins)
	case ModeP2P:
		return startP2PTunnel(ctx, tid, opts.Port, ins)
	default:
		return "", fmt.Errorf("unknown mode: %s", opts.Mode)
	}
}

func genTunnelID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return "fp_" + hex.EncodeToString(b)
}

func (m *Manager) List() []*Tunnel {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*Tunnel, 0, len(m.tunnels))
	for _, t := range m.tunnels {
		out = append(out, t)
	}
	return out
}

func (m *Manager) KillTunnel(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if id == "all" {
		for tid, t := range m.tunnels {
			if t.cancel != nil {
				t.cancel()
			}
			if t.inspector != nil && t.inspector.Ring != nil {
				t.inspector.Ring.Clear()
			}
			delete(m.tunnels, tid)
		}
		return nil
	}
	t, ok := m.tunnels[id]
	if !ok {
		return fmt.Errorf("tunnel not found: %s", id)
	}
	if t.cancel != nil {
		t.cancel()
	}
	if t.inspector != nil && t.inspector.Ring != nil {
		t.inspector.Ring.Clear()
	}
	delete(m.tunnels, id)
	return nil
}

func (m *Manager) Get(id string) *Tunnel {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.tunnels[id]
}

type StartOptions struct {
	Port        int
	Mode        Mode
	TTLMins     int
	MaxRequests int
	AuthToken   string
}

// withToken appends an optional shared-secret query parameter to a tunnel URL.
func withToken(u string, token string) string {
	if token == "" {
		return u
	}
	parsed, err := url.Parse(u)
	if err != nil {
		return u
	}
	q := parsed.Query()
	q.Set("token", token)
	parsed.RawQuery = q.Encode()
	return parsed.String()
}

func (m *Manager) StartTunnel(ctx context.Context, opts StartOptions) (*Tunnel, error) {
	if opts.Port < 1 || opts.Port > 65535 {
		return nil, errors.New("port must be 1-65535")
	}
	if opts.Mode == "" {
		opts.Mode = ModePublic
	}
	if opts.TTLMins <= 0 {
		opts.TTLMins = 15
	}
	if opts.TTLMins > 60 {
		opts.TTLMins = 60
	}
	if opts.MaxRequests < 0 {
		opts.MaxRequests = 0
	}
	ins := proxy.NewInspector(opts.Port)
	ins.AuthToken = opts.AuthToken
	tid := genTunnelID()
	tCtx, cancel := context.WithTimeout(ctx, time.Duration(opts.TTLMins)*time.Minute)

	t := &Tunnel{
		ID:          tid,
		Port:        opts.Port,
		Mode:        opts.Mode,
		ExpiresAt:   time.Now().Add(time.Duration(opts.TTLMins) * time.Minute),
		MaxRequests: opts.MaxRequests,
		inspector:   ins,
		cancel:      cancel,
	}
	if opts.MaxRequests > 0 {
		ins.OnRequest = func() {
			m.mu.Lock()
			t.reqCount++
			shouldKill := t.reqCount >= t.MaxRequests
			m.mu.Unlock()
			if shouldKill {
				_ = m.KillTunnel(t.ID)
			}
		}
	}

	publicURL, err := m.start(tCtx, tid, opts, ins)
	if err != nil {
		cancel()
		return nil, err
	}
	t.URL = withToken(publicURL, opts.AuthToken)

	m.mu.Lock()
	m.tunnels[tid] = t
	m.mu.Unlock()

	// auto cleanup on timeout
	go func() {
		<-tCtx.Done()
		m.KillTunnel(tid)
	}()

	return t, nil
}
