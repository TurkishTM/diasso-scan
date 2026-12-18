// Command ai-inventory lists the AI / LLM vendors a repository sends data to,
// with file:line evidence, and drafts the AI section of security
// questionnaires. It reads files only: no network, no code execution.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
)

// globList is a repeatable string flag that also accepts comma-separated
// values, so `--ignore a --ignore b` and `--ignore a,b` both yield {a, b}.
type globList []string

func (g *globList) String() string { return strings.Join(*g, ",") }

func (g *globList) Set(v string) error {
	for _, part := range strings.Split(v, ",") {
		if part = strings.TrimSpace(part); part != "" {
			*g = append(*g, part)
		}
	}
	return nil
}

func main() {
	err := runAIInventory(os.Args[1:], os.Stdout)
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
	case errors.Is(err, errNewSubprocessor):
		fmt.Fprintf(os.Stderr, "ai-inventory: %v\n", err)
		os.Exit(3)
	default:
		fmt.Fprintf(os.Stderr, "ai-inventory: %v\n", err)
		os.Exit(1)
	}
}
