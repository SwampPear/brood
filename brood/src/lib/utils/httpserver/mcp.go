package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
)

// The versions of the Model Context Protocol this server speaks, newest first. A client is answered in the one it asks for when it is one of these, and in the newest otherwise.
var mcpVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

// JSON-RPC's codes for a request that could not be answered.
const (
	rpcParseError    = -32700
	rpcNoSuchMethod  = -32601
	rpcInvalidParams = -32602
)

// A tool an MCP client may call.
type Tool struct {
	Name        string
	Description string
	Arguments   []ToolArgument
}

// One argument of a tool.
type ToolArgument struct {
	Name        string
	Type        string // string, integer or boolean
	Description string
	Optional    bool
}

// The tools one MCP client is offered, and what runs them.
type Tools struct {
	Server  string // the server's name
	Version string
	Offered []Tool
	Call    func(ctx context.Context, tool string, arguments json.RawMessage) (string, error) // runs an offered tool with its arguments as JSON, and returns what it says
}

// A JSON-RPC message from a client.
type rpcRequest struct {
	ID     json.RawMessage `json:"id"` // none for a notification, which is not answered
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

// Why a JSON-RPC request was not answered.
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// A JSON-RPC answer.
type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// Serves the tools the method returns for what the path holds for the parameter, as an MCP server over streamable HTTP that keeps no session and answers each request with JSON. No page gets in: a page always sends an Origin, and an agent never does.
func MCPFor(parameter string, method func(string) (Tools, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// refuse a page, and anything but a message
		if _, isPage := r.Header["Origin"]; isPage {
			refuse(w, http.StatusForbidden, errors.New("this page cannot reach brood's tools"))
			return
		}
		tools, err := method(r.PathValue(parameter))
		if err != nil {
			refuse(w, statusOf(err), err)
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			refuse(w, http.StatusMethodNotAllowed, errors.New("brood's tools take only a POST"))
			return
		}

		// read the message
		var request rpcRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			sendRPC(w, http.StatusBadRequest, rpcResponse{ID: json.RawMessage("null"), Error: &rpcError{Code: rpcParseError, Message: "the request body is not one JSON-RPC message"}})
			return
		}
		if request.ID == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}

		// answer it
		result, refusal := tools.answer(r.Context(), request)
		sendRPC(w, http.StatusOK, rpcResponse{ID: request.ID, Result: result, Error: refusal})
	}
}

// Sends a JSON-RPC answer.
func sendRPC(w http.ResponseWriter, status int, response rpcResponse) {
	response.JSONRPC = "2.0"
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(response)
}

// Returns the answer to a request, or why it has none.
func (t Tools) answer(ctx context.Context, request rpcRequest) (any, *rpcError) {
	switch request.Method {
	case "initialize":
		return t.initialize(request.Params), nil
	case "ping":
		return struct{}{}, nil
	case "tools/list":
		return map[string]any{"tools": t.listed()}, nil
	case "tools/call":
		return t.call(ctx, request.Params)
	}

	return nil, &rpcError{Code: rpcNoSuchMethod, Message: "brood's tools have no method " + request.Method}
}

// Returns what the server is and what it can do, in the version of the protocol the client asked for.
func (t Tools) initialize(params json.RawMessage) any {
	// choose the version
	var asked struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	_ = json.Unmarshal(params, &asked)
	version := mcpVersions[0]
	if slices.Contains(mcpVersions, asked.ProtocolVersion) {
		version = asked.ProtocolVersion
	}

	return map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{"tools": struct{}{}},
		"serverInfo":      map[string]string{"name": t.Server, "version": t.Version},
	}
}

// Returns each tool as a client is told of it, with its arguments as a JSON schema.
func (t Tools) listed() []map[string]any {
	listed := []map[string]any{}
	for _, tool := range t.Offered {
		properties := map[string]any{}
		required := []string{}
		for _, argument := range tool.Arguments {
			properties[argument.Name] = map[string]string{"type": argument.Type, "description": argument.Description}
			if !argument.Optional {
				required = append(required, argument.Name)
			}
		}
		schema := map[string]any{"type": "object", "properties": properties, "required": required}
		listed = append(listed, map[string]any{"name": tool.Name, "description": tool.Description, "inputSchema": schema})
	}

	return listed
}

// Runs the tool a client calls, and returns what it said, or its refusal as the tool's own answer, which the client's model reads.
func (t Tools) call(ctx context.Context, params json.RawMessage) (any, *rpcError) {
	// find the tool
	var called struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &called); err != nil {
		return nil, &rpcError{Code: rpcInvalidParams, Message: "a tool is called with its name and its arguments"}
	}
	if !slices.ContainsFunc(t.Offered, func(tool Tool) bool { return tool.Name == called.Name }) {
		return nil, &rpcError{Code: rpcInvalidParams, Message: "brood has no tool " + called.Name}
	}

	// run it
	said, err := t.Call(ctx, called.Name, called.Arguments)
	if err != nil {
		said = err.Error()
	}

	return map[string]any{"content": []map[string]string{{"type": "text", "text": said}}, "isError": err != nil}, nil
}
