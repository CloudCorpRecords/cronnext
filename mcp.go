package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Minimal MCP server over stdio (JSON-RPC 2.0), standard library only.
// Exposes the same operations as the CLI: cron_next, cron_validate,
// cron_explain.

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

var toolDefs = []map[string]any{
	{
		"name":        "cron_next",
		"description": "List the next run times of a cron expression after a reference time.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"expression": map[string]any{"type": "string", "description": "Cron expression (5 fields) or @descriptor."},
				"from":       map[string]any{"type": "string", "description": "Reference time in RFC3339 format."},
				"count":      map[string]any{"type": "integer", "description": "How many run times to return (default 1)."},
			},
			"required": []string{"expression", "from"},
		},
	},
	{
		"name":        "cron_validate",
		"description": "Check whether a cron expression parses and can fire.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"expression": map[string]any{"type": "string", "description": "Cron expression (5 fields) or @descriptor."},
			},
			"required": []string{"expression"},
		},
	},
	{
		"name":        "cron_explain",
		"description": "Explain a cron expression in plain English.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"expression": map[string]any{"type": "string", "description": "Cron expression (5 fields) or @descriptor."},
			},
			"required": []string{"expression"},
		},
	},
}

func serveMCP() error {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(os.Stdout)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal(line, &req); err != nil {
			continue
		}
		resp := handleRPC(&req)
		if resp != nil {
			if err := enc.Encode(resp); err != nil {
				return err
			}
		}
	}
	return sc.Err()
}

func handleRPC(req *rpcRequest) *rpcResponse {
	switch req.Method {
	case "initialize":
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "cronnext", "version": "0.1.0"},
		}}
	case "notifications/initialized", "notifications/cancelled":
		return nil
	case "ping":
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": toolDefs}}
	case "tools/call":
		return handleToolCall(req)
	default:
		if len(req.ID) == 0 {
			return nil
		}
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32601, Message: "method not found: " + req.Method}}
	}
}

func toolResult(id json.RawMessage, text string, isErr bool) *rpcResponse {
	return &rpcResponse{JSONRPC: "2.0", ID: id, Result: map[string]any{
		"content": []map[string]any{{"type": "text", "text": text}},
		"isError": isErr,
	}}
}

func handleToolCall(req *rpcRequest) *rpcResponse {
	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "invalid params"}}
	}
	var args struct {
		Expression string `json:"expression"`
		From       string `json:"from"`
		Count      int    `json:"count"`
	}
	_ = json.Unmarshal(params.Arguments, &args)

	switch params.Name {
	case "cron_next":
		s, err := Parse(args.Expression)
		if err != nil {
			return toolResult(req.ID, err.Error(), true)
		}
		from, err := time.Parse(time.RFC3339, args.From)
		if err != nil {
			return toolResult(req.ID, "from must be RFC3339: "+err.Error(), true)
		}
		n := args.Count
		if n < 1 {
			n = 1
		}
		times, err := s.NextN(from, n)
		if err != nil {
			return toolResult(req.ID, err.Error(), true)
		}
		strs := make([]string, len(times))
		for i, t := range times {
			strs[i] = t.Format(time.RFC3339)
		}
		out, _ := json.Marshal(map[string]any{"next": strs})
		return toolResult(req.ID, string(out), false)
	case "cron_validate":
		if _, err := Parse(args.Expression); err != nil {
			return toolResult(req.ID, fmt.Sprintf(`{"valid":false,"error":%q}`, err.Error()), false)
		}
		return toolResult(req.ID, `{"valid":true}`, false)
	case "cron_explain":
		s, err := Parse(args.Expression)
		if err != nil {
			return toolResult(req.ID, err.Error(), true)
		}
		return toolResult(req.ID, s.Explain(), false)
	default:
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "unknown tool: " + params.Name}}
	}
}
