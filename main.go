// cronnext: cron expression calculator and explainer.
//
// Usage:
//
//	cronnext next    <expr> [--from RFC3339] [--count N] [--json]
//	cronnext validate <expr>
//	cronnext explain <expr>
//	cronnext mcp                       serve the same operations over MCP stdio
//	cronnext --help
//
// All computation is local and deterministic: the reference time is an
// explicit input (--from, defaulting to now only for CLI convenience).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "cronnext:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		usage()
		return fmt.Errorf("no command given")
	}
	switch args[0] {
	case "next":
		return cmdNext(args[1:])
	case "validate":
		return cmdValidate(args[1:])
	case "explain":
		return cmdExplain(args[1:])
	case "mcp":
		return serveMCP()
	case "-h", "--help", "help":
		usage()
		return nil
	default:
		usage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `cronnext - cron expression calculator

Commands:
  next <expr> [--from RFC3339] [--count N] [--json]
      Print the next N run times strictly after --from (default: now).
  validate <expr>
      Print "valid" or the parse error.
  explain <expr>
      Print a plain-English summary of the expression.
  mcp
      Serve cron_next, cron_validate, and cron_explain over MCP stdio.

Expressions are standard 5-field cron (minute hour day-of-month month
day-of-week) with lists, ranges, steps, month/weekday names, and the
@daily/@hourly/@weekly/@monthly/@yearly/@midnight descriptors.
`)
}

func joinExpr(args []string) (string, []string) {
	// Accept both `cronnext next "*/5 * * * *"` and unquoted fields.
	var exprParts []string
	var rest []string
	for i, a := range args {
		if strings.HasPrefix(a, "-") {
			rest = args[i:]
			break
		}
		exprParts = append(exprParts, a)
	}
	if rest == nil {
		rest = []string{}
	}
	return strings.Join(exprParts, " "), rest
}

func cmdNext(args []string) error {
	expr, rest := joinExpr(args)
	fs := flag.NewFlagSet("next", flag.ContinueOnError)
	fromStr := fs.String("from", "", "reference time (RFC3339); default now")
	count := fs.Int("count", 1, "number of run times to print")
	asJSON := fs.Bool("json", false, "emit JSON")
	if err := fs.Parse(rest); err != nil {
		return err
	}
	if expr == "" && fs.NArg() > 0 {
		expr = strings.Join(fs.Args(), " ")
	}
	s, err := Parse(expr)
	if err != nil {
		return err
	}
	from := time.Now()
	if *fromStr != "" {
		from, err = time.Parse(time.RFC3339, *fromStr)
		if err != nil {
			return fmt.Errorf("--from: %w", err)
		}
	}
	times, err := s.NextN(from, *count)
	if err != nil {
		return err
	}
	if *asJSON {
		strs := make([]string, len(times))
		for i, t := range times {
			strs[i] = t.Format(time.RFC3339)
		}
		enc := json.NewEncoder(os.Stdout)
		return enc.Encode(map[string]any{"expression": expr, "next": strs})
	}
	for _, t := range times {
		fmt.Println(t.Format(time.RFC3339))
	}
	return nil
}

func cmdValidate(args []string) error {
	expr := strings.Join(args, " ")
	if _, err := Parse(expr); err != nil {
		fmt.Println("invalid:", err)
		os.Exit(2)
	}
	fmt.Println("valid")
	return nil
}

func cmdExplain(args []string) error {
	expr := strings.Join(args, " ")
	s, err := Parse(expr)
	if err != nil {
		return err
	}
	fmt.Println(s.Explain())
	return nil
}
