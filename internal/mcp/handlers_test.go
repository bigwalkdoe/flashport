package mcp

import (
	"context"
	"testing"

	"github.com/bigwalkdoe/flashport-mcp/internal/tunnel"
)

func TestExposeLocalPortMissingPort(t *testing.T) {
	mgr := tunnel.NewManager()
	h := NewHandlers(mgr)
	_, err := h.CallTool(context.Background(), "expose_local_port", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error for missing port")
	}
}

func TestExposeLocalPortInvalidMode(t *testing.T) {
	mgr := tunnel.NewManager()
	h := NewHandlers(mgr)
	_, err := h.CallTool(context.Background(), "expose_local_port", map[string]interface{}{
		"port": 3000.0,
		"mode": "badmode",
	})
	if err == nil {
		t.Fatal("expected error for invalid mode")
	}
}

func TestExposeLocalPortInvalidTTL(t *testing.T) {
	mgr := tunnel.NewManager()
	h := NewHandlers(mgr)
	_, err := h.CallTool(context.Background(), "expose_local_port", map[string]interface{}{
		"port":        3000.0,
		"ttl_minutes": 999.0,
	})
	if err == nil {
		t.Fatal("expected error for invalid ttl_minutes")
	}
}

func TestExposeLocalPortInvalidMaxRequests(t *testing.T) {
	mgr := tunnel.NewManager()
	h := NewHandlers(mgr)
	_, err := h.CallTool(context.Background(), "expose_local_port", map[string]interface{}{
		"port":         3000.0,
		"max_requests": 0.0,
	})
	if err == nil {
		t.Fatal("expected error for invalid max_requests")
	}
}

func TestInspectTrafficMissingTunnelID(t *testing.T) {
	mgr := tunnel.NewManager()
	h := NewHandlers(mgr)
	_, err := h.CallTool(context.Background(), "inspect_traffic", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error for missing tunnel_id")
	}
}

func TestUnknownTool(t *testing.T) {
	mgr := tunnel.NewManager()
	h := NewHandlers(mgr)
	_, err := h.CallTool(context.Background(), "nope", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error for unknown tool")
	}
}
