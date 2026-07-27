package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	superec "github.com/VIC-E-com/superec"
)

func cliQueryFixture(t *testing.T) string {
	t.Helper()
	document, err := superec.NewWorkspaceDocument(superec.WorkspaceInput{
		Name: "Query CLI fixture", SuggestedRootName: "query-fixture",
	}, superec.Graph{
		Resources: []superec.Resource{
			{ID: "superec:service:a", Kind: "service", Name: "Service A"},
			{ID: "superec:service:b", Kind: "service", Name: "Service B"},
			{ID: "superec:repository:repo", Kind: "repository", Name: "repo"},
		},
		Relationships: []superec.Relationship{
			{From: "superec:service:a", To: "superec:service:b", Type: "depends-on", State: "resolved"},
			{From: "superec:repository:repo", To: "superec:service:a", Type: "owns", State: "observed"},
		},
	}, superec.BuildOptions{
		CreatedAt: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC),
		Generator: superec.Generator{Name: "CLI query tests", Version: "0.1.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := superec.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "query-fixture.superec")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCLIQueryHappyPaths(t *testing.T) {
	path := cliQueryFixture(t)
	for name, testCase := range map[string]struct {
		args []string
		want []string
	}{
		"blast radius": {
			[]string{"query", "blast-radius", "--from", "superec:service:b", path},
			[]string{"SUPEREC query blast-radius · 2 results", "superec:service:a", "depth=1"},
		},
		"blast radius json": {
			[]string{"query", "blast-radius", "--from", "superec:service:b", "--states", "resolved", "--max-depth", "2", "--json", path},
			[]string{`"reportFormat":"superec-query-report/0"`, `"kind":"blast-radius"`, `"states":["resolved"]`, `"untrustedName":"Service A"`},
		},
		"blast radius edge types": {
			[]string{"query", "blast-radius", "--from", "superec:service:b", "--edge-types", "owns", path},
			[]string{"SUPEREC query blast-radius · 0 results"},
		},
		"governs": {
			[]string{"query", "governs", "superec:service:a", path},
			[]string{"SUPEREC query governs · 1 results", "superec:repository:repo"},
		},
		"owners": {
			[]string{"query", "owners", "--json", "superec:service:a", path},
			[]string{`"kind":"owners"`, `"id":"superec:repository:repo"`},
		},
		"path complete": {
			[]string{"query", "path", "--from", "superec:service:a", "--to", "superec:service:b", path},
			[]string{"SUPEREC query path · complete · 1 hops", "superec:service:a", "superec:service:b"},
		},
		"path blocked": {
			[]string{"query", "path", "--from", "superec:service:b", "--to", "superec:service:a", path},
			[]string{`SUPEREC query path · no directed path from "superec:service:b" to "superec:service:a"`},
		},
		"node": {
			[]string{"query", "node", "superec:service:a", path},
			[]string{"SUPEREC query node · superec:service:a (service)", "2 edges · 0 findings", "- incoming superec:repository:repo -[owns/observed]-> superec:service:a"},
		},
		"node json": {
			[]string{"query", "node", "--json", "superec:service:a", path},
			[]string{`"node":`, `"direction":"outgoing"`, `"direction":"incoming"`},
		},
	} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(testCase.args, strings.NewReader(""), &stdout, &stderr); code != 0 {
				t.Fatalf("code=%d stderr=%s", code, stderr.String())
			}
			for _, want := range testCase.want {
				if !strings.Contains(stdout.String(), want) {
					t.Fatalf("stdout missing %q:\n%s", want, stdout.String())
				}
			}
		})
	}
}

func TestCLIQueryUsageAndInputErrors(t *testing.T) {
	path := cliQueryFixture(t)
	for name, testCase := range map[string]struct {
		args  []string
		stdin string
		code  int
	}{
		"no kind":            {[]string{"query"}, "", 2},
		"unknown kind":       {[]string{"query", "frobnicate", path}, "", 2},
		"blast missing file": {[]string{"query", "blast-radius", "--from", "superec:service:b"}, "", 2},
		"blast extra args":   {[]string{"query", "blast-radius", "--from", "superec:service:b", path, path}, "", 2},
		"governs missing":    {[]string{"query", "governs", "superec:service:a"}, "", 2},
		"node extra":         {[]string{"query", "node", "superec:service:a", path, path}, "", 2},
		"bad states flag":    {[]string{"query", "blast-radius", "--from", "superec:service:b", "--states", "resolved,,", path}, "", 2},
		"bad types flag":     {[]string{"query", "blast-radius", "--from", "superec:service:b", "--edge-types", ",owns", path}, "", 2},
		"bad state token":    {[]string{"query", "blast-radius", "--from", "superec:service:b", "--states", "!!", path}, "", 4},
		"negative depth":     {[]string{"query", "owners", "--max-depth", "-1", "superec:service:a", path}, "", 4},
		"unknown from":       {[]string{"query", "blast-radius", "--from", "superec:missing", path}, "", 4},
		"unknown id":         {[]string{"query", "node", "superec:missing", path}, "", 4},
		"invalid document":   {[]string{"query", "node", "superec:service:a", "-"}, "{}", 4},
		"missing file":       {[]string{"query", "node", "superec:service:a", path + ".missing"}, "", 1},
	} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(testCase.args, strings.NewReader(testCase.stdin), &stdout, &stderr); code != testCase.code {
				t.Fatalf("code=%d want=%d stdout=%s stderr=%s", code, testCase.code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestParseTokenListFlag(t *testing.T) {
	if tokens, err := parseTokenListFlag(""); err != nil || tokens != nil {
		t.Fatalf("empty = %#v, %v", tokens, err)
	}
	if tokens, err := parseTokenListFlag("  "); err != nil || tokens != nil {
		t.Fatalf("blank = %#v, %v", tokens, err)
	}
	tokens, err := parseTokenListFlag("a, b ,c")
	if err != nil || len(tokens) != 3 || tokens[1] != "b" {
		t.Fatalf("tokens = %#v, %v", tokens, err)
	}
	if _, err := parseTokenListFlag("a,,b"); err == nil {
		t.Fatal("empty token accepted")
	}
}
