package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	super "github.com/VIC-E-com/super"
)

func runMigrate(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("super migrate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	target := flags.String("target", super.SpecVersion, "target SUPER specification version")
	output := flags.String("output", "-", `output file; "-" writes stdout`)
	reportJSON := flags.Bool("report-json", false, "write the migration report to stderr as JSON")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		_, _ = fmt.Fprintln(stderr, "super migrate: exactly one FILE or - is required")
		return 2
	}
	data, err := readRawInput(flags.Arg(0), stdin)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super migrate:", err)
		return 1
	}
	migrated, report, err := super.DefaultMigrationRegistry().Migrate(data, *target)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super migrate:", err)
		return 4
	}
	if *reportJSON {
		encoder := json.NewEncoder(stderr)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(report); err != nil {
			_, _ = fmt.Fprintln(stderr, "super migrate report:", err)
			return 1
		}
	}
	if *output == "-" {
		if _, err := stdout.Write(migrated); err != nil {
			_, _ = fmt.Fprintln(stderr, "super migrate output:", err)
			return 1
		}
		return 0
	}
	if err := writeAtomic(*output, migrated); err != nil {
		_, _ = fmt.Fprintln(stderr, "super migrate:", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "SUPER migrated to %s: %s\n", *target, *output)
	return 0
}
