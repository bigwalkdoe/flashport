package mcp

type Tool struct {
	Name         string      `json:"name"`
	Description  string      `json:"description"`
	InputSchema  interface{} `json:"inputSchema"`
	OutputSchema interface{} `json:"outputSchema,omitempty"`
	Annotations  interface{} `json:"annotations,omitempty"`
}

func readOnlyAnnotations() map[string]interface{} {
	return map[string]interface{}{
		"readOnlyHint":    true,
		"destructiveHint": false,
		"idempotentHint":  true,
		"openWorldHint":   false,
	}
}

func mutatingAnnotations() map[string]interface{} {
	return map[string]interface{}{
		"readOnlyHint":    false,
		"destructiveHint": false,
		"idempotentHint":  false,
		"openWorldHint":   true,
	}
}

func destructiveAnnotations() map[string]interface{} {
	return map[string]interface{}{
		"readOnlyHint":    false,
		"destructiveHint": true,
		"idempotentHint":  true,
		"openWorldHint":   true,
	}
}

func objectSchema(properties map[string]interface{}, required ...string) map[string]interface{} {
	s := map[string]interface{}{
		"type":       "object",
		"properties": properties,
	}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func stringProp(description string) map[string]interface{} {
	return map[string]interface{}{"type": "string", "description": description}
}

func intProp(description string, minimum, maximum int) map[string]interface{} {
	return map[string]interface{}{"type": "integer", "minimum": minimum, "maximum": maximum, "description": description}
}

func tunnelOutputSchema() map[string]interface{} {
	return objectSchema(map[string]interface{}{
		"tunnel_id":    stringProp("Tunnel identifier used by other tools."),
		"url":          stringProp("Public or p2p URL that routes to the local port."),
		"mode":         stringProp("Tunnel mode: 'public' or 'p2p'."),
		"expires_at":   stringProp("Auto-destruct time (RFC3339)."),
		"max_requests": intProp("Auto-close after N requests, 0 when unlimited.", 0, 1<<30),
	})
}

func ListTools() []Tool {
	return []Tool{
		{
			Name:        "expose_local_port",
			Description: "Open an ephemeral tunnel to a local port. Use for temporary webhook ingress; the tunnel auto-expires (ttl_minutes) and can require a shared auth_token. Boundary: only forwards to 127.0.0.1, never rewrites the local app.",
			InputSchema: objectSchema(map[string]interface{}{
				"port":         intProp("Localhost port to expose.", 1, 65535),
				"mode":         map[string]interface{}{"type": "string", "enum": []string{"public", "p2p"}, "default": "public", "description": "'public' for a public webhook URL, 'p2p' for a Tailscale peer URL."},
				"ttl_minutes":  intProp("Auto-destruct minutes.", 1, 60),
				"max_requests": map[string]interface{}{"type": "integer", "minimum": 1, "description": "Auto-close after N requests (optional)."},
				"auth_token":   map[string]interface{}{"type": "string", "description": "Optional shared secret required in the tunnel URL query string (?token=...). Recommended when exposing publicly."},
			}, "port"),
			OutputSchema: tunnelOutputSchema(),
			Annotations:  mutatingAnnotations(),
		},
		{
			Name:        "inspect_traffic",
			Description: "Get captured HTTP requests for a tunnel. Use to debug webhook payloads; returns the most recent matching requests with bodies and timing. Boundary: only sees traffic through the tunnel's inspector ring, never host network state.",
			InputSchema: objectSchema(map[string]interface{}{
				"tunnel_id":     stringProp("Tunnel id from expose_local_port."),
				"limit":         map[string]interface{}{"type": "integer", "minimum": 1, "maximum": 50, "default": 5, "description": "Max requests to return, newest first."},
				"status_filter": map[string]interface{}{"type": "string", "enum": []string{"all", "errors_only"}, "default": "all", "description": "'errors_only' keeps 4xx/5xx responses."},
				"path_contains": stringProp("Filter requests whose path contains this substring."),
				"method":        stringProp("Filter by HTTP method (e.g. POST)."),
				"search":        stringProp("Substring search across path and bodies."),
			}, "tunnel_id"),
			OutputSchema: map[string]interface{}{
				"type": "array",
				"items": objectSchema(map[string]interface{}{
					"request_id":      stringProp("Captured request id, used by replay_request."),
					"timestamp":       stringProp("Capture time (RFC3339)."),
					"method":          stringProp("HTTP method."),
					"path":            stringProp("Request path."),
					"query":           stringProp("Raw query string."),
					"headers":         map[string]interface{}{"type": "object", "description": "Request headers (secrets redacted)."},
					"request_body":    stringProp("Request body (secrets redacted)."),
					"response_status": map[string]interface{}{"type": "integer", "description": "Response status code."},
					"response_body":   stringProp("Response body (secrets redacted)."),
					"duration_ms":     map[string]interface{}{"type": "integer", "description": "Round-trip duration in milliseconds."},
				}),
			},
			Annotations: readOnlyAnnotations(),
		},
		{
			Name:        "replay_request",
			Description: "Replay a captured request to the local app. Use to re-send a webhook after a fix; sends the recorded method/path/headers/body, optionally overriding the body. Boundary: replays exactly one captured request, never arbitrary URLs.",
			InputSchema: objectSchema(map[string]interface{}{
				"tunnel_id":     stringProp("Tunnel id from expose_local_port."),
				"request_id":    stringProp("Request id from inspect_traffic."),
				"override_body": stringProp("Replace the recorded request body."),
			}, "tunnel_id", "request_id"),
			OutputSchema: objectSchema(map[string]interface{}{
				"status_code":      map[string]interface{}{"type": "integer", "description": "Local app response status code."},
				"response_headers": map[string]interface{}{"type": "object", "description": "Response headers."},
				"response_body":    stringProp("Response body (secrets redacted)."),
				"duration_ms":      map[string]interface{}{"type": "integer", "description": "Replay duration in milliseconds."},
			}),
			Annotations: mutatingAnnotations(),
		},
		{
			Name:        "list_tunnels",
			Description: "List active tunnels. Use to discover tunnel ids for inspect_traffic, replay_request, and kill_tunnel. Boundary: read-only view of this process's tunnels, never host network state.",
			InputSchema: objectSchema(map[string]interface{}{}),
			OutputSchema: map[string]interface{}{
				"type": "array",
				"items": objectSchema(map[string]interface{}{
					"tunnel_id":     stringProp("Tunnel identifier."),
					"port":          map[string]interface{}{"type": "integer", "description": "Local port being forwarded."},
					"mode":          stringProp("Tunnel mode: 'public' or 'p2p'."),
					"url":           stringProp("Tunnel URL."),
					"expires_at":    stringProp("Auto-destruct time (RFC3339)."),
					"max_requests":  intProp("Auto-close after N requests, 0 when unlimited.", 0, 1<<30),
				}),
			},
			Annotations: readOnlyAnnotations(),
		},
		{
			Name:        "kill_tunnel",
			Description: "Kill a tunnel by id, or 'all' to stop every active tunnel. Use to cut off ingress immediately; irreversible for that tunnel. Boundary: only affects tunnels owned by this process.",
			InputSchema: objectSchema(map[string]interface{}{
				"tunnel_id": map[string]interface{}{"type": "string", "description": "Tunnel id from expose_local_port, or \"all\" to stop every active tunnel."},
			}, "tunnel_id"),
			OutputSchema: objectSchema(map[string]interface{}{
				"killed": stringProp("Tunnel id that was killed, or 'all'."),
			}),
			Annotations: destructiveAnnotations(),
		},
		{
			Name:        "save_tunnel_profile",
			Description: "Save a named reusable tunnel profile. Use to make expose_from_profile repeatable; profiles persist on disk. Boundary: stores config only, opens nothing.",
			InputSchema: objectSchema(map[string]interface{}{
				"name":         stringProp("Profile name."),
				"port":         intProp("Localhost port to expose.", 1, 65535),
				"mode":         map[string]interface{}{"type": "string", "enum": []string{"public", "p2p"}, "description": "'public' or 'p2p'."},
				"ttl_minutes":  intProp("Auto-destruct minutes.", 1, 60),
				"max_requests": map[string]interface{}{"type": "integer", "minimum": 1, "description": "Auto-close after N requests."},
				"auth_token":   stringProp("Optional shared secret required in the tunnel URL query string."),
			}, "name", "port"),
			OutputSchema: objectSchema(map[string]interface{}{
				"name": stringProp("Saved profile name."),
			}),
			Annotations: mutatingAnnotations(),
		},
		{
			Name:        "list_tunnel_profiles",
			Description: "List saved tunnel profiles. Use to discover names for get_tunnel_profile and expose_from_profile. Boundary: read-only view of the profile store.",
			InputSchema: objectSchema(map[string]interface{}{}),
			OutputSchema: map[string]interface{}{
				"type": "array",
				"items": objectSchema(map[string]interface{}{
					"name":         stringProp("Profile name."),
					"port":         map[string]interface{}{"type": "integer", "description": "Local port."},
					"mode":         stringProp("Tunnel mode: 'public' or 'p2p'."),
					"ttl_minutes":  map[string]interface{}{"type": "integer", "description": "Auto-destruct minutes."},
					"max_requests": map[string]interface{}{"type": "integer", "description": "Auto-close after N requests."},
					"auth_token":   stringProp("Shared secret (present when configured)."),
				}),
			},
			Annotations: readOnlyAnnotations(),
		},
		{
			Name:        "get_tunnel_profile",
			Description: "Get a saved tunnel profile by name. Use to inspect a profile before expose_from_profile. Boundary: read-only.",
			InputSchema: objectSchema(map[string]interface{}{
				"name": stringProp("Profile name."),
			}, "name"),
			OutputSchema: objectSchema(map[string]interface{}{
				"name":         stringProp("Profile name."),
				"port":         map[string]interface{}{"type": "integer", "description": "Local port."},
				"mode":         stringProp("Tunnel mode: 'public' or 'p2p'."),
				"ttl_minutes":  map[string]interface{}{"type": "integer", "description": "Auto-destruct minutes."},
				"max_requests": map[string]interface{}{"type": "integer", "description": "Auto-close after N requests."},
				"auth_token":   stringProp("Shared secret (present when configured)."),
			}),
			Annotations: readOnlyAnnotations(),
		},
		{
			Name:        "delete_tunnel_profile",
			Description: "Delete a saved tunnel profile by name. Use to remove stale profiles; irreversible. Boundary: does not touch active tunnels.",
			InputSchema: objectSchema(map[string]interface{}{
				"name": stringProp("Profile name."),
			}, "name"),
			OutputSchema: objectSchema(map[string]interface{}{
				"deleted": stringProp("Profile name that was deleted."),
			}),
			Annotations: destructiveAnnotations(),
		},
		{
			Name:        "expose_from_profile",
			Description: "Open a tunnel from a saved profile, with optional overrides. Use for repeatable ingress; equivalent to expose_local_port with stored settings. Boundary: only forwards to 127.0.0.1.",
			InputSchema: objectSchema(map[string]interface{}{
				"name":         stringProp("Profile name from list_tunnel_profiles."),
				"ttl_minutes":  intProp("Override auto-destruct minutes.", 1, 60),
				"max_requests": map[string]interface{}{"type": "integer", "minimum": 1, "description": "Override auto-close after N requests."},
				"auth_token":   stringProp("Override shared secret required in the tunnel URL query string."),
			}, "name"),
			OutputSchema: tunnelOutputSchema(),
			Annotations:  mutatingAnnotations(),
		},
	}
}