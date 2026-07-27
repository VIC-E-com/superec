package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	superec "github.com/VIC-E-com/superec"
)

func runDiff(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("superec diff", flag.ContinueOnError)
	flags.SetOutput(stderr)
	asJSON := flags.Bool("json", false, "print the machine-readable superec-diff-report/0")
	kinds := flags.String("kinds", "", "comma-separated sections to compare: resources,relationships,findings; default compares all")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 2 {
		_, _ = fmt.Fprintln(stderr, "superec diff: exactly two input files are required (OLD_FILE NEW_FILE; - reads stdin once)")
		return 2
	}
	if flags.Arg(0) == "-" && flags.Arg(1) == "-" {
		_, _ = fmt.Fprintln(stderr, "superec diff: stdin can only supply one of the two documents")
		return 2
	}
	sections, err := parseDiffSections(*kinds)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec diff:", err)
		return 2
	}
	oldDocument, err := readInput(flags.Arg(0), stdin)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec diff old:", err)
		return diffErrorCode(err)
	}
	newDocument, err := readInput(flags.Arg(1), stdin)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec diff new:", err)
		return diffErrorCode(err)
	}
	report, err := superec.Diff(oldDocument, newDocument, superec.DiffOptions{Sections: sections})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec diff:", err)
		return 4
	}
	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(report); err != nil {
			_, _ = fmt.Fprintln(stderr, "superec diff report:", err)
			return 1
		}
		return 0
	}
	printDiffReport(stdout, report)
	return 0
}

func diffErrorCode(err error) int {
	var validation *superec.ValidationError
	if errors.As(err, &validation) {
		return 4
	}
	return 1
}

func parseDiffSections(value string) ([]superec.DiffSection, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	parts := strings.Split(value, ",")
	sections := make([]superec.DiffSection, 0, len(parts))
	for _, part := range parts {
		section := superec.DiffSection(strings.TrimSpace(part))
		switch section {
		case superec.DiffSectionResources, superec.DiffSectionRelationships, superec.DiffSectionFindings:
			sections = append(sections, section)
		default:
			return nil, fmt.Errorf("unsupported diff section %q (want resources, relationships, or findings)", strings.TrimSpace(part))
		}
	}
	return sections, nil
}

func printDiffReport(stdout io.Writer, report *superec.DiffReport) {
	summary := report.Summary
	_, _ = fmt.Fprintf(stdout, "SUPEREC diff · %d changes · old %s new %s\n",
		summary.TotalChanges, report.OldDigest, report.NewDigest)
	if report.IdenticalDigests {
		_, _ = fmt.Fprintln(stdout, "identical digests")
	}
	_, _ = fmt.Fprintf(stdout, "resources: +%d -%d ~%d\n",
		summary.ResourcesAdded, summary.ResourcesRemoved, summary.ResourcesChanged)
	_, _ = fmt.Fprintf(stdout, "relationships: +%d -%d ~%d state-transitions %d\n",
		summary.RelationshipsAdded, summary.RelationshipsRemoved,
		summary.RelationshipsChanged, summary.RelationshipStateTransitions)
	_, _ = fmt.Fprintf(stdout, "findings: +%d -%d ~%d\n",
		summary.FindingsAdded, summary.FindingsRemoved, summary.FindingsChanged)
	for _, resource := range report.Resources.Added {
		_, _ = fmt.Fprintf(stdout, "+ resource %s (%s) %s\n", resource.ID, resource.Kind, strconv.Quote(resource.UntrustedName))
	}
	for _, resource := range report.Resources.Removed {
		_, _ = fmt.Fprintf(stdout, "- resource %s (%s) %s\n", resource.ID, resource.Kind, strconv.Quote(resource.UntrustedName))
	}
	for _, change := range report.Resources.Changed {
		_, _ = fmt.Fprintf(stdout, "~ resource %s fields %s\n", change.ID, strings.Join(diffFieldNames(change.Fields), ", "))
	}
	for _, edge := range report.Relationships.Added {
		_, _ = fmt.Fprintf(stdout, "+ relationship %s\n", diffEdgeText(edge))
	}
	for _, edge := range report.Relationships.Removed {
		_, _ = fmt.Fprintf(stdout, "- relationship %s\n", diffEdgeText(edge))
	}
	for _, change := range report.Relationships.Changed {
		_, _ = fmt.Fprintf(stdout, "~ relationship %s fields %s\n",
			diffEdgeText(change.DiffEdge), strings.Join(diffFieldNames(change.Fields), ", "))
	}
	for _, transition := range report.Relationships.StateTransitions {
		_, _ = fmt.Fprintf(stdout, "~ relationship %s -[%s]-> %s (scope %s) state %s -> %s\n",
			transition.From, transition.Type, transition.To,
			strconv.Quote(transition.Scope), strconv.Quote(transition.OldState), strconv.Quote(transition.NewState))
	}
	for _, finding := range report.Findings.Added {
		_, _ = fmt.Fprintf(stdout, "+ finding %s (%s/%s) %s\n",
			finding.ID, finding.Severity, finding.Status, strconv.Quote(finding.UntrustedTitle))
	}
	for _, finding := range report.Findings.Removed {
		_, _ = fmt.Fprintf(stdout, "- finding %s (%s/%s) %s\n",
			finding.ID, finding.Severity, finding.Status, strconv.Quote(finding.UntrustedTitle))
	}
	for _, change := range report.Findings.Changed {
		_, _ = fmt.Fprintf(stdout, "~ finding %s fields %s\n", change.ID, strings.Join(diffFieldNames(change.Fields), ", "))
	}
}

func diffEdgeText(edge superec.DiffEdge) string {
	return fmt.Sprintf("%s -[%s]-> %s (scope %s, state %s)",
		edge.From, edge.Type, edge.To, strconv.Quote(edge.Scope), strconv.Quote(edge.State))
}

func diffFieldNames(fields []superec.DiffFieldChange) []string {
	names := make([]string, 0, len(fields))
	for _, field := range fields {
		names = append(names, field.Field)
	}
	return names
}
