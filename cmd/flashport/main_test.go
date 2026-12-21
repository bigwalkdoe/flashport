package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/bigwalkdoe/flashport/internal/mcp"
	"github.com/bigwalkdoe/flashport/internal/tunnel"
)

func TestNegotiateProtocolVersion(t *testing.T) {
	tests := map[string]string{
		"2024-11-05": "2024-11-05",
		"2025-03-26": "2025-03-26",
		"2025-06-18": "2025-06-18",
		"2025-11-25": "2025-11-25",
		"2026-07-28": latestProtocolVersion,
		"":           latestProtocolVersion,
		"bogus":      latestProtocolVersion,
	}
	for requested, want := range tests {
		if got := negotiateProtocolVersion(requested); got != want {
			t.Errorf("negotiateProtocolVersion(%q) = %q, want %q", requested, got, want)
		}
	}
}

func TestHandleRequestInitialize(t *testing.T) {
	params, _ := json.Marshal(map[string]string{"protocolVersion": "2025-06-18"})
	resp := handleRequest(context.Background(), JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
		Params:  params,
	}, nil)
	if resp == nil {
		t.Fatal("initialize returned no response")
	}
	if resp.Error != nil {
		t.Fatalf("initialize error: %+v", resp.Error)
	}
	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("result has type %T", resp.Result)
	}
	if got := result["protocolVersion"]; got != "2025-06-18" {
		t.Errorf("protocolVersion = %v, want 2025-06-18", got)
	}
	if _, ok := result["capabilities"]; !ok {
		t.Error("capabilities missing")
	}
	if _, ok := result["serverInfo"].(map[string]interface{}); !ok {
		t.Error("serverInfo missing")
	}
	si, ok := result["serverInfo"].(map[string]interface{})
	if !ok {
		t.Fatalf("serverInfo has type %T", result["serverInfo"])
	}
	if si["name"] != "flashport" {
		t.Errorf("serverInfo.name = %v, want flashport", si["name"])
	}
}

func TestHandleRequestInitializeDefaultsLatest(t *testing.T) {
	resp := handleRequest(context.Background(), JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
	}, nil)
	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("result has type %T", resp.Result)
	}
	if got := result["protocolVersion"]; got != latestProtocolVersion {
		t.Errorf("protocolVersion = %v, want %s", got, latestProtocolVersion)
	}
}

func TestHandleRequestPing(t *testing.T) {
	resp := handleRequest(context.Background(), JSONRPCRequest{JSONRPC: "2.0", ID: 2, Method: "ping"}, nil)
	if resp == nil || resp.Error != nil {
		t.Fatalf("ping response = %+v", resp)
	}
	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("result has type %T", resp.Result)
	}
	if len(result) != 0 {
		t.Errorf("ping result = %v, want empty object", result)
	}
}

func TestHandleRequestServerDiscover(t *testing.T) {
	params, _ := json.Marshal(map[string]interface{}{
		"_meta": map[string]interface{}{
			"io.modelcontextprotocol/protocolVersion": "2026-07-28",
		},
	})
	resp := handleRequest(context.Background(), JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      4,
		Method:  "server/discover",
		Params:  params,
	}, nil)
	if resp == nil {
		t.Fatal("server/discover returned no response")
	}
	if resp.Error != nil {
		t.Fatalf("server/discover error: %+v", resp.Error)
	}
	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("result has type %T", resp.Result)
	}
	if result["resultType"] != "complete" {
		t.Errorf("resultType = %v, want complete", result["resultType"])
	}
	sv, ok := result["supportedVersions"].([]string)
	if !ok || len(sv) == 0 {
		t.Fatalf("supportedVersions invalid: %v", result["supportedVersions"])
	}
	found := false
	for _, s := range sv {
		if s == "2026-07-28" {
			found = true
		}
	}
	if !found {
		t.Errorf("supportedVersions missing 2026-07-28: %v", sv)
	}
	if _, ok := result["capabilities"]; !ok {
		t.Error("discover capabilities missing")
	}
	meta, ok := result["_meta"].(map[string]interface{})
	if !ok {
		t.Fatalf("_meta missing from discover result: %v", result)
	}
	si, ok := meta["io.modelcontextprotocol/serverInfo"].(map[string]interface{})
	if !ok {
		t.Fatalf("serverInfo missing from _meta: %v", meta)
	}
	if si["name"] != "flashport" {
		t.Errorf("serverInfo.name = %v", si["name"])
	}
	const wantInstructions = "FlashPort exposes ephemeral localhost tunnels with live HTTP inspection and replay over MCP tools."
	if result["instructions"] != wantInstructions {
		t.Errorf("instructions = %v, want %q", result["instructions"], wantInstructions)
	}
}

func TestDebugEnabled(t *testing.T) {
	t.Setenv("FLASHPORT_DEBUG", "")
	t.Setenv("FLASHPORT_MCP_DEBUG", "")
	if debugEnabled() {
		t.Error("debugEnabled() = true with both env vars empty")
	}
	t.Setenv("FLASHPORT_MCP_DEBUG", "1")
	if !debugEnabled() {
		t.Error("legacy FLASHPORT_MCP_DEBUG did not enable debug")
	}
	t.Setenv("FLASHPORT_DEBUG", "1")
	if !debugEnabled() {
		t.Error("FLASHPORT_DEBUG did not enable debug")
	}
}

