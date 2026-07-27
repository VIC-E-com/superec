package super_test

import (
	"fmt"
	"time"

	super "github.com/VIC-E-com/super"
)

func ExampleNewWorkspaceDocument() {
	document, err := super.NewWorkspaceDocument(
		super.WorkspaceInput{
			Name:              "Payments",
			SuggestedRootName: "payments",
		},
		super.Graph{},
		super.BuildOptions{
			CreatedAt: time.Date(2026, 7, 25, 12, 0, 0, 0, time.UTC),
			Generator: super.Generator{Name: "example", Version: "1.0.0"},
		},
	)
	if err != nil {
		panic(err)
	}

	summary := super.Inspect(document)
	fmt.Println(summary.SpecVersion, summary.Resources)
	// Output: 0.1.0 0
}
