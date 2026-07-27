package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	superec "github.com/VIC-E-com/superec"
)

func runDiagram(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("superec diagram", flag.ContinueOnError)
	flags.SetOutput(stderr)
	format := flags.String("format", string(superec.DiagramFormatMermaid), "diagram format")
	detail := flags.String("detail", string(superec.DiagramDetailAuto), "detail level: auto, overview, standard, or complete")
	output := flags.String("output", "-", `output file; "-" writes stdout`)
	reportJSON := flags.Bool("report-json", false, "print machine-readable projection report; requires file output")
	excludeFindings := flags.Bool("exclude-findings", false, "omit finding nodes and edges")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		_, _ = fmt.Fprintln(stderr, "superec diagram: exactly one FILE or - required")
		return 2
	}

	input := flags.Arg(0)
	if *reportJSON && *output == "-" {
		_, _ = fmt.Fprintln(stderr, "superec diagram: --report-json requires --output FILE so stdout remains unambiguous")
		return 2
	}
	if input != "-" && *output != "-" {
		same, err := pathsReferSameFile(input, *output)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "superec diagram:", err)
			return 1
		}
		if same {
			_, _ = fmt.Fprintln(stderr, "superec diagram: output must not replace the SUPEREC input file")
			return 1
		}
	}

	document, err := readInput(input, stdin)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec diagram:", err)
		var validation *superec.ValidationError
		if errors.As(err, &validation) {
			return 4
		}
		return 1
	}
	result, err := superec.RenderDiagramResult(document, superec.DiagramOptions{
		Format:          superec.DiagramFormat(*format),
		Detail:          superec.DiagramDetail(*detail),
		ExcludeFindings: *excludeFindings,
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec diagram:", err)
		return 4
	}
	if *output == "-" {
		if err := writeComplete(stdout, result.Data); err != nil {
			_, _ = fmt.Fprintln(stderr, "superec diagram output:", err)
			return 1
		}
		return 0
	}
	if err := writeAtomic(*output, result.Data); err != nil {
		_, _ = fmt.Fprintln(stderr, "superec diagram:", err)
		return 1
	}
	if *reportJSON {
		report := struct {
			superec.DiagramReport
			Output string `json:"output"`
		}{DiagramReport: result.Report, Output: *output}
		encoder := json.NewEncoder(stdout)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(report); err != nil {
			_, _ = fmt.Fprintln(stderr, "superec diagram report:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "SUPEREC diagram written: %s\n", *output)
	return 0
}

func writeComplete(writer io.Writer, data []byte) error {
	written, err := writer.Write(data)
	if err != nil {
		return err
	}
	if written != len(data) {
		return io.ErrShortWrite
	}
	return nil
}

func pathsReferSameFile(input, output string) (bool, error) {
	inputAbsolute, err := filepath.Abs(filepath.Clean(strings.TrimSpace(input)))
	if err != nil {
		return false, fmt.Errorf("resolve input path: %w", err)
	}
	outputAbsolute, err := filepath.Abs(filepath.Clean(strings.TrimSpace(output)))
	if err != nil {
		return false, fmt.Errorf("resolve output path: %w", err)
	}
	if (runtime.GOOS == "windows" && strings.EqualFold(inputAbsolute, outputAbsolute)) || inputAbsolute == outputAbsolute {
		return true, nil
	}
	inputInfo, err := os.Stat(inputAbsolute)
	if err != nil {
		return false, fmt.Errorf("inspect input: %w", err)
	}
	outputInfo, err := os.Stat(outputAbsolute)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect output: %w", err)
	}
	return os.SameFile(inputInfo, outputInfo), nil
}
