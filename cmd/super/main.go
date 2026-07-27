package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	super "vic-e.com/super"
)

var version = "dev"

const usage = `SUPER reference CLI

Usage:
  super validate     [--json] [--advisory] FILE|-
  super inspect      [--json] [--advisory] FILE|-
  super diagram      [--format mermaid] [--detail auto|overview|standard|complete] [--output FILE|-] [--report-json] FILE|-
  super context      [--format markdown|json] [--budget-bytes N] [--focus RESOURCE_ID ...] [--depth N]
                     [--include workspace,relationships,findings] [--output FILE|-] [--report-json] FILE|-
  super query        blast-radius --from ID [--edge-types a,b] [--states a,b] [--max-depth N] [--json] FILE|-
  super query        governs|owners ID [--states a,b] [--max-depth N] [--json] FILE|-
  super query        path --from A --to B [--edge-types a,b] [--states a,b] [--max-depth N] [--json] FILE|-
  super query        node ID [--json] FILE|-
  super diff         [--json] [--kinds resources,relationships,findings] OLD_FILE NEW_FILE
  super export       golang --root DIR [--name NAME] [--output FILE|-]
  super export       npm --root DIR [--name NAME] [--output FILE|-]
  super export       backstage --entities FILE [--name NAME] [--output FILE|-]
  super export       okf --output DIR [--report-json] FILE|-
  super mcp          --allow FILE [--allow FILE ...]
  super index        plan [--output FILE|-] FILE|-
  super index        verify --manifest FILE [--json] FILE|-
  super canonicalize [--output FILE|-] FILE|-
  super migrate      [--target VERSION] [--output FILE|-] FILE|-
  super version      [--json]

Exit codes:
  0 success
  1 operational or output failure
  2 invalid command usage
  4 invalid or nonconforming SUPER document`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) (exitCode int) {
	defer func() {
		if recovered := recover(); recovered != nil {
			_, _ = fmt.Fprintln(stderr, "super: unexpected internal error")
			_, _ = fmt.Fprintln(stderr, string(debug.Stack()))
			exitCode = 1
		}
	}()
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		_, _ = fmt.Fprintln(stdout, usage)
		return 0
	}
	switch args[0] {
	case "validate":
		return runValidate(args[1:], stdin, stdout, stderr, false)
	case "inspect":
		return runValidate(args[1:], stdin, stdout, stderr, true)
	case "diagram":
		return runDiagram(args[1:], stdin, stdout, stderr)
	case "context":
		return runContext(args[1:], stdin, stdout, stderr)
	case "query":
		return runQuery(args[1:], stdin, stdout, stderr)
	case "diff":
		return runDiff(args[1:], stdin, stdout, stderr)
	case "export":
		return runExport(args[1:], stdin, stdout, stderr)
	case "mcp":
		return runMCP(args[1:], stdin, stdout, stderr)
	case "index":
		return runIndex(args[1:], stdin, stdout, stderr)
	case "canonicalize":
		return runCanonicalize(args[1:], stdin, stdout, stderr)
	case "migrate":
		return runMigrate(args[1:], stdin, stdout, stderr)
	case "version":
		return runVersion(args[1:], stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "super: unknown command %q\n\n%s\n", args[0], usage)
		return 2
	}
}

func runValidate(args []string, stdin io.Reader, stdout, stderr io.Writer, inspect bool) int {
	name := "validate"
	if inspect {
		name = "inspect"
	}
	flags := flag.NewFlagSet("super "+name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	asJSON := flags.Bool("json", false, "print a machine-readable result")
	advisory := flags.Bool("advisory", false, "also report tokens outside the core vocabularies; never changes the exit code")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		_, _ = fmt.Fprintf(stderr, "super %s: exactly one FILE or - is required\n", name)
		return 2
	}
	document, err := readInput(flags.Arg(0), stdin)
	if err != nil {
		if *asJSON {
			_ = json.NewEncoder(stdout).Encode(map[string]any{"valid": false, "error": err.Error()})
		} else {
			_, _ = fmt.Fprintf(stderr, "SUPER invalid: %v\n", err)
		}
		var validation *super.ValidationError
		if errors.As(err, &validation) {
			return 4
		}
		return 1
	}
	summary := super.Inspect(document)
	var advisories []super.VocabularyAdvisory
	if *advisory {
		advisories, err = super.VocabularyAdvisories(document)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "super %s: %v\n", name, err)
			return 4
		}
	}
	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetEscapeHTML(false)
		encoder.SetIndent("", "  ")
		if *advisory {
			result := struct {
				super.Summary
				Advisories []super.VocabularyAdvisory `json:"advisories"`
			}{Summary: summary, Advisories: advisories}
			if err := encoder.Encode(result); err != nil {
				_, _ = fmt.Fprintln(stderr, "super output:", err)
				return 1
			}
			return 0
		}
		if err := encoder.Encode(summary); err != nil {
			_, _ = fmt.Fprintln(stderr, "super output:", err)
			return 1
		}
		return 0
	}
	if inspect {
		_, _ = fmt.Fprintf(stdout,
			"SUPER %s · %s · %s · %d resources · %d relationships · %d findings\nDigest: %s\n",
			summary.SpecVersion, summary.Profile, fallback(summary.WorkspaceName, "unnamed workspace"),
			summary.Resources, summary.Relationships, summary.Findings, summary.Digest)
	} else {
		_, _ = fmt.Fprintf(stdout, "SUPER valid · %s · %s · %s\n", summary.SpecVersion, summary.Profile, summary.Digest)
	}
	if *advisory {
		for _, item := range advisories {
			_, _ = fmt.Fprintf(stdout, "SUPER advisory: %s: %s\n", item.Path, item.Message)
		}
		if len(advisories) == 0 {
			_, _ = fmt.Fprintln(stdout, "SUPER advisory: every token is in the core vocabularies")
		}
	}
	return 0
}