func TestHandleRequestToolsListStatelessVersion(t *testing.T) {
	params, _ := json.Marshal(map[string]interface{}{
		"_meta": map[string]interface{}{
			"io.modelcontextprotocol/protocolVersion": "2026-07-28",
		},
	})
	resp := handleRequest(context.Background(), JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      5,
		Method:  "tools/list",
		Params:  params,
	}, nil)
	if resp == nil {
		t.Fatal("tools/list returned no response")
	}
	if resp.Error != nil {
		t.Fatalf("tools/list error: %+v", resp.Error)
	}
	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("result has type %T", resp.Result)
	}
	tools, ok := result["tools"].([]mcp.Tool)
	if !ok || len(tools) == 0 {
		t.Fatalf("tools invalid: %v", result["tools"])
	}
	if result["resultType"] != "complete" {
		t.Errorf("resultType = %v, want complete", result["resultType"])
	}
	if got, ok := result["ttlMs"].(int64); !ok || got != 3600000 {
		t.Errorf("ttlMs = %v (%T), want int64 3600000", result["ttlMs"], result["ttlMs"])
	}
	if got := result["cacheScope"]; got != "public" {
		t.Errorf("cacheScope = %v, want public", got)
	}
}

func TestHandleRequestToolsCallStatelessVersion(t *testing.T) {
	tests := []struct {
		name      string
		tool      string
		wantError bool
	}{
		{name: "success", tool: "list_tunnels"},
		{name: "tool error", tool: "does_not_exist", wantError: true},
	}
	handlers := mcp.NewHandlers(tunnel.NewManager())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params, _ := json.Marshal(map[string]interface{}{
				"_meta": map[string]interface{}{
					"io.modelcontextprotocol/protocolVersion": "2026-07-28",
				},
				"name":      tt.tool,
				"arguments": map[string]interface{}{},
			})
			resp := handleRequest(context.Background(), JSONRPCRequest{
				JSONRPC: "2.0",
				ID:      8,
				Method:  "tools/call",
				Params:  params,
			}, handlers)
			if resp == nil {
				t.Fatal("tools/call returned no response")
			}
			if resp.Error != nil {
				t.Fatalf("tools/call error: %+v", resp.Error)
			}
			result, ok := resp.Result.(map[string]interface{})
			if !ok {
				t.Fatalf("result has type %T", resp.Result)
			}
			if result["resultType"] != "complete" {
				t.Errorf("resultType = %v, want complete", result["resultType"])
			}
			if got, ok := result["isError"].(bool); ok != tt.wantError {
				t.Errorf("isError = %v, want %v", got, tt.wantError)
			}
		})
	}
}

func TestHandleRequestPingStatelessVersion(t *testing.T) {
	params, _ := json.Marshal(map[string]interface{}{
		"_meta": map[string]interface{}{
			"io.modelcontextprotocol/protocolVersion": "2026-07-28",
		},
	})
	resp := handleRequest(context.Background(), JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      9,
		Method:  "ping",
		Params:  params,
	}, nil)
	if resp == nil || resp.Error != nil {
		t.Fatalf("ping response = %+v", resp)
	}
	result, ok := resp.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("result has type %T", resp.Result)
	}
	if result["resultType"] != "complete" {
		t.Errorf("resultType = %v, want complete", result["resultType"])
	}
}

func TestHandleRequestToolsListUnsupportedVersion(t *testing.T) {
	params, _ := json.Marshal(map[string]interface{}{
		"_meta": map[string]interface{}{
			"io.modelcontextprotocol/protocolVersion": "1999-01-01",
		},
	})
	resp := handleRequest(context.Background(), JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      6,
		Method:  "tools/list",
		Params:  params,
	}, nil)
	if resp == nil {
		t.Fatal("tools/list returned no response")
	}
	if resp.Error == nil {
		t.Fatal("expected error for unsupported protocol version")
	}
	if resp.Error.Code != -32022 {
		t.Errorf("error code = %d, want -32022", resp.Error.Code)
	}
}

func TestHandleRequestUnknownMethod(t *testing.T) {
	resp := handleRequest(context.Background(), JSONRPCRequest{JSONRPC: "2.0", ID: 3, Method: "bogus"}, nil)
	if resp == nil || resp.Error == nil {
		t.Fatalf("expected error response, got %+v", resp)
	}
	if resp.Error.Code != -32601 {
		t.Errorf("error code = %d, want -32601", resp.Error.Code)
	}
}

func TestHandleRequestUnknownNotification(t *testing.T) {
	resp := handleRequest(context.Background(), JSONRPCRequest{JSONRPC: "2.0", Method: "notifications/cancelled"}, nil)
	if resp != nil {
		t.Fatalf("notification produced a response: %+v", resp)
	}
}
