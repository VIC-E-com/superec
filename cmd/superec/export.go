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

	superec "github.com/VIC-E-com/superec"
	"github.com/VIC-E-com/superec/internal/backstage"
	"github.com/VIC-E-com/superec/internal/lockfile/cargo"
	"github.com/VIC-E-com/superec/internal/lockfile/dotnet"
	"github.com/VIC-E-com/superec/internal/lockfile/golang"
	"github.com/VIC-E-com/superec/internal/lockfile/maven"
	"github.com/VIC-E-com/superec/internal/lockfile/npm"
	"github.com/VIC-E-com/superec/internal/lockfile/pypi"
)

// workspaceExporters are the directory-rooted ecosystem exporters. Each maps
// a source tree onto a sealed document through the shared CLI contract.
var workspaceExporters = map[string]struct {
	rootUsage string
	nameUsage string
	export    func(root string, options exportOptions) (*superec.Document, error)
}{
	"golang": {
		rootUsage: "directory containing go.mod",
		nameUsage: "workspace name; default is the module path",
		export: func(root string, options exportOptions) (*superec.Document, error) {
			return golang.Export(root, golang.Options{
				Name: options.name, CreatedAt: options.createdAt, Generator: options.generator,
			})
		},
	},
	"npm": {
		rootUsage: "directory containing package.json",
		nameUsage: "workspace name; default is the package name",
		export: func(root string, options exportOptions) (*superec.Document, error) {
			return npm.Export(root, npm.Options{
				Name: options.name, CreatedAt: options.createdAt, Generator: options.generator,
			})
		},
	},
	"dotnet": {
		rootUsage: "workspace directory containing project files",
		nameUsage: "workspace name; default is the root directory name",
		export: func(root string, options exportOptions) (*superec.Document, error) {
			return dotnet.Export(root, dotnet.Options{
				Name: options.name, CreatedAt: options.createdAt, Generator: options.generator,
			})
		},
	},
	"maven": {
		rootUsage: "directory containing pom.xml",
		nameUsage: "workspace name; default is groupId:artifactId",
		export: func(root string, options exportOptions) (*superec.Document, error) {
			return maven.Export(root, maven.Options{
				Name: options.name, CreatedAt: options.createdAt, Generator: options.generator,
			})
		},
	},
	"pypi": {
		rootUsage: "directory containing requirements.txt",
		nameUsage: "workspace name; default is the root directory name",
		export: func(root string, options exportOptions) (*superec.Document, error) {
			return pypi.Export(root, pypi.Options{
				Name: options.name, CreatedAt: options.createdAt, Generator: options.generator,
			})
		},
	},
	"cargo": {
		rootUsage: "directory containing Cargo.toml",
		nameUsage: "workspace name; default is the crate name",
		export: func(root string, options exportOptions) (*superec.Document, error) {
			return cargo.Export(root, cargo.Options{
				Name: options.name, CreatedAt: options.createdAt, Generator: options.generator,
			})
		},
	},
}

type exportOptions struct {
	name      string
	createdAt time.Time
	generator superec.Generator
}

const exportTargets = "golang, npm, dotnet, maven, pypi, cargo, backstage, okf"

func runExport(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintf(stderr, "superec export: a target is required (%s)\n", exportTargets)
		return 2
	}
	if exporter, exists := workspaceExporters[args[0]]; exists {
		return runWorkspaceExport(args[0], exporter.rootUsage, exporter.nameUsage, exporter.export,
			args[1:], stdout, stderr)
	}
	switch args[0] {
	case "backstage":
		return runExportBackstage(args[1:], stdout, stderr)
	case "okf":
		return runExportOKF(args[1:], stdin, stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "superec export: unsupported target %q (want %s)\n", args[0], exportTargets)
		return 2
	}
}

func runWorkspaceExport(
	target, rootUsage, nameUsage string,
	export func(string, exportOptions) (*superec.Document, error),
	args []string, stdout, stderr io.Writer,
) int {
	command := "superec export " + target
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", ".", rootUsage)
	name := flags.String("name", "", nameUsage)
	output := flags.String("output", "-", `output file; "-" writes stdout`)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		_, _ = fmt.Fprintf(stderr, "%s: positional arguments are not accepted; use --root DIR\n", command)
		return 2
	}
	document, err := export(*root, exportOptions{
		name:      *name,
		createdAt: time.Now().UTC(),
		generator: superec.Generator{Name: command, Version: version},
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: %v\n", command, err)
		return 1
	}
	return writeExportedDocument(command, *output, document, stdout, stderr)
}

func writeExportedDocument(command, output string, document *superec.Document, stdout, stderr io.Writer) int {
	data, err := superec.Marshal(document)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: %v\n", command, err)
		return 1
	}
	if output == "-" {
		if err := writeComplete(stdout, data); err != nil {
			_, _ = fmt.Fprintf(stderr, "%s output: %v\n", command, err)
			return 1
		}
		return 0
	}
	if err := writeAtomic(output, data); err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: %v\n", command, err)
		return 1
	}
	summary := superec.Inspect(document)
	_, _ = fmt.Fprintf(stdout, "SUPEREC export written: %s · %s · %d resources · %d relationships · %d findings\n",
		output, summary.Digest, summary.Resources, summary.Relationships, summary.Findings)
	return 0
}

func runExportBackstage(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("superec export backstage", flag.ContinueOnError)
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
		_, _ = fmt.Fprintln(stderr, "superec export backstage: positional arguments are not accepted; use --entities FILE")
		return 2
	}
	if strings.TrimSpace(*entities) == "" {
		_, _ = fmt.Fprintln(stderr, "superec export backstage: --entities FILE is required")
		return 2
	}
	document, err := backstage.ExportFile(*entities, backstage.Options{
		Name:      *name,
		CreatedAt: time.Now().UTC(),
		Generator: superec.Generator{Name: "superec export backstage", Version: version},
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec export backstage:", err)
		return 1
	}
	return writeExportedDocument("superec export backstage", *output, document, stdout, stderr)
}

func runExportOKF(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("superec export okf", flag.ContinueOnError)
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
		_, _ = fmt.Fprintln(stderr, "superec export okf: exactly one FILE or - is required")
		return 2
	}
	if strings.TrimSpace(*output) == "" || *output == "-" {
		_, _ = fmt.Fprintln(stderr, "superec export okf: --output DIR is required; a bundle is a directory, not a stream")
		return 2
	}
	document, err := readInput(flags.Arg(0), stdin)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec export okf:", err)
		var validation *superec.ValidationError
		if errors.As(err, &validation) {
			return 4
		}
		return 1
	}
	result, err := superec.RenderOKF(document, superec.OKFOptions{})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec export okf:", err)
		return 4
	}
	if err := writeBundle(*output, result.Files); err != nil {
		_, _ = fmt.Fprintln(stderr, "superec export okf:", err)
		return 1
	}
	if *reportJSON {
		report := struct {
			superec.OKFReport
			Output string `json:"output"`
		}{OKFReport: result.Report, Output: *output}
		encoder := json.NewEncoder(stdout)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(report); err != nil {
			_, _ = fmt.Fprintln(stderr, "superec export okf report:", err)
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
func writeBundle(directory string, files []superec.OKFFile) error {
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
