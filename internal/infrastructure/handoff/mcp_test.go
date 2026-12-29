package handoff_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/doomclouds/luming-replay/internal/infrastructure/handoff"
)

type reply struct {
	Version string `json:"jsonrpc"`
	ID      any    `json:"id"`
	Error   struct {
		Code int `json:"code"`
	} `json:"error"`
	Result struct {
		Protocol   string `json:"protocolVersion"`
		ResultType string `json:"resultType"`
		Tools      []struct {
			Name        string          `json:"name"`
			Annotations map[string]bool `json:"annotations"`
		} `json:"tools"`
		Content []map[string]string `json:"content"`
	} `json:"result"`
}

func exchange(t *testing.T, dir string, requests ...string) []reply {
	t.Helper()
	const init = `{"jsonrpc":"2.0","method":"initialize","id":1,"params":{"protocolVersion":"2025-11-25",` +
		`"clientInfo":{"name":"test","version":"1"},"capabilities":{}}}` + "\n" +
		`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n"
	var output bytes.Buffer
	input := strings.NewReader(init + strings.Join(requests, "\n") + "\n")
	if err := handoff.Serve(dir, input, &output); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(output.String(), "\n"), "\n")
	if len(lines) != len(requests)+1 {
		t.Fatal("unexpected response count", len(lines))
	}
	responses := make([]reply, len(lines))
	for i, line := range lines {
		if err := json.Unmarshal([]byte(line), &responses[i]); err != nil || responses[i].Version != "2.0" {
			t.Fatal("invalid JSON-RPC", err)
		}
	}
	if responses[0].Result.Protocol != "2025-11-25" {
		t.Fatal(responses[0])
	}
	return responses[1:]
}

func TestMCPReadOnly(t *testing.T) {
	clip := sample()
	result := bundle(t, t.TempDir(), &recorder{}, clip, "en")
	const call = `{"jsonrpc":"2.0","id":"call","method":"tools/call","params":`
	responses := exchange(t, result.Dir,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		call+`{"name":"replay_summary","arguments":{}}}`,
		call+`{"name":"replay_frame","arguments":{"index":1}}}`,
		call+`{"name":"replay_frame","arguments":{"index":1,"path":"../secret"}}}`,
		call+`{"name":"replay_frame","arguments":{"index":0}}}`,
		call+`{"name":"replay_frame","arguments":{"index":6}}}`,
		call+`{"name":"write","arguments":{}}}`)
	tools := responses[0].Result.Tools
	if len(tools) != 2 || !tools[0].Annotations["readOnlyHint"] || !tools[1].Annotations["readOnlyHint"] {
		t.Fatal(tools)
	}
	checkContents(t, result.Dir, responses[1], responses[2])
	for _, bad := range responses[3:] {
		if bad.Error.Code != -32602 || len(bad.Result.Content) != 0 {
			t.Fatal(bad)
		}
	}
}

func checkContents(t *testing.T, dir string, summary, frame reply) {
	t.Helper()
	messages := summary.Result.Content
	if summary.ID != "call" || len(messages) != 1 || messages[0]["text"] != read(t, dir, "question.txt") {
		t.Fatal(messages)
	}
	content := frame.Result.Content
	if len(content) != 2 || content[1]["mimeType"] != "image/jpeg" {
		t.Fatal("missing image")
	}
	image, err := base64.StdEncoding.DecodeString(content[1]["data"])
	if err != nil || string(image) != read(t, dir, "frame-1.jpg") {
		t.Fatal("wrong frame", err)
	}
}

func TestMCPStateless(t *testing.T) {
	result := bundle(t, t.TempDir(), &recorder{}, sample(), "en")
	const prefix = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"_meta":{` +
		`"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}},`
	req := prefix + `"name":"replay_summary","arguments":{}}}` + "\n"
	var output bytes.Buffer
	if err := handoff.Serve(result.Dir, strings.NewReader(req), &output); err != nil {
		t.Fatal(err)
	}
	var response reply
	if err := json.Unmarshal(output.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Result.ResultType != "complete" || len(response.Result.Content) != 1 {
		t.Fatal(response)
	}
}

func TestMCPPing(t *testing.T) {
	result := bundle(t, t.TempDir(), &recorder{}, sample(), "en")
	responses := exchange(t, result.Dir, `{"jsonrpc":"2.0","id":"ping","method":"ping"}`)
	if responses[0].ID != "ping" || responses[0].Error.Code != 0 {
		t.Fatal(responses)
	}
}

func TestMCPRejectsChangedSummary(t *testing.T) {
	result := bundle(t, t.TempDir(), &recorder{}, sample(), "zh-Hans")
	question := read(t, result.Dir, "question.txt")
	changed := strings.Replace(question, "问题", "提问", 1)
	if changed == question {
		t.Fatal("expected a localized question heading")
	}
	if err := os.WriteFile(filepath.Join(result.Dir, "question.txt"), []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := handoff.Serve(result.Dir, strings.NewReader(""), &output); err == nil || output.Len() != 0 {
		t.Fatal("accepted a summary different from the current translation")
	}
}

func TestMCPInvalidPackage(t *testing.T) {
	parent := t.TempDir()
	clip := sample()
	result := bundle(t, parent, &recorder{}, clip, "en")
	for _, dir := range []string{"", parent, ".."} {
		if err := handoff.Serve(dir, strings.NewReader(""), &bytes.Buffer{}); err == nil {
			t.Fatal("accepted wrong directory")
		}
	}
	frame := filepath.Join(result.Dir, "frame-1.jpg")
	if err := os.WriteFile(frame, []byte("invalid image"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := handoff.Serve(result.Dir, strings.NewReader(""), &bytes.Buffer{}); err == nil {
		t.Fatal("accepted invalid image")
	}
}
