package superec

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestRepositoryContainsNoLegacyProjectIdentity(t *testing.T) {
	t.Parallel()

	root, err := os.Getwd()
	if err != nil {
		t.Fatalf("resolve repository root: %v", err)
	}

	legacyWord := regexp.MustCompile(`(?m)(^|[^A-Za-z0-9_])(SUPER|super)([^A-Za-z0-9_]|$)`)
	legacyContract := regexp.MustCompile(`super_(inspect|validate|query|context|diagram_report|source)|(?:Super|super)[A-Z][A-Za-z0-9_]*|SUPER_[A-Z][A-Za-z0-9_]*|\.super([^A-Za-z0-9]|$)`)
	skippedDirectories := map[string]struct{}{
		".git":         {},
		"coverage":     {},
		"dist":         {},
		"node_modules": {},
	}

	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root {
				if _, skip := skippedDirectories[entry.Name()]; skip {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if entry.Name() == "branding_test.go" {
			return nil
		}
		if entry.Name() == "coverage.html" || entry.Name() == "coverage.out" || entry.Name() == "sdk.coverprofile" {
			return nil
		}

		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if bytes.IndexByte(content, 0) >= 0 {
			return nil
		}

		relativePath, relativeErr := filepath.Rel(root, path)
		if relativeErr != nil {
			return relativeErr
		}
		searchable := string(content)
		if filepath.ToSlash(relativePath) == "typescript/src/errors.ts" {
			searchable = strings.ReplaceAll(searchable, "super(", "")
		}
		if legacyWord.MatchString(searchable) || legacyContract.MatchString(searchable) || legacyContract.MatchString(filepath.ToSlash(relativePath)) {
			t.Errorf("%s contains a legacy project identity", filepath.ToSlash(relativePath))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan repository identity: %v", err)
	}
}
