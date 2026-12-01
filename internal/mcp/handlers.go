package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/bigwalkdoe/flashport-mcp/internal/config"
	"github.com/bigwalkdoe/flashport-mcp/internal/proxy"
	"github.com/bigwalkdoe/flashport-mcp/internal/tunnel"
)

type Handlers struct {
	Mgr   *tunnel.Manager
	Store *config.Store
}

func NewHandlers(mgr *tunnel.Manager) *Handlers {
	st, _ := config.NewStore()
	return &Handlers{Mgr: mgr, Store: st}
}

func (h *Handlers) CallTool(ctx context.Context, name string, args map[string]interface{}) (string, error) {
	switch name {
	case "expose_local_port":
		return h.exposeLocalPort(ctx, args)
	case "inspect_traffic":
		return h.inspectTraffic(args)
	case "replay_request":
		return h.replayRequest(args)
	case "list_tunnels":
		return h.listTunnels()
	case "kill_tunnel":
		return h.killTunnel(args)
	case "save_tunnel_profile":
		return h.saveTunnelProfile(args)
	case "list_tunnel_profiles":
		return h.listTunnelProfiles()
	case "get_tunnel_profile":
		return h.getTunnelProfile(args)
	case "delete_tunnel_profile":
		return h.deleteTunnelProfile(args)
	case "expose_from_profile":
		return h.exposeFromProfile(ctx, args)
	default:
		return "", fmt.Errorf("unknown tool: %s", name)
	}
}

func (h *Handlers) exposeLocalPort(ctx context.Context, args map[string]interface{}) (string, error) {
	portF, ok := args["port"].(float64)
	if !ok {
		return "", fmt.Errorf("port is required (number)")
	}
	port := int(portF)
	if port < 1 || port > 65535 {
		return "", fmt.Errorf("port must be between 1 and 65535")
	}
	modeStr, _ := args["mode"].(string)
	if modeStr == "" {
		modeStr = "public"
	}
	if modeStr != "public" && modeStr != "p2p" {
		return "", fmt.Errorf("mode must be 'public' or 'p2p'")
	}
	ttl := 15
	if v, ok := args["ttl_minutes"].(float64); ok {
		ttl = int(v)
	}
	if ttl < 1 || ttl > 60 {
		return "", fmt.Errorf("ttl_minutes must be between 1 and 60")
	}
	maxReq := 0
	if v, ok := args["max_requests"].(float64); ok {
		maxReq = int(v)
		if maxReq < 1 {
			return "", fmt.Errorf("max_requests must be >= 1 when provided")
		}
	}
	authToken := ""
	if s, ok := args["auth_token"].(string); ok {
		authToken = s
	}
	if authToken != "" && len(authToken) > 512 {
		return "", fmt.Errorf("auth_token must be at most 512 characters")
	}
	t, err := h.Mgr.StartTunnel(ctx, tunnel.StartOptions{
		Port:        port,
		Mode:        tunnel.Mode(modeStr),
		TTLMins:     ttl,
		MaxRequests: maxReq,
		AuthToken:   authToken,
	})
	if err != nil {
		return "", err
	}
	out := map[string]interface{}{
		"tunnel_id":    t.ID,
		"url":          t.URL,
		"mode":         t.Mode,
		"expires_at":   t.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
		"max_requests": t.MaxRequests,
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode response: %w", err)
	}
	return string(b), nil
}

func (h *Handlers) inspectTraffic(args map[string]interface{}) (string, error) {
	tid, _ := args["tunnel_id"].(string)
	if tid == "" {
		return "", fmt.Errorf("tunnel_id required")
	}
	t := h.Mgr.Get(tid)
	if t == nil {
		return "", fmt.Errorf("tunnel not found")
	}
	limit := 5
	if v, ok := args["limit"].(float64); ok {
		limit = int(v)
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 50 {
		limit = 50
	}
	statusFilter, _ := args["status_filter"].(string)
	if statusFilter != "" && statusFilter != "all" && statusFilter != "errors_only" {
		return "", fmt.Errorf("status_filter must be 'all' or 'errors_only'")
	}
	errorsOnly := statusFilter == "errors_only"
	pathContains, _ := args["path_contains"].(string)
	methodFilter, _ := args["method"].(string)
	search, _ := args["search"].(string)
	all := t.GetInspector().Ring.List(1000, errorsOnly)
	filtered := []*proxy.CapturedRequest{}
	for _, e := range all {
		if pathContains != "" && !containsStr(e.Path, pathContains) {
			continue
		}
		if methodFilter != "" && e.Method != methodFilter {
			continue
		}
		if search != "" {
			if !containsStr(e.Path, search) && !containsStr(e.RequestBody, search) && !containsStr(e.ResponseBody, search) {
				continue
			}
		}
		filtered = append(filtered, e)
		if len(filtered) >= limit {
			break
		}
	}
	list := filtered
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode response: %w", err)
	}
	return string(b), nil
}

