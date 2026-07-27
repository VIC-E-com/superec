package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	super "github.com/VIC-E-com/super"
)

func runContext(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("super context", flag.ContinueOnError)
	flags.SetOutput(stderr)
	format := flags.String("format", string(super.ContextFormatMarkdown), "context pack format: markdown or json")
	budget := flags.Int("budget-bytes", super.DefaultContextBudgetBytes, "maximum context pack size in bytes")
	var focus focusListFlag
	flags.Var(&focus, "focus", "resource ID to center the pack on; repeatable")
	depth := flags.Int("depth", super.ContextAllDepth, "maximum relationship hops from --focus resources; 0 traverses the full reachable neighborhood")
	include := flags.String("include", "", "comma-separated sections: workspace,relationships,findings; default includes all")
	output := flags.String("output", "-", `output file; "-" writes stdout`)
	reportJSON := flags.Bool("report-json", false, "print machine-readable projection report; requires file output")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		_, _ = fmt.Fprintln(stderr, "super context: exactly one FILE or - required")
		return 2
	}

	input := flags.Arg(0)
	if *reportJSON && *output == "-" {
		_, _ = fmt.Fprintln(stderr, "super context: --report-json requires --output FILE so stdout remains unambiguous")
		return 2
	}
	sections, err := parseContextSections(*include)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super context:", err)
		return 2
	}
	if input != "-" && *output != "-" {
		same, err := pathsReferSameFile(input, *output)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "super context:", err)
			return 1
		}
		if same {
			_, _ = fmt.Fprintln(stderr, "super context: output must not replace the SUPER input file")
			return 1
		}
	}

	document, err := readInput(input, stdin)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super context:", err)
		var validation *super.ValidationError
		if errors.As(err, &validation) {
			return 4
		}
		return 1
	}
	result, err := super.RenderContextResult(document, super.ContextOptions{
		Format:      super.ContextFormat(*format),
		BudgetBytes: *budget,
		Focus:       focus,
		Depth:       *depth,
		Sections:    sections,
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super context:", err)
		return 4
	}
	if *output == "-" {
		if err := writeComplete(stdout, result.Data); err != nil {
			_, _ = fmt.Fprintln(stderr, "super context output:", err)
			return 1
		}
		return 0
	}
	if err := writeAtomic(*output, result.Data); err != nil {
		_, _ = fmt.Fprintln(stderr, "super context:", err)
		return 1
	}
	if *reportJSON {
		report := struct {
			super.ContextReport
			Output string `json:"output"`
		}{ContextReport: result.Report, Output: *output}
		encoder := json.NewEncoder(stdout)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(report); err != nil {
			_, _ = fmt.Fprintln(stderr, "super context report:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "SUPER context pack written: %s\n", *output)
	return 0
}

// focusListFlag collects repeated --focus resource IDs.
type focusListFlag []string

func (flag *focusListFlag) String() string {
	return strings.Join(*flag, ",")
}

func (flag *focusListFlag) Set(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return errors.New("focus resource ID must not be empty")
	}
	*flag = append(*flag, value)
	return nil
}

func parseContextSections(value string) ([]super.ContextSection, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	parts := strings.Split(value, ",")
	sections := make([]super.ContextSection, 0, len(parts))
	seen := make(map[super.ContextSection]bool, len(parts))
	for _, part := range parts {
		section := super.ContextSection(strings.TrimSpace(part))
		switch section {
		case super.ContextSectionWorkspace, super.ContextSectionRelationships, super.ContextSectionFindings:
			if !seen[section] {
				seen[section] = true
				sections = append(sections, section)
			}
		default:
			return nil, fmt.Errorf("unsupported context section %q (want workspace, relationships, or findings)", strings.TrimSpace(part))
		}
	}
	return sections, nil
}
