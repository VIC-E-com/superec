package superec_test

import (
	"fmt"
	"time"

	superec "github.com/VIC-E-com/superec"
)

func ExampleNewWorkspaceDocument() {
	document, err := superec.NewWorkspaceDocument(
		superec.WorkspaceInput{
			Name:              "Payments",
			SuggestedRootName: "payments",
		},
		superec.Graph{},
		superec.BuildOptions{
			CreatedAt: time.Date(2026, 7, 25, 12, 0, 0, 0, time.UTC),
			Generator: superec.Generator{Name: "example", Version: "1.0.0"},
		},
	)
	if err != nil {
		panic(err)
	}

	summary := superec.Inspect(document)
	fmt.Println(summary.SpecVersion, summary.Resources)
	// Output: 0.1.0 0
}
