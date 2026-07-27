package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	super "vic-e.com/super"
	"vic-e.com/super/internal/lockfile/golang"
)

func runExport(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(stderr, "super export: an ecosystem is required (golang)")
		return 2
	}
	if args[0] != "golang" {
		_, _ = fmt.Fprintf(stderr, "super export: unsupported ecosystem %q (want golang)\n", args[0])
		return 2
	}
	flags := flag.NewFlagSet("super export golang", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "directory containing go.mod")
	name := flags.String("name", "", "workspace name; default is the module path")
	output := flags.String("output", "-", `output file; "-" writes stdout`)
	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		_, _ = fmt.Fprintln(stderr, "super export golang: positional arguments are not accepted; use --root DIR")
		return 2
	}

	document, err := golang.Export(*root, golang.Options{
		Name:      *name,
		CreatedAt: time.Now().UTC(),
		Generator: super.Generator{Name: "super export golang", Version: version},
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super export golang:", err)
		return 1
	}
	data, err := super.Marshal(document)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super export golang:", err)
		return 1
	}
	if *output == "-" {
		if err := writeComplete(stdout, data); err != nil {
			_, _ = fmt.Fprintln(stderr, "super export golang output:", err)
			return 1
		}
		return 0
	}
	if err := writeAtomic(*output, data); err != nil {
		_, _ = fmt.Fprintln(stderr, "super export golang:", err)
		return 1
	}
	summary := super.Inspect(document)
	_, _ = fmt.Fprintf(stdout, "SUPER export written: %s · %s · %d resources · %d relationships · %d findings\n",
		*output, summary.Digest, summary.Resources, summary.Relationships, summary.Findings)
	return 0
}
