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

func TestUnknownTool(t *testing.T) {
	mgr := tunnel.NewManager()
	h := NewHandlers(mgr)
	_, err := h.CallTool(context.Background(), "nope", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error for unknown tool")
	}
}
