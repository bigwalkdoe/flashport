package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/bigwalkdoe/flashport/internal/license"
	"github.com/bigwalkdoe/flashport/internal/mcp"
	"github.com/bigwalkdoe/flashport/internal/tunnel"
)

// version is overridden at build time by GoReleaser (see .goreleaser.yaml).
var version = "dev"

func debugEnabled() bool {
	return os.Getenv("FLASHPORT_DEBUG") != "" || os.Getenv("FLASHPORT_MCP_DEBUG") != ""
}

func debugLogf(format string, args ...any) {
	if !debugEnabled() {
		return
	}
	fmt.Fprintf(os.Stderr, "flashport debug: "+format+"\n", args...)
}

type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id,omitempty"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
}

type RPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func main() {
	if err := license.Check(); err != nil {
		fmt.Fprintf(os.Stderr, "license error: %v\n", err)
		os.Exit(1)
	}
	mgr := tunnel.NewManager()
	handlers := mcp.NewHandlers(mgr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	reader := bufio.NewReader(os.Stdin)
	writer := os.Stdout

	for {
		select {
		case <-ctx.Done():
			_ = mgr.KillTunnel("all")
			return
		default:
		}
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				_ = mgr.KillTunnel("all")
				return
			}
			fmt.Fprintln(os.Stderr, "flashport: read error:", err)
			continue
		}
		var req JSONRPCRequest
		if err := json.Unmarshal(line, &req); err != nil {
			resp := &JSONRPCResponse{
				JSONRPC: "2.0",
				Error:   &RPCError{Code: -32700, Message: "parse error"},
			}
			b, _ := json.Marshal(resp)
			_, _ = writer.Write(b)
			_, _ = writer.Write([]byte("\n"))
			continue
		}
		resp := handleRequest(ctx, req, handlers)
		if resp != nil && req.ID != nil {
			b, _ := json.Marshal(resp)
			_, _ = writer.Write(b)
			_, _ = writer.Write([]byte("\n"))
		}
	}
}

// supportedProtocolVersions are the protocol revisions this server speaks.
// The initialize-based revisions (2024-11-05 through 2025-11-25) use the classic
// initialize handshake, while MCP 2026-07-28 moved to stateless per-request
// `_meta` plus a mandatory `server/discover` method. This server supports both.
var supportedProtocolVersions = []string{
	"2026-07-28",
	"2025-11-25",
	"2025-06-18",
	"2025-03-26",
	"2024-11-05",
}

const (
	statelessProtocolVersion = "2026-07-28"
	latestProtocolVersion    = "2026-07-28"
)

func versionSupported(v string) bool {
	for _, s := range supportedProtocolVersions {
		if s == v {
			return true
		}
	}
	return false
}

func supportedVersions() []string {
	out := make([]string, len(supportedProtocolVersions))
	copy(out, supportedProtocolVersions)
	return out
}

func requestProtocolVersion(req JSONRPCRequest) string {
	var params struct {
		Meta map[string]interface{} `json:"_meta"`
	}
	if len(req.Params) > 0 {
		_ = json.Unmarshal(req.Params, &params)
	}
	if pv, ok := params.Meta["io.modelcontextprotocol/protocolVersion"].(string); ok && pv != "" {
		return pv
	}
	return ""
}

// resultProtocolVersion returns the protocol version a response should be
// annotated for. initialize carries it in params; stateless requests in _meta.
func resultProtocolVersion(req JSONRPCRequest) string {
	if pv := requestProtocolVersion(req); pv != "" {
		return pv
	}
	if req.Method != "initialize" {
		return ""
	}
	var params struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return ""
	}
	return params.ProtocolVersion
}

func unsupportedProtocolVersion(req JSONRPCRequest, requested string) *JSONRPCResponse {
	return &JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Error: &RPCError{
			Code:    -32022,
			Message: "Unsupported protocol version",
			Data: map[string]interface{}{
				"supported": supportedVersions(),
				"requested": requested,
			},
		},
	}
}

