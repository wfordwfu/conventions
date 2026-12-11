// Command convention applies the conventions in this repository: it checks work
// against them, and helps produce work that follows them.
//
// It only dispatches. Each convention, and each major version of one, is meant to
// be a self-contained package under internal/, sharing no code with the others, so
// a new version can change anything without touching the old ones.
package main

import (
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
)

// A convention the dispatcher knows: how to describe it, and what to run.
type convention struct {
	summary string
	run     func(args []string, stdout, stderr io.Writer) int
}

var conventions = map[string]convention{
	"commits": {
		summary: "commit messages (git/commits)",
		run: func(args []string, stdout, stderr io.Writer) int {
			fmt.Fprintln(stderr, "convention commits: no commands yet")
			return 2
		},
	},
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run hands the arguments to the named convention and returns the exit status.
// Without a convention it knows, it prints what it knows and returns 2.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: convention <convention> <command> [arguments]")
		listConventions(stderr)
		return 2
	}
	c, ok := conventions[args[0]]
	if !ok {
		fmt.Fprintf(stderr, "convention: unknown convention %q\n", args[0])
		listConventions(stderr)
		return 2
	}
	return c.run(args[1:], stdout, stderr)
}

// listConventions prints the conventions the dispatcher knows, in name order.
func listConventions(w io.Writer) {
	fmt.Fprintln(w, "conventions:")
	for _, name := range slices.Sorted(maps.Keys(conventions)) {
		fmt.Fprintf(w, "  %-10s %s\n", name, conventions[name].summary)
	}
}
