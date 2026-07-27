package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCLIExportEcosystemRecipes exercises the shared workspace-export runner
// through the maven, pypi, and cargo targets end-to-end: export, then
// validate the written document with the CLI itself.
func TestCLIExportEcosystemRecipes(t *testing.T) {
	cases := []struct {
		target string
		files  map[string]string
		expect string
	}{
		{
			target: "maven",
			files: map[string]string{
				"pom.xml": `<project>
  <groupId>com.acme</groupId><artifactId>app</artifactId><version>1.0.0</version>
  <dependencies>
    <dependency><groupId>com.google.guava</groupId><artifactId>guava</artifactId><version>33.2.1-jre</version></dependency>
  </dependencies>
</project>`,
			},
			expect: `"pkg:maven/com.google.guava/guava@33.2.1-jre"`,
		},
		{
			target: "pypi",
			files: map[string]string{
				"requirements.txt": "requests==2.32.3\n",
			},
			expect: `"pkg:pypi/requests@2.32.3"`,
		},
		{
			target: "cargo",
			files: map[string]string{
				"Cargo.toml": "[package]\nname = \"app\"\nversion = \"0.1.0\"\n\n[dependencies]\nserde = \"1.0\"\n",
				"Cargo.lock": "[[package]]\nname = \"serde\"\nversion = \"1.0.203\"\nchecksum = \"abc\"\n",
			},
			expect: `"pkg:cargo/serde@1.0.203"`,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.target, func(t *testing.T) {
			dir := t.TempDir()
			for name, content := range testCase.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			output := filepath.Join(t.TempDir(), testCase.target+".superec")
			var stdout, stderr bytes.Buffer
			if code := run([]string{"export", testCase.target, "--root", dir, "--output", output},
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
			if code := run([]string{"export", testCase.target, "--root", dir},
				strings.NewReader(""), &stdout, &stderr); code != 0 {
				t.Fatalf("stdout export code=%d stderr=%s", code, stderr.String())
			}
			if !strings.Contains(stdout.String(), testCase.expect) {
				t.Fatalf("document missing %q", testCase.expect)
			}

			var usageOut, usageErr bytes.Buffer
			if code := run([]string{"export", testCase.target, "positional"},
				strings.NewReader(""), &usageOut, &usageErr); code != 2 {
				t.Fatalf("positional args accepted: %d", code)
			}
			usageErr.Reset()
			if code := run([]string{"export", testCase.target, "--root", filepath.Join(t.TempDir(), "absent")},
				strings.NewReader(""), &usageOut, &usageErr); code != 1 {
				t.Fatalf("absent workspace code=%d", code)
			}
			if !strings.Contains(usageErr.String(), "superec export "+testCase.target+":") {
				t.Fatalf("stderr prefix missing: %s", usageErr.String())
			}
			usageErr.Reset()
			if code := run([]string{"export", testCase.target, "--help"},
				strings.NewReader(""), &usageOut, &usageErr); code != 0 {
				t.Fatalf("help code=%d", code)
			}
		})
	}
}
