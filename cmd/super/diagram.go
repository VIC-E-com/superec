package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	super "vic-e.com/super"
)

func runDiagram(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("super diagram", flag.ContinueOnError)
	flags.SetOutput(stderr)
	format := flags.String("format", string(super.DiagramFormatMermaid), "diagram format")
	output := flags.String("output", "-", `output file; "-" writes stdout`)
	excludeFindings := flags.Bool("exclude-findings", false, "omit finding nodes and edges")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		_, _ = fmt.Fprintln(stderr, "super diagram: exactly one FILE or - is required")
		return 2
	}
	document, err := readInput(flags.Arg(0), stdin)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super diagram:", err)
		var validation *super.ValidationError
		if errors.As(err, &validation) {
			return 4
		}
		return 1
	}
	diagram, err := super.RenderDiagram(document, super.DiagramOptions{
		Format:          super.DiagramFormat(*format),
		ExcludeFindings: *excludeFindings,
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super diagram:", err)
		return 4
	}
	if *output == "-" {
		if _, err := stdout.Write(diagram); err != nil {
			_, _ = fmt.Fprintln(stderr, "super diagram output:", err)
			return 1
		}
		return 0
	}
	if err := writeAtomic(*output, diagram); err != nil {
		_, _ = fmt.Fprintln(stderr, "super diagram:", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "SUPER diagram written: %s\n", *output)
	return 0
}
