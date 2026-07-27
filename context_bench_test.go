package superec

import (
	"fmt"
	"testing"
	"time"
)

func benchmarkContextDocument(b *testing.B, resources int) *Document {
	b.Helper()
	graph := Graph{Resources: []Resource{{ID: "superec:repository:root", Kind: "repository", Name: "mono"}}}
	for index := 0; index < resources; index++ {
		id := fmt.Sprintf("superec:package:%06d", index)
		graph.Resources = append(graph.Resources, Resource{
			ID: id, Kind: "package", Name: fmt.Sprintf("dependency-%06d", index),
			Version: "1.0.0", Ecosystem: "nuget",
		})
		graph.Relationships = append(graph.Relationships,
			Relationship{From: "superec:repository:root", To: id, Type: "depends-on", State: "resolved",
				Scope: "runtime", Evidence: []Evidence{{Source: "Directory.Packages.props", Confidence: "high", Kind: "central-version"}}},
			Relationship{From: id, To: "superec:repository:root", Type: "declared-by", State: "resolved",
				Evidence: []Evidence{{Source: "Directory.Packages.props", Confidence: "high", Kind: "central-version"}}},
		)
		if index%10 == 0 {
			graph.Findings = append(graph.Findings, Finding{
				ID: fmt.Sprintf("finding:%06d", index), Category: "missing-lock-coverage", Severity: "medium",
				Status: "open", Confidence: "high", Title: "Coverage gap", Subjects: []string{id},
			})
		}
	}
	document, err := NewWorkspaceDocument(WorkspaceInput{
		Name: "Bench", SuggestedRootName: "bench",
	}, graph, BuildOptions{
		CreatedAt: time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC),
		Generator: Generator{Name: "bench", Version: "1.0.0"},
	})
	if err != nil {
		b.Fatal(err)
	}
	return document
}

func BenchmarkRenderContextMarkdown(b *testing.B) {
	document := benchmarkContextDocument(b, 2000)
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		if _, err := RenderContext(document, ContextOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRenderContextJSON(b *testing.B) {
	document := benchmarkContextDocument(b, 2000)
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		if _, err := RenderContext(document, ContextOptions{Format: ContextFormatJSON}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRenderContextElided(b *testing.B) {
	document := benchmarkContextDocument(b, 2000)
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		if _, err := RenderContext(document, ContextOptions{BudgetBytes: MinContextBudgetBytes}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRenderContextFocused(b *testing.B) {
	document := benchmarkContextDocument(b, 2000)
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		if _, err := RenderContext(document, ContextOptions{Focus: []string{"superec:package:000100"}, Depth: 1}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkQueryBlastRadius(b *testing.B) {
	document := benchmarkContextDocument(b, 2000)
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		if _, err := Query(document, QueryOptions{Kind: QueryBlastRadius, From: "superec:package:001000"}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkQueryNode(b *testing.B) {
	document := benchmarkContextDocument(b, 2000)
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		if _, err := Query(document, QueryOptions{Kind: QueryNode, ID: "superec:package:001000"}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDiff(b *testing.B) {
	oldDocument := benchmarkContextDocument(b, 2000)
	newDocument := benchmarkContextDocument(b, 2000)
	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		if _, err := Diff(oldDocument, newDocument, DiffOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}
