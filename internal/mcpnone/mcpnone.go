// Package mcpnone is an MCP stdio server with no tools. It gives personal
// sandboxes a static MCP set, since an empty --static-mcp falls back to dynamic mode.
package mcpnone

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
)

const defaultProtocol = "2025-06-18"

type request struct {
	ID     *json.RawMessage `json:"id"`
	Method string           `json:"method"`
	Params struct {
		ProtocolVersion string `json:"protocolVersion"`
	} `json:"params"`
}

type response struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id"`
	Result  any              `json:"result,omitempty"`
	Error   *rpcError        `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Serve answers one JSON-RPC message per line until r is closed. Notifications and malformed lines get no reply.
func Serve(r io.Reader, w io.Writer) error {
	in := bufio.NewReader(r)
	enc := json.NewEncoder(w)
	for {
		line, err := in.ReadBytes('\n')
		if len(line) > 0 {
			if resp, ok := handle(line); ok {
				if err := enc.Encode(resp); err != nil {
					return err
				}
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func handle(line []byte) (response, bool) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(line, &fields) != nil {
		return response{}, false
	}
	if _, ok := fields["id"]; !ok {
		return response{}, false
	}
	var req request
	if json.Unmarshal(line, &req) != nil {
		return response{}, false
	}
	if req.ID == nil {
		null := json.RawMessage("null")
		req.ID = &null
	}
	resp := response{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		proto := req.Params.ProtocolVersion
		if proto == "" {
			proto = defaultProtocol
		}
		resp.Result = map[string]any{
			"protocolVersion": proto,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "none", "version": "1.0.0"},
		}
	case "ping":
		resp.Result = map[string]any{}
	case "tools/list":
		resp.Result = map[string]any{"tools": []any{}}
	default:
		resp.Error = &rpcError{Code: -32601, Message: "method not found"}
	}
	return resp, true
}
