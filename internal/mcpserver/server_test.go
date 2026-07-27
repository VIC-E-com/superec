package mcpserver

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	superec "github.com/VIC-E-com/superec"
)

func mcpFixture(t *testing.T) string {
	t.Helper()
	document, err := superec.NewWorkspaceDocument(superec.WorkspaceInput{
		Name: "MCP fixture", SuggestedRootName: "mcp",
	}, superec.Graph{
		Resources: []superec.Resource{
			{ID: "superec:service:a", Kind: "service", Name: "Service A"},
			{ID: "superec:service:b", Kind: "service", Name: "Service B"},
		},
		Relationships: []superec.Relationship{
			{From: "superec:service:a", To: "superec:service:b", Type: "depends-on", State: "resolved"},
		},
		Findings: []superec.Finding{
			{ID: "finding:f1", Category: "missing-lock-coverage", Severity: "medium", Status: "open",
				Confidence: "high", Title: "Unlocked", Subjects: []string{"superec:service:a"}},
		},
	}, superec.BuildOptions{
		CreatedAt: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "MCP tests", Version: "0.1.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := superec.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "fixture.superec")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func newTestServer(t *testing.T, files ...string) *Server {
	t.Helper()
	server, err := New(files, "test")
	if err != nil {
		t.Fatal(err)
	}
	return server
}

// runSession feeds raw request lines and parses the response frames.
func runSession(t *testing.T, server *Server, requests []string) []map[string]any {
	t.Helper()
	var stdout bytes.Buffer
	input := strings.Join(requests, "\n") + "\n"
	if err := server.Serve(strings.NewReader(input), &stdout); err != nil {
		t.Fatal(err)
	}
	responses := []map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(stdout.String()), "\n") {
		if line == "" {
			continue
		}
		var message map[string]any
		if err := json.Unmarshal([]byte(line), &message); err != nil {
			t.Fatalf("response is not JSON: %q", line)
		}
		responses = append(responses, message)
	}
	return responses
}

func toolEnvelope(t *testing.T, response map[string]any) map[string]any {
	t.Helper()
	result, ok := response["result"].(map[string]any)
	if !ok {
		t.Fatalf("no result: %#v", response)
	}
	content, ok := result["content"].([]any)
	if !ok || len(content) != 1 {
		t.Fatalf("no content: %#v", result)
	}
	text, ok := content[0].(map[string]any)["text"].(string)
	if !ok {
		t.Fatalf("no text: %#v", content[0])
	}
	var envelope map[string]any
	if err := json.Unmarshal([]byte(text), &envelope); err != nil {
		t.Fatalf("envelope is not JSON: %q", text)
	}
	if envelope["contentTrust"] != superec.ContentTrustRule {
		t.Fatalf("contentTrust missing: %#v", envelope)
	}
	return envelope
}

func callRequest(id int, name string, arguments map[string]any) string {
	request := map[string]any{
		"jsonrpc": "2.0", "id": id, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": arguments},
	}
	data, err := json.Marshal(request)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func TestNew(t *testing.T) {
	if _, err := New(nil, "test"); err == nil {
		t.Fatal("empty allowlist accepted")
	}
	if _, err := New([]string{""}, "test"); err == nil {
		t.Fatal("empty file accepted")
	}
	server := newTestServer(t, "b.superec", "a.superec", "b.superec")
	if len(server.Allowlist()) != 2 || server.Allowlist()[0] != "a.superec" {
		t.Fatalf("allowlist = %#v", server.Allowlist())
	}
	server.Allowlist()[0] = "mutated"
	if server.Allowlist()[0] != "a.superec" {
		t.Fatal("allowlist is not copy-protected")
	}
	if server.version != "test" {
		t.Fatalf("version = %q", server.version)
	}
	dev, err := New([]string{"a.superec"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if dev.version != "dev" {
		t.Fatalf("version = %q", dev.version)
	}
}

func TestProtocolSession(t *testing.T) {
	path := mcpFixture(t)
	server := newTestServer(t, path)
	responses := runSession(t, server, []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"initialize"}`,
		`{"jsonrpc":"2.0","id":3,"method":"initialize","params":{"protocolVersion":"1999-01-01"}}`,
		`{"jsonrpc":"2.0","id":4,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":null,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":6,"method":"resources/list"}`,
	})
	if len(responses) != 6 {
		t.Fatalf("responses = %d, want 6 (notifications unanswered)", len(responses))
	}
	first := responses[0]["result"].(map[string]any)
	if first["protocolVersion"] != "2025-03-26" {
		t.Fatalf("supported client version not echoed: %#v", first)
	}
	instructions, _ := first["instructions"].(string)
	if !strings.Contains(instructions, "untrusted data") {
		t.Fatalf("trust instructions missing: %#v", first)
	}
	if responses[1]["result"].(map[string]any)["protocolVersion"] != ProtocolVersion ||
		responses[2]["result"].(map[string]any)["protocolVersion"] != ProtocolVersion {
		t.Fatalf("version negotiation wrong: %#v", responses[1:3])
	}
	tools := responses[4]["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 5 {
		t.Fatalf("tools = %d", len(tools))
	}
	for _, raw := range tools {
		tool := raw.(map[string]any)
		if tool["name"] == "" || tool["description"] == "" || tool["inputSchema"] == nil {
			t.Fatalf("incomplete tool definition: %#v", tool)
		}
	}
	rpcErr := responses[5]["error"].(map[string]any)
	if rpcErr["code"].(float64) != codeMethodNotFound {
		t.Fatalf("unknown method error = %#v", rpcErr)
	}
}

func TestProtocolFramingErrors(t *testing.T) {
	server := newTestServer(t, "a.superec")
	oversized := `{"jsonrpc":"2.0","id":1,"method":"ping","padding":"` + strings.Repeat("x", maxMessageBytes) + `"}`
	responses := runSession(t, server, []string{
		`{invalid json`,
		`[{"jsonrpc":"2.0","id":1,"method":"ping"}]`,
		`{"jsonrpc":"1.0","id":2,"method":"ping"}`,
		`{"jsonrpc":2.0,"id":5,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":3}`,
		oversized,
		`{"jsonrpc":"2.0","id":4,"method":"ping"}`,
	})
	if len(responses) != 7 {
		t.Fatalf("responses = %d, want 7", len(responses))
	}
	codes := []float64{codeParseError, codeInvalidRequest, codeInvalidRequest, codeInvalidRequest, codeInvalidRequest, codeInvalidRequest}
	for index, response := range responses[:6] {
		rpcErr, ok := response["error"].(map[string]any)
		if !ok || rpcErr["code"].(float64) != codes[index] {
			t.Fatalf("response %d = %#v, want code %v", index, response, codes[index])
		}
	}
	if responses[6]["result"] == nil {
		t.Fatal("server did not continue after an oversized message")
	}
}

func TestToolCalls(t *testing.T) {
	path := mcpFixture(t)
	server := newTestServer(t, path)
	responses := runSession(t, server, []string{
		callRequest(1, "superec_inspect", map[string]any{"file": path}),
		callRequest(2, "superec_validate", map[string]any{"file": path}),
		callRequest(3, "superec_query", map[string]any{"file": path, "kind": "node", "id": "superec:service:a"}),
		callRequest(4, "superec_query", map[string]any{
			"file": path, "kind": "blast-radius", "from": "superec:service:b",
			"states": []string{"resolved"}, "maxDepth": 2,
		}),
		callRequest(5, "superec_context", map[string]any{"file": path}),
		callRequest(6, "superec_context", map[string]any{"file": path, "format": "json", "sections": []string{"findings"}}),
		callRequest(7, "superec_diagram_report", map[string]any{"file": path, "detail": "overview"}),
	})
	if len(responses) != 7 {
		t.Fatalf("responses = %d", len(responses))
	}
	inspect := toolEnvelope(t, responses[0])["result"].(map[string]any)
	if inspect["valid"] != true || inspect["workspaceName"] != "MCP fixture" {
		t.Fatalf("inspect = %#v", inspect)
	}
	validate := toolEnvelope(t, responses[1])["result"].(map[string]any)
	if validate["valid"] != true || !strings.HasPrefix(validate["digest"].(string), "sha256:") {
		t.Fatalf("validate = %#v", validate)
	}
	node := toolEnvelope(t, responses[2])["result"].(map[string]any)
	if node["reportFormat"] != "superec-query-report/0" || node["node"].(map[string]any)["untrustedName"] != "Service A" {
		t.Fatalf("query node = %#v", node)
	}
	blast := toolEnvelope(t, responses[3])["result"].(map[string]any)
	if blast["reportFormat"] != "superec-query-report/0" || len(blast["results"].([]any)) != 1 {
		t.Fatalf("blast radius = %#v", blast)
	}
	markdown := toolEnvelope(t, responses[4])["result"].(map[string]any)
	if !strings.Contains(markdown["pack"].(string), "<!-- superec-context-pack/0") {
		t.Fatalf("markdown pack = %#v", markdown)
	}
	jsonPack := toolEnvelope(t, responses[5])["result"].(map[string]any)
	pack := jsonPack["pack"].(map[string]any)
	if pack["packFormat"] != "superec-context-pack/0" || pack["workspace"] != nil {
		t.Fatalf("json pack = %#v", pack)
	}
	diagram := toolEnvelope(t, responses[6])["result"].(map[string]any)
	if diagram["reportFormat"] != "superec-diagram-report/0" || diagram["producedDetail"] != "overview" {
		t.Fatalf("diagram report = %#v", diagram)
	}
}

func TestToolCallErrors(t *testing.T) {
	path := mcpFixture(t)
	other := filepath.Join(t.TempDir(), "other.superec")
	if err := os.WriteFile(other, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	server := newTestServer(t, path)
	responses := runSession(t, server, []string{
		callRequest(1, "superec_inspect", map[string]any{"file": other}),
		callRequest(2, "superec_inspect", map[string]any{}),
		callRequest(3, "superec_inspect", map[string]any{"file": path, "extra": true}),
		callRequest(4, "superec_inspect", map[string]any{"file": other}),
		callRequest(5, "superec_query", map[string]any{"file": path, "kind": "frobnicate"}),
		callRequest(6, "superec_context", map[string]any{"file": path, "sections": []string{"graph"}}),
		callRequest(7, "superec_context", map[string]any{"file": path, "budgetBytes": 10}),
		callRequest(8, "superec_diagram_report", map[string]any{"file": path, "detail": "graphviz"}),
		callRequest(9, "nope_tool", map[string]any{"file": path}),
		callRequest(10, "superec_validate", map[string]any{"file": other}),
		`{"jsonrpc":"2.0","id":11,"method":"tools/call","params":{"name":"superec_inspect"}}`,
		`{"jsonrpc":"2.0","id":12,"method":"tools/call","params":{"arguments":{}}}`,
		`{"jsonrpc":"2.0","id":13,"method":"tools/call","params":"broken"}`,
	})
	if len(responses) != 13 {
		t.Fatalf("responses = %d", len(responses))
	}
	for index, response := range responses[:9] {
		result := response["result"].(map[string]any)
		if result["isError"] != true {
			t.Fatalf("response %d is not an error: %#v", index, response)
		}
	}
	for _, index := range []int{10, 11, 12} {
		if responses[index]["result"].(map[string]any)["isError"] != true {
			t.Fatalf("response %d is not an error: %#v", index, responses[index])
		}
	}
	envelope := toolEnvelope(t, responses[0])
	if !strings.Contains(envelope["result"].(map[string]any)["error"].(string), "not in the server allowlist") {
		t.Fatalf("allowlist error = %#v", envelope)
	}
	if !strings.Contains(toolEnvelope(t, responses[1])["result"].(map[string]any)["error"].(string), `"file" is required`) {
		t.Fatalf("missing file error = %#v", responses[1])
	}
	if !strings.Contains(toolEnvelope(t, responses[2])["result"].(map[string]any)["error"].(string), "unknown field") {
		t.Fatalf("strict decode error = %#v", responses[2])
	}
	if !strings.Contains(toolEnvelope(t, responses[8])["result"].(map[string]any)["error"].(string), "unknown tool") {
		t.Fatalf("unknown tool error = %#v", responses[8])
	}
	// Invalid document read inside the allowlist path list is an isError too.
	bad := filepath.Join(t.TempDir(), "bad.superec")
	if err := os.WriteFile(bad, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	badServer := newTestServer(t, bad)
	badResponses := runSession(t, badServer, []string{
		callRequest(1, "superec_validate", map[string]any{"file": bad}),
	})
	if badResponses[0]["result"].(map[string]any)["isError"] != true {
		t.Fatalf("invalid document not an error: %#v", badResponses[0])
	}
}

func TestServeTransportErrors(t *testing.T) {
	server := newTestServer(t, "a.superec")
	if err := server.Serve(strings.NewReader(""), &bytes.Buffer{}); err != nil {
		t.Fatalf("clean EOF: %v", err)
	}
	if err := server.Serve(strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`), &bytes.Buffer{}); err != nil {
		t.Fatalf("final line without newline: %v", err)
	}
	if err := server.Serve(failingReader{}, &bytes.Buffer{}); err == nil {
		t.Fatal("reader failure accepted")
	}
	var stdout failAfterWriter
	if err := server.Serve(strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`+"\n"), &stdout); err == nil {
		t.Fatal("writer failure accepted")
	}
}

func TestStrictDecodeRejectsTrailingData(t *testing.T) {
	var args inspectArgs
	if err := strictDecode(json.RawMessage(`{} {}`), &args); err == nil {
		t.Fatal("trailing JSON accepted")
	}
	if err := strictDecode(nil, &args); err != nil {
		t.Fatalf("empty arguments rejected: %v", err)
	}
	if err := strictDecode(json.RawMessage(`{"file": 3}`), &args); err == nil {
		t.Fatal("type mismatch accepted")
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("read failure") }

type failAfterWriter struct{}

func (writer *failAfterWriter) Write(p []byte) (int, error) { return 0, errors.New("write failure") }
