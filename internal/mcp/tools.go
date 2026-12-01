package mcp

type Tool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"inputSchema"`
}

func ListTools() []Tool {
	return []Tool{
		{
			Name:        "expose_local_port",
			Description: "Open an ephemeral tunnel to 127.0.0.1:<port> (public webhook URL or p2p tsnet).",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"port": map[string]interface{}{
						"type":        "integer",
						"minimum":     1,
						"maximum":     65535,
						"description": "Localhost port to expose.",
					},
					"mode": map[string]interface{}{
						"type":        "string",
						"enum":        []string{"public", "p2p"},
						"default":     "public",
						"description": "'public' or 'p2p'.",
					},
					"ttl_minutes": map[string]interface{}{
						"type":        "integer",
						"minimum":     1,
						"maximum":     60,
						"default":     15,
						"description": "Auto-destruct minutes.",
					},
					"max_requests": map[string]interface{}{
						"type":        "integer",
						"minimum":     1,
						"description": "Auto-close after N requests (optional).",
					},
					"auth_token": map[string]interface{}{
						"type":        "string",
						"description": "Optional shared secret required in the tunnel URL query string (?token=...). Recommended when exposing publicly.",
					},
				},
				"required": []string{"port"},
			},
		},
		{
			Name:        "inspect_traffic",
			Description: "Get captured HTTP requests for a tunnel.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"tunnel_id": map[string]interface{}{"type": "string"},
					"limit":     map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 50, "default": 5},
					"status_filter": map[string]interface{}{
						"type":    "string",
						"enum":    []string{"all", "errors_only"},
						"default": "all",
					},
					"path_contains": map[string]interface{}{
						"type":        "string",
						"description": "Filter requests whose path contains this substring.",
					},
					"method": map[string]interface{}{
						"type":        "string",
						"description": "Filter by HTTP method (e.g. POST).",
					},
					"search": map[string]interface{}{
						"type":        "string",
						"description": "Substring search across path and bodies.",
					},
				},
				"required": []string{"tunnel_id"},
			},
		},
		{
			Name:        "replay_request",
			Description: "Replay a captured request to local app.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"tunnel_id":     map[string]interface{}{"type": "string"},
					"request_id":    map[string]interface{}{"type": "string"},
					"override_body": map[string]interface{}{"type": "string"},
				},
				"required": []string{"tunnel_id", "request_id"},
			},
		},
		{
			Name:        "list_tunnels",
			Description: "List active tunnels.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "kill_tunnel",
			Description: "Kill a tunnel by id or 'all'.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"tunnel_id": map[string]interface{}{
						"type":        "string",
						"description": "Tunnel id from expose_local_port, or \"all\" to stop every active tunnel.",
					},
				},
				"required": []string{"tunnel_id"},
			},
		},
		{
			Name:        "save_tunnel_profile",
			Description: "Save a named reusable tunnel profile.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name":         map[string]interface{}{"type": "string"},
					"port":         map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 65535},
					"mode":         map[string]interface{}{"type": "string", "enum": []string{"public", "p2p"}},
					"ttl_minutes":  map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 60},
					"max_requests": map[string]interface{}{"type": "integer", "minimum": 1},
					"auth_token":   map[string]interface{}{"type": "string"},
				},
				"required": []string{"name", "port"},
			},
		},
		{
			Name:        "list_tunnel_profiles",
			Description: "List saved tunnel profiles.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "get_tunnel_profile",
			Description: "Get a saved tunnel profile by name.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{"type": "string"},
				},
				"required": []string{"name"},
			},
		},
		{
			Name:        "delete_tunnel_profile",
			Description: "Delete a saved tunnel profile by name.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{"type": "string"},
				},
				"required": []string{"name"},
			},
		},
		{
			Name:        "expose_from_profile",
			Description: "Open a tunnel from a saved profile (optional overrides).",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name":         map[string]interface{}{"type": "string"},
					"ttl_minutes":  map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 60},
					"max_requests": map[string]interface{}{"type": "integer", "minimum": 1},
					"auth_token":   map[string]interface{}{"type": "string"},
				},
				"required": []string{"name"},
			},
		},
	}
}
