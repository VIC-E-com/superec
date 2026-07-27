package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIMCPHappyPath(t *testing.T) {
	path := cliFixture(t)
	call, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 2, "method": "tools/call",
		"params": map[string]any{"name": "superec_inspect", "arguments": map[string]any{"file": path}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	input := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}` + "\n" +
		string(call) + "\n"
	if code := run([]string{"mcp", "--allow", path}, strings.NewReader(input), &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	for _, expected := range []string{`"protocolVersion":"2025-06-18"`, `"name":"superec-mcp"`, `\"workspaceName\":\"CLI fixture\"`} {
		if !strings.Contains(stdout.String(), expected) {
			t.Fatalf("stdout missing %q:\n%s", expected, stdout.String())
		}
	}
}

func TestCLIMCPUsageAndFileErrors(t *testing.T) {
	path := cliFixture(t)
	for name, testCase := range map[string]struct {
		args []string
		code int
	}{
		"no allow":     {[]string{"mcp"}, 2},
		"positional":   {[]string{"mcp", path}, 2},
		"missing file": {[]string{"mcp", "--allow", path + ".missing"}, 1},
		"directory":    {[]string{"mcp", "--allow", filepath.Dir(path)}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(testCase.args, strings.NewReader(""), &stdout, &stderr); code != testCase.code {
				t.Fatalf("code=%d want=%d stderr=%s", code, testCase.code, stderr.String())
			}
		})
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"mcp", "--allow", path, "--allow", path}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("duplicate allow code=%d stderr=%s", code, stderr.String())
	}
}

func TestAllowListFlag(t *testing.T) {
	var allow allowListFlag
	if err := allow.Set("a.superec"); err != nil {
		t.Fatal(err)
	}
	if err := allow.Set("b.superec"); err != nil {
		t.Fatal(err)
	}
	if allow.String() != "[a.superec b.superec]" {
		t.Fatalf("allow = %q", allow.String())
	}
	if _, err := os.Stat(""); err == nil {
		t.Fatal("empty stat accepted")
	}
}
