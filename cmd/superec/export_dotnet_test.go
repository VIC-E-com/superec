package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func dotnetCLIWorkspace(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	project := `<Project Sdk="Microsoft.NET.Sdk">
  <ItemGroup>
    <PackageReference Include="Newtonsoft.Json" />
  </ItemGroup>
</Project>`
	props := `<Project>
  <ItemGroup>
    <PackageVersion Include="Newtonsoft.Json" Version="13.0.3" />
  </ItemGroup>
</Project>`
	if err := os.WriteFile(filepath.Join(dir, "App.csproj"), []byte(project), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Directory.Packages.props"), []byte(props), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestCLIExportDotnetWritesValidDocument(t *testing.T) {
	dir := dotnetCLIWorkspace(t)
	output := filepath.Join(t.TempDir(), "app.superec")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"export", "dotnet", "--root", dir, "--output", output},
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
	if code := run([]string{"export", "dotnet", "--root", dir},
		strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("stdout output code=%d stderr=%s", code, stderr.String())
	}
	for _, expected := range []string{`"pkg:nuget/Newtonsoft.Json"`, `"central-policy": "Directory.Packages.props"`} {
		if !strings.Contains(stdout.String(), expected) {
			t.Fatalf("stdout document missing %q", expected)
		}
	}
}

func TestCLIExportDotnetUsageAndFailures(t *testing.T) {
	cases := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"positional args", []string{"export", "dotnet", "extra"}, 2, "positional arguments are not accepted"},
		{"bad flag", []string{"export", "dotnet", "--nope"}, 2, "flag provided but not defined"},
		{"missing workspace", []string{"export", "dotnet", "--root", filepath.Join(t.TempDir(), "absent")}, 1, "superec export dotnet:"},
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
	if code := run([]string{"export", "dotnet", "--help"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("help code=%d", code)
	}
}
