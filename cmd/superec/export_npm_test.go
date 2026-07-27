package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func npmCLIWorkspace(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	manifest := `{"name": "acme-app", "version": "1.0.0", "dependencies": {"react": "^18.2.0"}}`
	lock := `{"lockfileVersion": 3, "packages": {
  "": {"name": "acme-app", "version": "1.0.0"},
  "node_modules/react": {"version": "18.2.0", "integrity": "sha512-react"}
}}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package-lock.json"), []byte(lock), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestCLIExportNPMWritesValidDocument(t *testing.T) {
	dir := npmCLIWorkspace(t)
	output := filepath.Join(t.TempDir(), "app.superec")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"export", "npm", "--root", dir, "--output", output},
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
	if code := run([]string{"export", "npm", "--root", dir},
		strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("stdout output code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"pkg:npm/react@18.2.0"`) {
		t.Fatalf("stdout document missing purl: %s", stdout.String())
	}
}

func TestCLIExportNPMUsageAndFailures(t *testing.T) {
	cases := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"positional args", []string{"export", "npm", "extra"}, 2, "positional arguments are not accepted"},
		{"bad flag", []string{"export", "npm", "--nope"}, 2, "flag provided but not defined"},
		{"missing workspace", []string{"export", "npm", "--root", filepath.Join(t.TempDir(), "absent")}, 1, "superec export npm:"},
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
	if code := run([]string{"export", "npm", "--help"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("help code=%d", code)
	}
}
