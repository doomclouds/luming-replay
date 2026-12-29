package handoff

import (
	"bufio"
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"time"

	"github.com/doomclouds/luming-replay/internal/locales"
)

const (
	protocolVersion  = "2025-11-25"
	statelessVersion = "2026-07-28"
	summaryTool      = "replay_summary"
	frameTool        = "replay_frame"
)

type request struct {
	Version string         `json:"jsonrpc"`
	ID      jsontext.Value `json:"id"`
	Method  string         `json:"method"`
	Params  jsontext.Value `json:"params"`
}

type response struct {
	Version string         `json:"jsonrpc"`
	ID      jsontext.Value `json:"id"`
	Result  any            `json:"result,omitzero"`
	Error   *rpcError      `json:"error,omitzero"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type server struct {
	data        snapshot
	initialized bool
	ready       bool
}

func Serve(dir string, r io.Reader, w io.Writer) error {
	if err := locales.Check(); err != nil {
		return err
	}
	data, err := readPackage(dir)
	if err != nil {
		return err
	}
	service := server{data: data}
	input := bufio.NewScanner(r)
	input.Buffer(nil, 64<<10)
	for input.Scan() {
		reply := service.handle(input.Bytes())
		if reply != nil {
			if err := json.MarshalWrite(w, reply); err != nil {
				return err
			}
			if _, err := io.WriteString(w, "\n"); err != nil {
				return err
			}
		}
	}
	return input.Err()
}

func (s *server) handle(line []byte) *response {
	reply := &response{Version: "2.0", ID: jsontext.Value("null")}
	if !jsontext.Value(line).IsValid() {
		reply.Error = &rpcError{-32700, "Parse error"}
		return reply
	}
	var req request
	if err := json.Unmarshal(line, &req); err != nil || req.Version != "2.0" || req.Method == "" {
		reply.Error = &rpcError{-32600, "Invalid request"}
		return reply
	}
	if req.ID == nil {
		if s.initialized && req.Method == "notifications/initialized" {
			s.ready = true
		}
		return nil
	}
	if req.ID.Kind() != '"' && req.ID.Kind() != '0' {
		reply.Error = &rpcError{-32600, "Invalid request ID"}
		return reply
	}
	reply.ID = req.ID
	reply.Result, reply.Error = s.dispatch(req)
	return reply
}

func (s *server) dispatch(req request) (any, *rpcError) {
	var meta struct {
		Data struct {
			Version string `json:"io.modelcontextprotocol/protocolVersion"`
		} `json:"_meta"`
	}
	if req.Params != nil && json.Unmarshal(req.Params, &meta) != nil {
		return nil, &rpcError{-32602, "Invalid parameters"}
	}
	if meta.Data.Version == statelessVersion {
		return s.current(req)
	}
	switch req.Method {
	case "initialize":
		return s.initialize(req.Params)
	case "ping":
		return map[string]any{}, nil
	}
	if !s.ready {
		return nil, &rpcError{-32002, "Server not initialized"}
	}
	return s.tools(req)
}

func (s *server) current(req request) (any, *rpcError) {
	result := map[string]any{"_meta": map[string]any{"io.modelcontextprotocol/serverInfo": serverInfo()}}
	if req.Method == "ping" {
		return result, nil
	}
	data, err := s.tools(req)
	if err != nil {
		return nil, err
	}
	result["resultType"] = "complete"
	for key, value := range data {
		result[key] = value
	}
	return result, nil
}

func (s *server) tools(req request) (map[string]any, *rpcError) {
	switch req.Method {
	case "tools/list":
		return s.data.tools(), nil
	case "tools/call":
		return s.data.call(req.Params)
	default:
		return nil, &rpcError{-32601, "Method not found"}
	}
}

func serverInfo() map[string]string {
	return map[string]string{"name": "luming-replay", "version": "1.0.0"}
}

func (s *server) initialize(params jsontext.Value) (any, *rpcError) {
	var init struct {
		Version string `json:"protocolVersion"`
	}
	if s.initialized || json.Unmarshal(params, &init) != nil || init.Version == "" {
		return nil, &rpcError{-32602, "Invalid initialization"}
	}
	version := protocolVersion
	switch init.Version {
	case "2024-11-05", "2025-03-26", "2025-06-18":
		version = init.Version
	}
	s.initialized = true
	return map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo":      serverInfo(),
		"instructions":    locales.In(s.data.evidence.Locale).Text(locales.HandoffWarning),
	}, nil
}

type tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema map[string]any  `json:"inputSchema"`
	Annotations map[string]bool `json:"annotations"`
}

func (data snapshot) tools() map[string]any {
	text := locales.In(data.evidence.Locale)
	empty := map[string]any{"type": "object", "additionalProperties": false, "properties": map[string]any{}}
	frame := map[string]any{
		"type": "object", "additionalProperties": false,
		"properties": map[string]any{
			"index": map[string]any{"type": "integer", "minimum": 1, "maximum": len(data.images)},
		},
		"required": []string{"index"},
	}
	hints := map[string]bool{"readOnlyHint": true, "openWorldHint": false}
	return map[string]any{"tools": []tool{
		{summaryTool, text.Text(locales.HandoffSummaryTool), empty, hints},
		{frameTool, text.Text(locales.HandoffFrameTool), frame, hints},
	}}
}

func (data snapshot) call(params jsontext.Value) (map[string]any, *rpcError) {
	var call struct {
		Meta      jsontext.Value `json:"_meta"`
		Name      string         `json:"name"`
		Arguments jsontext.Value `json:"arguments"`
	}
	invalid := &rpcError{-32602, "Invalid tool or arguments"}
	if json.Unmarshal(params, &call, json.RejectUnknownMembers(true)) != nil {
		return nil, invalid
	}
	switch call.Name {
	case summaryTool:
		if !emptyArgs(call.Arguments) {
			return nil, invalid
		}
		return map[string]any{"content": []map[string]string{{"type": "text", "text": data.summary}}}, nil
	case frameTool:
		var args struct {
			Index int `json:"index"`
		}
		if json.Unmarshal(call.Arguments, &args, json.RejectUnknownMembers(true)) != nil ||
			args.Index < 1 || args.Index > len(data.images) {
			return nil, invalid
		}
		return data.frame(args.Index), nil
	default:
		return nil, invalid
	}
}

func emptyArgs(args jsontext.Value) bool {
	var empty struct{}
	return args == nil || args.Kind() == '{' && json.Unmarshal(args, &empty, json.RejectUnknownMembers(true)) == nil
}

func (data snapshot) frame(index int) map[string]any {
	at := time.Duration(data.evidence.Frames[index-1].TimeNS)
	warning := locales.In(data.evidence.Locale).Text(locales.HandoffWarning)
	return map[string]any{"content": []map[string]string{
		{"type": "text", "text": warning + at.String()},
		{"type": "image", "mimeType": "image/jpeg", "data": base64.StdEncoding.EncodeToString(data.images[index-1])},
	}}
}
