package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	superec "github.com/VIC-E-com/superec"
)

func runQuery(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(stderr, "superec query: a query kind is required (blast-radius, governs, owners, path, node)")
		return 2
	}
	kind := superec.QueryKind(args[0])
	switch kind {
	case superec.QueryBlastRadius, superec.QueryGoverns, superec.QueryOwners, superec.QueryPath, superec.QueryNode:
	default:
		_, _ = fmt.Fprintf(stderr, "superec query: unknown query kind %q (want blast-radius, governs, owners, path, or node)\n", args[0])
		return 2
	}

	flags := flag.NewFlagSet("superec query "+string(kind), flag.ContinueOnError)
	flags.SetOutput(stderr)
	from := flags.String("from", "", "origin resource ID (blast-radius, path)")
	to := flags.String("to", "", "target resource ID (path)")
	edgeTypes := flags.String("edge-types", "", "comma-separated relationship types to traverse (blast-radius, path)")
	states := flags.String("states", "", "comma-separated relationship states to traverse")
	maxDepth := flags.Int("max-depth", 0, "maximum traversal hops; 0 traverses without a depth bound")
	asJSON := flags.Bool("json", false, "print the machine-readable superec-query-report/0")
	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	options := superec.QueryOptions{Kind: kind, From: *from, To: *to, MaxDepth: *maxDepth}
	var input string
	switch kind {
	case superec.QueryGoverns, superec.QueryOwners, superec.QueryNode:
		if flags.NArg() != 2 {
			_, _ = fmt.Fprintf(stderr, "superec query %s: exactly one resource ID and one FILE or - are required\n", kind)
			return 2
		}
		options.ID = flags.Arg(0)
		input = flags.Arg(1)
	default:
		if flags.NArg() != 1 {
			_, _ = fmt.Fprintf(stderr, "superec query %s: exactly one FILE or - is required\n", kind)
			return 2
		}
		input = flags.Arg(0)
	}
	var err error
	if options.EdgeTypes, err = parseTokenListFlag(*edgeTypes); err != nil {
		_, _ = fmt.Fprintf(stderr, "superec query %s: --edge-types: %v\n", kind, err)
		return 2
	}
	if options.States, err = parseTokenListFlag(*states); err != nil {
		_, _ = fmt.Fprintf(stderr, "superec query %s: --states: %v\n", kind, err)
		return 2
	}

	document, err := readInput(input, stdin)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "superec query %s: %v\n", kind, err)
		var validation *superec.ValidationError
		if errors.As(err, &validation) {
			return 4
		}
		return 1
	}
	report, err := superec.Query(document, options)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "superec query %s: %v\n", kind, err)
		return 4
	}
	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(report); err != nil {
			_, _ = fmt.Fprintln(stderr, "superec query report:", err)
			return 1
		}
		return 0
	}
	printQueryReport(stdout, report)
	return 0
}

// parseTokenListFlag splits a comma-separated flag into trimmed tokens. Empty
// input means "no restriction"; empty items are usage errors.
func parseTokenListFlag(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	parts := strings.Split(value, ",")
	tokens := make([]string, 0, len(parts))
	for _, part := range parts {
		token := strings.TrimSpace(part)
		if token == "" {
			return nil, fmt.Errorf("empty token in %q", value)
		}
		tokens = append(tokens, token)
	}
	return tokens, nil
}

func printQueryReport(stdout io.Writer, report *superec.QueryReport) {
	echo := report.Query
	if echo.Kind == superec.QueryNode {
		printQueryNode(stdout, report)
		return
	}
	if echo.Kind == superec.QueryPath && (report.PathComplete == nil || !*report.PathComplete) {
		_, _ = fmt.Fprintf(stdout, "SUPEREC query path · no directed path from %s to %s · %s\n",
			strconv.Quote(echo.From), strconv.Quote(echo.To), report.SourceDigest)
		return
	}
	summary := fmt.Sprintf("SUPEREC query %s · %d results · %s", echo.Kind, len(report.Results), report.SourceDigest)
	if echo.Kind == superec.QueryPath {
		summary = fmt.Sprintf("SUPEREC query path · complete · %d hops · %s", len(report.Results)-1, report.SourceDigest)
	}
	_, _ = fmt.Fprintln(stdout, summary)
	for _, result := range report.Results {
		_, _ = fmt.Fprintf(stdout, "- %s (%s) %s depth=%d%s\n",
			result.ID, result.Kind, strconv.Quote(result.UntrustedName), result.Depth, queryViaText(result.Via))
	}
}

func printQueryNode(stdout io.Writer, report *superec.QueryReport) {
	node := report.Node
	_, _ = fmt.Fprintf(stdout, "SUPEREC query node · %s (%s) %s · %d edges · %d findings · %s\n",
		node.ID, node.Kind, strconv.Quote(node.UntrustedName), len(node.Edges), len(node.Findings), report.SourceDigest)
	for _, edge := range node.Edges {
		_, _ = fmt.Fprintf(stdout, "- %s %s -[%s/%s]-> %s\n",
			edge.Direction, edge.From, edge.Type, edge.State, edge.To)
	}
	for _, finding := range node.Findings {
		_, _ = fmt.Fprintf(stdout, "- finding %s (%s/%s/%s) %s\n",
			finding.ID, finding.Severity, finding.Status, finding.Confidence, strconv.Quote(finding.UntrustedTitle))
	}
}

func queryViaText(edge *superec.QueryEdge) string {
	if edge == nil {
		return ""
	}
	return fmt.Sprintf(" via %s -[%s/%s]-> %s", edge.From, edge.Type, edge.State, edge.To)
}
