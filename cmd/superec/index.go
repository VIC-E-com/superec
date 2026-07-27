package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	superec "github.com/VIC-E-com/superec"
)

func runIndex(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(stderr, "superec index: a subcommand is required (plan, verify)")
		return 2
	}
	switch args[0] {
	case "plan":
		return runIndexPlan(args[1:], stdin, stdout, stderr)
	case "verify":
		return runIndexVerify(args[1:], stdin, stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "superec index: unsupported subcommand %q (want plan or verify)\n", args[0])
		return 2
	}
}

func runIndexPlan(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("superec index plan", flag.ContinueOnError)
	flags.SetOutput(stderr)
	output := flags.String("output", "-", `output file; "-" writes stdout`)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		_, _ = fmt.Fprintln(stderr, "superec index plan: exactly one FILE or - is required")
		return 2
	}
	document, err := readInput(flags.Arg(0), stdin)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec index plan:", err)
		var validation *superec.ValidationError
		if errors.As(err, &validation) {
			return 4
		}
		return 1
	}
	plan, err := superec.BuildIndexPlan(document)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec index plan:", err)
		return 4
	}
	data, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec index plan:", err)
		return 1
	}
	data = append(data, '\n')
	if *output == "-" {
		if err := writeComplete(stdout, data); err != nil {
			_, _ = fmt.Fprintln(stderr, "superec index plan output:", err)
			return 1
		}
		return 0
	}
	if err := writeAtomic(*output, data); err != nil {
		_, _ = fmt.Fprintln(stderr, "superec index plan:", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "SUPEREC index plan written: %s · %d entries · %s\n",
		*output, len(plan.Entries), plan.SourceDigest)
	return 0
}

// indexFileCheck reports one sidecar payload file's digest verification.
type indexFileCheck struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
}

func runIndexVerify(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("superec index verify", flag.ContinueOnError)
	flags.SetOutput(stderr)
	manifestPath := flags.String("manifest", "", "sidecar manifest.json to verify (required)")
	reportJSON := flags.Bool("json", false, "print the machine-readable verification report")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		_, _ = fmt.Fprintln(stderr, "superec index verify: exactly one FILE or - is required")
		return 2
	}
	if *manifestPath == "" {
		_, _ = fmt.Fprintln(stderr, "superec index verify: --manifest FILE is required")
		return 2
	}
	document, err := readInput(flags.Arg(0), stdin)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec index verify:", err)
		var validation *superec.ValidationError
		if errors.As(err, &validation) {
			return 4
		}
		return 1
	}
	manifestData, err := os.ReadFile(*manifestPath)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec index verify:", err)
		return 1
	}
	manifest, err := superec.ParseIndexManifest(manifestData)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec index verify:", err)
		return 4
	}
	verification, err := superec.VerifyIndexManifest(document, manifestData)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec index verify:", err)
		return 4
	}
	fileChecks := verifyIndexFiles(filepath.Dir(*manifestPath), manifest.Files)
	filesOK := true
	for _, check := range fileChecks {
		if !check.OK {
			filesOK = false
		}
	}
	fresh := verification.Valid && filesOK
	if *reportJSON {
		report := struct {
			superec.IndexVerification
			FileChecks []indexFileCheck `json:"fileChecks,omitempty"`
			Fresh      bool             `json:"fresh"`
		}{IndexVerification: *verification, FileChecks: fileChecks, Fresh: fresh}
		encoder := json.NewEncoder(stdout)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(report); err != nil {
			_, _ = fmt.Fprintln(stderr, "superec index verify report:", err)
			return 1
		}
	} else {
		_, _ = fmt.Fprintf(stdout, "SUPEREC index verify: digest match %t · fresh entries %d · stale %d · unknown %d · uncovered %d · payload files ok %t\n",
			verification.SourceDigestMatches, verification.FreshEntries,
			len(verification.StaleEntries), len(verification.UnknownEntries),
			verification.UncoveredResources, filesOK)
	}
	if !fresh {
		if !*reportJSON {
			_, _ = fmt.Fprintln(stdout, "index is STALE — discard it and rebuild from a current plan")
		}
		return 1
	}
	if !*reportJSON {
		_, _ = fmt.Fprintln(stdout, "index is FRESH")
	}
	return 0
}

// verifyIndexFiles digest-checks sidecar payload files named by the manifest,
// resolved against the manifest's own directory. Traversal-unsafe names and
// unsupported digest algorithms fail closed.
func verifyIndexFiles(directory string, files []superec.IndexFileDigest) []indexFileCheck {
	checks := make([]indexFileCheck, 0, len(files))
	for _, file := range files {
		check := indexFileCheck{Name: file.Name}
		switch {
		case safeBundlePath(file.Name) != nil:
			check.Detail = "unsafe file name"
		case len(file.Digest) < len("sha256:")+64 || file.Digest[:7] != "sha256:":
			check.Detail = "unsupported digest; want sha256:<hex>"
		default:
			digest, err := digestFile(filepath.Join(directory, filepath.FromSlash(file.Name)))
			switch {
			case err != nil:
				check.Detail = err.Error()
			case digest != file.Digest:
				check.Detail = "digest mismatch: file is " + digest
			default:
				check.OK = true
			}
		}
		checks = append(checks, check)
	}
	return checks
}

// digestFile streams a payload file through SHA-256 so verification memory
// stays constant regardless of embedding file size.
func digestFile(path string) (string, error) {
	handle, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = handle.Close() }()
	hasher := sha256.New()
	if _, err := io.Copy(hasher, handle); err != nil {
		return "", err
	}
	return "sha256:" + hex.EncodeToString(hasher.Sum(nil)), nil
}
