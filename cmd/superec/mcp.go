package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/VIC-E-com/superec/internal/mcpserver"
)

func runMCP(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("superec mcp", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var allow allowListFlag
	flags.Var(&allow, "allow", "SUPEREC file the MCP server may read; repeatable and required at least once")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		_, _ = fmt.Fprintln(stderr, "superec mcp: positional arguments are not accepted; use --allow FILE")
		return 2
	}
	for _, file := range allow {
		info, err := os.Stat(file)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "superec mcp: inspect allowlisted file: %v\n", err)
			return 1
		}
		if !info.Mode().IsRegular() {
			_, _ = fmt.Fprintf(stderr, "superec mcp: %q is not a regular file\n", file)
			return 1
		}
	}
	server, err := mcpserver.New(allow, version)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "superec mcp:", err)
		return 2
	}
	if err := server.Serve(stdin, stdout); err != nil {
		_, _ = fmt.Fprintln(stderr, "superec mcp:", err)
		return 1
	}
	return 0
}

// allowListFlag collects repeated --allow files.
type allowListFlag []string

func (flag *allowListFlag) String() string {
	return fmt.Sprint([]string(*flag))
}

func (flag *allowListFlag) Set(value string) error {
	*flag = append(*flag, value)
	return nil
}