func runCanonicalize(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("super canonicalize", flag.ContinueOnError)
	flags.SetOutput(stderr)
	output := flags.String("output", "-", `output file; "-" writes stdout`)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		_, _ = fmt.Fprintln(stderr, "super canonicalize: exactly one FILE or - is required")
		return 2
	}
	data, err := readRawInput(flags.Arg(0), stdin)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super canonicalize:", err)
		return 1
	}
	if _, err := super.Parse(data); err != nil {
		_, _ = fmt.Fprintln(stderr, "super canonicalize:", err)
		return 4
	}
	canonical, err := super.Canonicalize(data)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "super canonicalize:", err)
		return 4
	}
	canonical = append(canonical, '\n')
	if *output == "-" {
		if _, err := stdout.Write(canonical); err != nil {
			_, _ = fmt.Fprintln(stderr, "super canonicalize output:", err)
			return 1
		}
		return 0
	}
	if err := writeAtomic(*output, canonical); err != nil {
		_, _ = fmt.Fprintln(stderr, "super canonicalize:", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Canonical SUPER written: %s\n", *output)
	return 0
}

func runVersion(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("super version", flag.ContinueOnError)
	flags.SetOutput(stderr)
	asJSON := flags.Bool("json", false, "print machine-readable version information")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		_, _ = fmt.Fprintln(stderr, "super version: positional arguments are not accepted")
		return 2
	}
	if *asJSON {
		if err := json.NewEncoder(stdout).Encode(map[string]string{
			"cliVersion": version, "specVersion": super.SpecVersion,
		}); err != nil {
			_, _ = fmt.Fprintln(stderr, "super version output:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "super %s (SUPER specification %s)\n", version, super.SpecVersion)
	return 0
}

func readInput(filename string, stdin io.Reader) (*super.Document, error) {
	if filename == "-" {
		return super.Read(stdin)
	}
	return super.ReadFile(filename)
}

func readRawInput(filename string, stdin io.Reader) ([]byte, error) {
	var reader io.Reader
	if filename == "-" {
		reader = stdin
	} else {
		info, err := os.Stat(filename)
		if err != nil {
			return nil, fmt.Errorf("inspect input: %w", err)
		}
		if !info.Mode().IsRegular() {
			return nil, errors.New("input must be a regular file")
		}
		file, err := os.Open(filename)
		if err != nil {
			return nil, fmt.Errorf("open input: %w", err)
		}
		defer file.Close()
		reader = file
	}
	data, err := io.ReadAll(io.LimitReader(reader, super.MaxDocumentBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}
	if len(data) > super.MaxDocumentBytes {
		return nil, fmt.Errorf("input exceeds %d-byte limit", super.MaxDocumentBytes)
	}
	return data, nil
}

func writeAtomic(filename string, data []byte) (returnError error) {
	filename = filepath.Clean(strings.TrimSpace(filename))
	if filename == "." || filename == "" {
		return errors.New("output filename is required")
	}
	directory := filepath.Dir(filename)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if info, err := os.Lstat(filename); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return errors.New("refusing to replace a symbolic link or non-regular output")
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect output: %w", err)
	}
	temporary, err := os.CreateTemp(directory, "."+filepath.Base(filename)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temporary output: %w", err)
	}
	temporaryName := temporary.Name()
	defer func() {
		_ = temporary.Close()
		if removeError := os.Remove(temporaryName); returnError == nil && removeError != nil && !os.IsNotExist(removeError) {
			returnError = fmt.Errorf("remove temporary output: %w", removeError)
		}
	}()
	if err := temporary.Chmod(0o644); err != nil {
		return fmt.Errorf("set output permissions: %w", err)
	}
	if _, err := temporary.Write(data); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		return fmt.Errorf("flush output: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close output: %w", err)
	}
	if err := os.Rename(temporaryName, filename); err != nil {
		return fmt.Errorf("replace output: %w", err)
	}
	return nil
}

func fallback(value, fallbackValue string) string {
	if value == "" {
		return fallbackValue
	}
	return value
}