func negotiateProtocolVersion(requested string) string {
	for _, v := range supportedProtocolVersions {
		if v == requested {
			return v
		}
	}
	return latestProtocolVersion
}

// handleRequest dispatches a JSON-RPC request and, for the 2026-07-28
// stateless revision, adds the required resultType to successful results and
// cache metadata to list results. Earlier revisions omit these fields; clients
// treat an absent resultType as complete.
func handleRequest(ctx context.Context, req JSONRPCRequest, handlers *mcp.Handlers) *JSONRPCResponse {
	resp := handleRequestResult(ctx, req, handlers)
	if resp == nil || resp.Error != nil {
		return resp
	}
	if resultProtocolVersion(req) != statelessProtocolVersion {
		return resp
	}
	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		return resp
	}
	result["resultType"] = "complete"
	if req.Method == "tools/list" {
		// The tool set is static, so it is safe to cache publicly.
		result["ttlMs"] = int64(3600000)
		result["cacheScope"] = "public"
	}
	return resp
}

func handleRequestResult(ctx context.Context, req JSONRPCRequest, handlers *mcp.Handlers) *JSONRPCResponse {
	switch req.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if len(req.Params) > 0 {
			_ = json.Unmarshal(req.Params, &params)
		}
		pv := negotiateProtocolVersion(params.ProtocolVersion)
		debugLogf("initialize requested=%s negotiated=%s", params.ProtocolVersion, pv)
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"protocolVersion": pv,
				"capabilities": map[string]interface{}{
					"tools": map[string]interface{}{},
				},
				"serverInfo": map[string]interface{}{
					"name":    "flashport",
					"version": version,
				},
			},
		}
	case "notifications/initialized":
		debugLogf("notifications/initialized")
		return nil // no response
	case "ping":
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]interface{}{},
		}
	case "server/discover":
		debugLogf("server/discover")
		requested := latestProtocolVersion
		if pv := requestProtocolVersion(req); pv != "" {
			requested = pv
		}
		if !versionSupported(requested) {
			return unsupportedProtocolVersion(req, requested)
		}
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"resultType":        "complete",
				"supportedVersions": supportedVersions(),
				"capabilities": map[string]interface{}{
					"tools": map[string]interface{}{},
				},
				"_meta": map[string]interface{}{
					"io.modelcontextprotocol/serverInfo": map[string]interface{}{
						"name":    "flashport",
						"version": version,
					},
				},
				"instructions": "FlashPort exposes ephemeral localhost tunnels with live HTTP inspection and replay over MCP tools.",
				"ttlMs":        3600000,
				"cacheScope":   "public",
			},
		}
	case "tools/list":
		debugLogf("tools/list")
		if pv := requestProtocolVersion(req); pv != "" && !versionSupported(pv) {
			return unsupportedProtocolVersion(req, pv)
		}
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"tools": mcp.ListTools(),
			},
		}
	case "tools/call":
		if pv := requestProtocolVersion(req); pv != "" && !versionSupported(pv) {
			return unsupportedProtocolVersion(req, pv)
		}
		var params struct {
			Name      string                 `json:"name"`
			Arguments map[string]interface{} `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return &JSONRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &RPCError{Code: -32602, Message: "invalid params"},
			}
		}
		debugLogf("tools/call name=%s", params.Name)
		resultText, err := handlers.CallTool(ctx, params.Name, params.Arguments)
		if err != nil {
			return &JSONRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: map[string]interface{}{
					"content": []map[string]interface{}{
						{"type": "text", "text": fmt.Sprintf("Error: %v", err)},
					},
					"isError": true,
				},
			}
		}
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"content": []map[string]interface{}{
					{"type": "text", "text": resultText},
				},
			},
		}
	default:
		debugLogf("unknown method: %s", req.Method)
		if req.ID == nil {
			// JSON-RPC notifications must never receive a response.
			return nil
		}
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: -32601, Message: "method not found"},
		}
	}
}
