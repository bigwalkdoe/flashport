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

	"github.com/bigwalkdoe/flashport-mcp/internal/mcp"
	"github.com/bigwalkdoe/flashport-mcp/internal/tunnel"
)

// version is overridden at build time by GoReleaser (see .goreleaser.yaml).
var version = "dev"

func debugLogf(format string, args ...any) {
	if os.Getenv("FLASHPORT_MCP_DEBUG") == "" {
		return
	}
	fmt.Fprintf(os.Stderr, "flashport-mcp debug: "+format+"\n", args...)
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
			fmt.Fprintln(os.Stderr, "flashport-mcp: read error:", err)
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

// supportedProtocolVersions are the initialize-based MCP revisions this
// server speaks. MCP 2026-07-28 removed the initialize handshake and uses
// per-request _meta plus server/discover instead; that revision is not
// claimed here.
var supportedProtocolVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

const latestProtocolVersion = "2025-11-25"

func negotiateProtocolVersion(requested string) string {
	for _, v := range supportedProtocolVersions {
		if v == requested {
			return v
		}
	}
	return latestProtocolVersion
}

func handleRequest(ctx context.Context, req JSONRPCRequest, handlers *mcp.Handlers) *JSONRPCResponse {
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
					"name":    "flashport-mcp",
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
	case "tools/list":
		debugLogf("tools/list")
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"tools": mcp.ListTools(),
			},
		}
	case "tools/call":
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
