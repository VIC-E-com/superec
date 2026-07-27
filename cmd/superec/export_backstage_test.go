package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const backstageCLIFixture = `{"items": [
  {"kind": "Component", "metadata": {"name": "payments-api"}, "spec": {"type": "service", "owner": "team-a"}},
  {"kind": "Group", "metadata": {"name": "team-a"}}
]}`

func TestCLIExportBackstageWritesValidDocument(t *testing.T) {
	entities := filepath.Join(t.TempDir(), "entities.json")
	if err := os.WriteFile(entities, []byte(backstageCLIFixture), 0o600); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "catalog.superec")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"export", "backstage", "--entities", entities, "--name", "Acme", "--output", output},
		strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "SUPEREC export written: "+output) {
		t.Fatalf("stdout = %s", stdout.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"validate", output}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("exported document invalid: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"export", "backstage", "--entities", entities},
		strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("stdout output code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"format": "SUPEREC"`) {
		t.Fatalf("stdout document = %s", stdout.String())
	}
}

func TestCLIExportBackstageUsageAndFailures(t *testing.T) {
	entities := filepath.Join(t.TempDir(), "entities.json")
	if err := os.WriteFile(entities, []byte(backstageCLIFixture), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"missing entities flag", []string{"export", "backstage"}, 2, "--entities FILE is required"},
		{"positional args", []string{"export", "backstage", "--entities", entities, "extra"}, 2, "positional arguments are not accepted"},
		{"bad flag", []string{"export", "backstage", "--nope"}, 2, "flag provided but not defined"},
		{"absent file", []string{"export", "backstage", "--entities", filepath.Join(t.TempDir(), "absent.json")}, 1, "superec export backstage:"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(testCase.args, strings.NewReader(""), &stdout, &stderr); code != testCase.code {
				t.Fatalf("code=%d stderr=%s", code, stderr.String())
			}
			if !strings.Contains(stderr.String(), testCase.want) {
				t.Fatalf("stderr missing %q: %s", testCase.want, stderr.String())
			}
		})
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"export", "backstage", "--help"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("help code=%d", code)
	}
}
