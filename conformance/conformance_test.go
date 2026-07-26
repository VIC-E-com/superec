package conformance

import (
	"os"
	"path/filepath"
	"testing"

	super "vic-e.com/super"
)

func TestConformanceFixtures(t *testing.T) {
	for _, group := range []struct {
		directory string
		valid     bool
	}{
		{"valid", true},
		{"invalid", false},
	} {
		entries, err := os.ReadDir(group.directory)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) == 0 {
			t.Fatalf("%s has no conformance fixtures", group.directory)
		}
		for _, entry := range entries {
			if entry.IsDir() || filepath.Ext(entry.Name()) != super.FileExtension {
				continue
			}
			t.Run(group.directory+"/"+entry.Name(), func(t *testing.T) {
				data, err := os.ReadFile(filepath.Join(group.directory, entry.Name()))
				if err != nil {
					t.Fatal(err)
				}
				_, parseError := super.Parse(data)
				if group.valid && parseError != nil {
					t.Fatalf("valid fixture rejected: %v", parseError)
				}
				if !group.valid && parseError == nil {
					t.Fatal("invalid fixture accepted")
				}
			})
		}
	}
}