func (h *Handlers) replayRequest(args map[string]interface{}) (string, error) {
	tid, _ := args["tunnel_id"].(string)
	rid, _ := args["request_id"].(string)
	if tid == "" || rid == "" {
		return "", fmt.Errorf("tunnel_id and request_id required")
	}
	t := h.Mgr.Get(tid)
	if t == nil {
		return "", fmt.Errorf("tunnel not found")
	}
	cap := t.GetInspector().Ring.Get(rid)
	if cap == nil {
		return "", fmt.Errorf("request not found in buffer")
	}
	override, _ := args["override_body"].(string)
	status, hdrs, body, ms, err := proxy.ReplayRequest(t.GetInspector(), cap, override)
	if err != nil {
		return "", err
	}
	out := map[string]interface{}{
		"status_code":      status,
		"response_headers": hdrs,
		"response_body":    body,
		"duration_ms":      ms,
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode response: %w", err)
	}
	return string(b), nil
}

func containsStr(s, sub string) bool {
	if sub == "" {
		return true
	}
	// case-insensitive contains
	ls, lsub := len(s), len(sub)
	if lsub > ls {
		return false
	}
	for i := 0; i <= ls-lsub; i++ {
		match := true
		for j := 0; j < lsub; j++ {
			a, b := s[i+j], sub[j]
			if a >= 'A' && a <= 'Z' {
				a += 32
			}
			if b >= 'A' && b <= 'Z' {
				b += 32
			}
			if a != b {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func (h *Handlers) listTunnels() (string, error) {
	list := h.Mgr.List()
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode response: %w", err)
	}
	return string(b), nil
}

func (h *Handlers) killTunnel(args map[string]interface{}) (string, error) {
	tid, _ := args["tunnel_id"].(string)
	if tid == "" {
		return "", fmt.Errorf("tunnel_id required (or 'all')")
	}
	err := h.Mgr.KillTunnel(tid)
	if err != nil {
		return "", err
	}
	out := map[string]string{"killed": tid}
	b, err := json.Marshal(out)
	if err != nil {
		return "", fmt.Errorf("encode response: %w", err)
	}
	return string(b), nil
}

func (h *Handlers) saveTunnelProfile(args map[string]interface{}) (string, error) {
	name, _ := args["name"].(string)
	if name == "" {
		return "", fmt.Errorf("name required")
	}
	portF, ok := args["port"].(float64)
	if !ok {
		return "", fmt.Errorf("port required")
	}
	modeStr, _ := args["mode"].(string)
	if modeStr == "" {
		modeStr = "public"
	}
	ttl := 15
	if v, ok := args["ttl_minutes"].(float64); ok {
		ttl = int(v)
	}
	maxReq := 0
	if v, ok := args["max_requests"].(float64); ok {
		maxReq = int(v)
	}
	authToken, _ := args["auth_token"].(string)
	p := config.Profile{
		Name:        name,
		Port:        int(portF),
		Mode:        modeStr,
		TTLMins:     ttl,
		MaxRequests: maxReq,
		AuthToken:   authToken,
	}
	if err := h.Store.Save(p); err != nil {
		return "", err
	}
	b, _ := json.Marshal(p)
	return string(b), nil
}

func (h *Handlers) listTunnelProfiles() (string, error) {
	list, err := h.Store.List()
	if err != nil {
		return "", err
	}
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (h *Handlers) getTunnelProfile(args map[string]interface{}) (string, error) {
	name, _ := args["name"].(string)
	if name == "" {
		return "", fmt.Errorf("name required")
	}
	p, ok, err := h.Store.Get(name)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("profile not found: %s", name)
	}
	b, _ := json.MarshalIndent(p, "", "  ")
	return string(b), nil
}

func (h *Handlers) deleteTunnelProfile(args map[string]interface{}) (string, error) {
	name, _ := args["name"].(string)
	if name == "" {
		return "", fmt.Errorf("name required")
	}
	if err := h.Store.Delete(name); err != nil {
		return "", err
	}
	out := map[string]string{"deleted": name}
	b, _ := json.Marshal(out)
	return string(b), nil
}

func (h *Handlers) exposeFromProfile(ctx context.Context, args map[string]interface{}) (string, error) {
	name, _ := args["name"].(string)
	if name == "" {
		return "", fmt.Errorf("name required")
	}
	p, ok, err := h.Store.Get(name)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("profile not found: %s", name)
	}
	ttl := p.TTLMins
	if v, ok := args["ttl_minutes"].(float64); ok {
		ttl = int(v)
	}
	maxReq := p.MaxRequests
	if v, ok := args["max_requests"].(float64); ok {
		maxReq = int(v)
	}
	authToken := p.AuthToken
	if s, ok := args["auth_token"].(string); ok {
		authToken = s
	}
	t, err := h.Mgr.StartTunnel(ctx, tunnel.StartOptions{
		Port:        p.Port,
		Mode:        tunnel.Mode(p.Mode),
		TTLMins:     ttl,
		MaxRequests: maxReq,
		AuthToken:   authToken,
	})
	if err != nil {
		return "", err
	}
	out := map[string]interface{}{
		"tunnel_id":    t.ID,
		"url":          t.URL,
		"mode":         t.Mode,
		"expires_at":   t.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
		"max_requests": t.MaxRequests,
		"profile":      name,
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode response: %w", err)
	}
	return string(b), nil
}
