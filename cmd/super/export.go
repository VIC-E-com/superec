package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	super "vic-e.com/super"
	"vic-e.com/super/internal/backstage"
	"vic-e.com/super/internal/lockfile/golang"
	"vic-e.com/super/internal/lockfile/npm"
)

func runExport(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(stderr, "super export: a target is required (golang, npm, backstage, okf)")
		return 2
	}
	switch args[0] {
	case "golang":
		return runExportGolang(args[1:], stdout, stderr)
	case "npm":
		return runExportNPM(args[1:], stdout, stderr)
	case "backstage":
		return runExportBackstage(args[1:], stdout, stderr)
	case "okf":
		return runExportOKF(args[1:], stdin, stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "super export: unsupported target %q (want golang, npm, backstage, or okf)\n", args[0])
		return 2
	}
}

func runExportNPM(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("super export npm", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "directory containing package.json")
	name := flags.String("name", "", "workspace name; default is the package name")
	output := flags.String("output", "-", `output file; "-" writes stdout`)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		_, _ = fmt.Fprintln(stderr, "super export npm: positional arguments are not accepted; use --root DIR")
		return 2
	}
	document, err := npm.Export(*root, npm.Options{
		Name:      *name,
		CreatedAt: time.Now().UTC(),
		Generator: super.Generator{Name: "super export npm", Version: version},
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super export npm:", err)
		return 1
	}
	data, err := super.Marshal(document)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super export npm:", err)
		return 1
	}
	if *output == "-" {
		if err := writeComplete(stdout, data); err != nil {
			_, _ = fmt.Fprintln(stderr, "super export npm output:", err)
			return 1
		}
		return 0
	}
	if err := writeAtomic(*output, data); err != nil {
		_, _ = fmt.Fprintln(stderr, "super export npm:", err)
		return 1
	}
	summary := super.Inspect(document)
	_, _ = fmt.Fprintf(stdout, "SUPER export written: %s · %s · %d resources · %d relationships · %d findings\n",
		*output, summary.Digest, summary.Resources, summary.Relationships, summary.Findings)
	return 0
}

func runExportBackstage(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("super export backstage", flag.ContinueOnError)
	flags.SetOutput(stderr)
	entities := flags.String("entities", "", "entities JSON file from the catalog API (required)")
	name := flags.String("name", "", `workspace name; default is "backstage-catalog"`)
	output := flags.String("output", "-", `output file; "-" writes stdout`)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		_, _ = fmt.Fprintln(stderr, "super export backstage: positional arguments are not accepted; use --entities FILE")
		return 2
	}
	if strings.TrimSpace(*entities) == "" {
		_, _ = fmt.Fprintln(stderr, "super export backstage: --entities FILE is required")
		return 2
	}
	document, err := backstage.ExportFile(*entities, backstage.Options{
		Name:      *name,
		CreatedAt: time.Now().UTC(),
		Generator: super.Generator{Name: "super export backstage", Version: version},
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super export backstage:", err)
		return 1
	}
	data, err := super.Marshal(document)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super export backstage:", err)
		return 1
	}
	if *output == "-" {
		if err := writeComplete(stdout, data); err != nil {
			_, _ = fmt.Fprintln(stderr, "super export backstage output:", err)
			return 1
		}
		return 0
	}
	if err := writeAtomic(*output, data); err != nil {
		_, _ = fmt.Fprintln(stderr, "super export backstage:", err)
		return 1
	}
	summary := super.Inspect(document)
	_, _ = fmt.Fprintf(stdout, "SUPER export written: %s · %s · %d resources · %d relationships · %d findings\n",
		*output, summary.Digest, summary.Resources, summary.Relationships, summary.Findings)
	return 0
}

func runExportGolang(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("super export golang", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", "directory containing go.mod")
	name := flags.String("name", "", "workspace name; default is the module path")
	output := flags.String("output", "-", `output file; "-" writes stdout`)
	if err := flags.Parse(args); err != nil {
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

func runExportOKF(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("super export okf", flag.ContinueOnError)
	flags.SetOutput(stderr)
	output := flags.String("output", "", "output directory for the OKF bundle (required)")
	reportJSON := flags.Bool("report-json", false, "print a machine-readable projection report")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		_, _ = fmt.Fprintln(stderr, "super export okf: exactly one FILE or - is required")
		return 2
	}
	if strings.TrimSpace(*output) == "" || *output == "-" {
		_, _ = fmt.Fprintln(stderr, "super export okf: --output DIR is required; a bundle is a directory, not a stream")
		return 2
	}
	document, err := readInput(flags.Arg(0), stdin)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super export okf:", err)
		var validation *super.ValidationError
		if errors.As(err, &validation) {
			return 4
		}
		return 1
	}
	result, err := super.RenderOKF(document, super.OKFOptions{})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super export okf:", err)
		return 4
	}
	if err := writeBundle(*output, result.Files); err != nil {
		_, _ = fmt.Fprintln(stderr, "super export okf:", err)
		return 1
	}
	if *reportJSON {
		report := struct {
			super.OKFReport
			Output string `json:"output"`
		}{OKFReport: result.Report, Output: *output}
		encoder := json.NewEncoder(stdout)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(report); err != nil {
			_, _ = fmt.Fprintln(stderr, "super export okf report:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "OKF bundle written: %s · %d files · %d concepts · %s\n",
		*output, result.Report.Files,
		result.Report.ResourceConcepts+result.Report.FindingConcepts,
		result.Report.SourceDigest)
	return 0
}

// writeBundle writes rendered bundle files under an empty or new directory.
// Requiring an empty target keeps regeneration honest: concepts removed from a
// newer document can never linger as stale files from a previous bundle.
func writeBundle(directory string, files []super.OKFFile) error {
	directory = filepath.Clean(strings.TrimSpace(directory))
	if directory == "." || directory == "" {
		return errors.New("output directory is required")
	}
	if info, err := os.Stat(directory); err == nil {
		if !info.IsDir() {
			return errors.New("output must be a directory")
		}
		entries, err := os.ReadDir(directory)
		if err != nil {
			return fmt.Errorf("inspect output directory: %w", err)
		}
		if len(entries) > 0 {
			return errors.New("output directory must be empty so stale concepts never linger")
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect output directory: %w", err)
	}
	for _, file := range files {
		if err := safeBundlePath(file.Path); err != nil {
			return err
		}
		if err := writeAtomic(filepath.Join(directory, filepath.FromSlash(file.Path)), file.Data); err != nil {
			return err
		}
	}
	return nil
}

// safeBundlePath rejects traversal, absolute, and platform-hostile paths even
// though the SDK only mints safe segments; the writer stays safe on its own.
func safeBundlePath(path string) error {
	if path == "" || strings.HasPrefix(path, "/") || strings.Contains(path, "\\") {
		return fmt.Errorf("unsafe bundle path %q", path)
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return fmt.Errorf("unsafe bundle path %q", path)
		}
	}
	return nil
}
