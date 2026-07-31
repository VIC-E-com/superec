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

	superec "github.com/VIC-E-com/superec"
)

func runDiagramSet(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("superec diagram-set", flag.ContinueOnError)
	flags.SetOutput(stderr)
	output := flags.String("output", "", "output directory for the architecture atlas (required)")
	reportJSON := flags.Bool("report-json", false, "print machine-readable atlas report")
	excludeFindings := flags.Bool("exclude-findings", false, "omit finding pages")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		_, _ = fmt.Fprintln(stderr, "superec diagram-set: exactly one FILE or - required")
		return 2
	}
	if strings.TrimSpace(*output) == "" || strings.TrimSpace(*output) == "-" {
		_, _ = fmt.Fprintln(stderr, "superec diagram-set: --output DIR is required; an atlas is a directory, not a stream")
		return 2
	}
	document, err := readInput(flags.Arg(0), stdin)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec diagram-set:", err)
		var validation *superec.ValidationError
		if errors.As(err, &validation) {
			return 4
		}
		return 1
	}
	result, err := superec.RenderDiagramSet(document, superec.DiagramSetOptions{ExcludeFindings: *excludeFindings})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec diagram-set:", err)
		return 4
	}
	if err := writeDiagramSetDirectory(*output, result.Files); err != nil {
		_, _ = fmt.Fprintln(stderr, "superec diagram-set:", err)
		return 1
	}
	if *reportJSON {
		report := struct {
			superec.DiagramSetReport
			Output string `json:"output"`
		}{DiagramSetReport: result.Report, Output: *output}
		encoder := json.NewEncoder(stdout)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(report); err != nil {
			_, _ = fmt.Fprintln(stderr, "superec diagram-set report:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "SUPEREC architecture atlas written: %s · %d pages · %d resources · %d relationships · %d findings · %s\n",
		*output, result.Report.Pages, result.Report.Totals.Resources, result.Report.Totals.Relationships,
		result.Report.Totals.Findings, result.Report.SourceDigest)
	return 0
}

// writeDiagramSetDirectory writes a complete set into a sibling temporary
// directory and publishes it with one rename. Existing non-empty directories,
// files, and symbolic links are never replaced.
func writeDiagramSetDirectory(directory string, files []superec.DiagramSetFile) (returnError error) {
	directory = filepath.Clean(strings.TrimSpace(directory))
	if directory == "." || directory == "" {
		return errors.New("output directory is required")
	}
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return fmt.Errorf("resolve output directory: %w", err)
	}
	parent := filepath.Dir(absolute)
	if parent == absolute {
		return errors.New("filesystem root cannot be an atlas output directory")
	}
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("create output parent: %w", err)
	}
	existingEmpty := false
	if info, err := os.Lstat(absolute); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return errors.New("output must be a real directory")
		}
		entries, err := os.ReadDir(absolute)
		if err != nil {
			return fmt.Errorf("inspect output directory: %w", err)
		}
		if len(entries) != 0 {
			return errors.New("output directory must be empty so stale pages never linger")
		}
		existingEmpty = true
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect output directory: %w", err)
	}

	temporary, err := os.MkdirTemp(parent, "."+filepath.Base(absolute)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temporary atlas: %w", err)
	}
	defer func() {
		if removeError := os.RemoveAll(temporary); returnError == nil && removeError != nil && !os.IsNotExist(removeError) {
			returnError = fmt.Errorf("remove temporary atlas: %w", removeError)
		}
	}()
	for _, file := range files {
		if err := safeBundlePath(file.Path); err != nil {
			return err
		}
		if err := writeAtomic(filepath.Join(temporary, filepath.FromSlash(file.Path)), file.Data); err != nil {
			return fmt.Errorf("write atlas file %s: %w", file.Path, err)
		}
	}
	if existingEmpty {
		if err := os.Remove(absolute); err != nil {
			return fmt.Errorf("prepare empty output directory: %w", err)
		}
	}
	if err := os.Rename(temporary, absolute); err != nil {
		if existingEmpty {
			_ = os.Mkdir(absolute, 0o755)
		}
		return fmt.Errorf("publish architecture atlas: %w", err)
	}
	return nil
}
