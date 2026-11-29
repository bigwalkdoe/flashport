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
		if resp != nil {
			b, _ := json.Marshal(resp)
			_, _ = writer.Write(b)
			_, _ = writer.Write([]byte("\n"))
		}
	}
}

func handleRequest(ctx context.Context, req JSONRPCRequest, handlers *mcp.Handlers) *JSONRPCResponse {
	switch req.Method {
	case "initialize":
		debugLogf("initialize")
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]interface{}{
					"tools": map[string]interface{}{},
				},
				"serverInfo": map[string]interface{}{
					"name":    "flashport-mcp",
					"version": "0.1.0",
				},
			},
		}
	case "notifications/initialized":
		debugLogf("notifications/initialized")
		return nil // no response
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
		return &JSONRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: -32601, Message: "method not found"},
		}
	}
}
