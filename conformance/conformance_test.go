package conformance

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	superec "github.com/VIC-E-com/superec"
)

type manifestEntry struct {
	File         string `json:"file"`
	Expect       string `json:"expect"`
	Code         string `json:"code,omitempty"`
	PathContains string `json:"pathContains,omitempty"`
}

type manifest struct {
	ManifestFormat string          `json:"manifestFormat"`
	SpecVersion    string          `json:"specVersion"`
	Fixtures       []manifestEntry `json:"fixtures"`
}

func loadManifest(t *testing.T) manifest {
	t.Helper()
	data, err := os.ReadFile("manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var parsed manifest
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.ManifestFormat != "superec-conformance-manifest/0" || parsed.SpecVersion != superec.SpecVersion {
		t.Fatalf("manifest header = %#v", parsed)
	}
	seen := map[string]bool{}
	validCodes := map[string]bool{
		"invalid-envelope": true, "unsupported-version": true, "unsupported-capability": true,
		"invalid-trust-semantics": true, "invalid-workspace": true, "invalid-graph": true,
		"invalid-integrity": true, "unsafe-path": true, "invalid-json": true,
		"invalid-utf8": true, "size-limit": true, "canonicalization-failed": true,
	}
	validCount, invalidCount := 0, 0
	for _, entry := range parsed.Fixtures {
		if seen[entry.File] {
			t.Fatalf("duplicate manifest entry %q", entry.File)
		}
		seen[entry.File] = true
		if entry.Expect != "valid" && entry.Expect != "invalid" {
			t.Fatalf("%s: expect = %q", entry.File, entry.Expect)
		}
		if entry.Expect == "valid" {
			validCount++
			if entry.Code != "" || entry.PathContains != "" {
				t.Fatalf("%s: valid entry carries expectations", entry.File)
			}
		} else {
			invalidCount++
			if entry.Code == "" {
				t.Fatalf("%s: invalid entry without expected code", entry.File)
			}
			if !validCodes[entry.Code] {
				t.Fatalf("%s: unknown expected code %q", entry.File, entry.Code)
			}
		}
		if _, err := os.Stat(entry.File); err != nil {
			t.Fatalf("%s: %v", entry.File, err)
		}
	}
	if validCount == 0 || invalidCount == 0 {
		t.Fatalf("manifest needs valid and invalid fixtures: %d/%d", validCount, invalidCount)
	}
	// Every shipped fixture must be listed in the manifest.
	for _, group := range []string{"valid", "invalid"} {
		entries, err := os.ReadDir(group)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if entry.IsDir() || filepath.Ext(entry.Name()) != superec.FileExtension {
				continue
			}
			file := group + "/" + entry.Name()
			if !seen[file] {
				t.Fatalf("fixture %s is missing from the manifest", file)
			}
		}
	}
	return parsed
}

func TestConformanceFixtures(t *testing.T) {
	for _, entry := range loadManifest(t).Fixtures {
		t.Run(entry.File, func(t *testing.T) {
			data, err := os.ReadFile(entry.File)
			if err != nil {
				t.Fatal(err)
			}
			_, parseError := superec.Parse(data)
			if entry.Expect == "valid" {
				if parseError != nil {
					t.Fatalf("valid fixture rejected: %v", parseError)
				}
				return
			}
			if parseError == nil {
				t.Fatal("invalid fixture accepted")
			}
			var validation *superec.ValidationError
			if !errors.As(parseError, &validation) {
				t.Fatalf("invalid fixture produced unstructured error: %T %v", parseError, parseError)
			}
			if string(validation.Code) != entry.Code {
				t.Fatalf("code = %s, want %s (error: %v)", validation.Code, entry.Code, parseError)
			}
			if entry.PathContains != "" && !strings.Contains(validation.Path, entry.PathContains) {
				t.Fatalf("path = %q, want substring %q", validation.Path, entry.PathContains)
			}
		})
	}
}
