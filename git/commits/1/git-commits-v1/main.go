// Command git-commits-v1 applies version 1 of the commit convention.
//
//	git-commits-v1 check [--types <file>] <message-file>
//
// check reads a commit message and reports each way it doesn't follow the
// convention. Types come from the convention's types.yml, in the folder above
// this program, or from a project's own list given with --types for a message
// with a commits-types footer. It exits 0 when the message follows the
// convention, 1 when it doesn't or a type list can't be read, and 2 when it's
// called wrong.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const usage = "usage: git-commits-v1 check [--types <file>] <message-file>"

func main() {
	// The convention folder is the one above this program: git/commits/1/, whether
	// the program was built there or downloaded into the same place in a copy of
	// the conventions repo.
	conventionDir := ""
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		conventionDir = filepath.Dir(filepath.Dir(exe))
	}
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, conventionDir))
}

// run runs the command named in args and returns the exit status. conventionDir
// is the folder holding the convention's types.yml.
func run(args []string, stdout, stderr io.Writer, conventionDir string) int {
	if len(args) == 0 || args[0] != "check" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	return runCheck(args[1:], stderr, conventionDir)
}

// runCheck checks one message file and prints each problem it finds.
func runCheck(args []string, stderr io.Writer, conventionDir string) int {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	flags.SetOutput(io.Discard) // report problems with the arguments as the usage line below
	typesFile := flags.String("types", "", "a project's own type list, for a message with a commits-types footer")
	if err := flags.Parse(args); err != nil || flags.NArg() != 1 {
		fmt.Fprintln(stderr, usage)
		return 2
	}

	message, err := os.ReadFile(flags.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "git-commits-v1: can't read the message: %v\n", err)
		fmt.Fprintln(stderr, usage)
		return 2
	}

	replaced := *typesFile != ""
	listPath := *typesFile
	if !replaced {
		listPath = filepath.Join(conventionDir, "types.yml")
	}
	data, err := os.ReadFile(listPath)
	if err != nil {
		fmt.Fprintf(stderr, "git-commits-v1: can't read the type list: %v\n", err)
		return 1
	}
	list, err := LoadTypes(data)
	if err != nil {
		fmt.Fprintf(stderr, "git-commits-v1: %s: %v\n", listPath, err)
		return 1
	}

	problems := Check(string(message), list, replaced)
	for _, p := range problems {
		fmt.Fprintf(stderr, "git-commits-v1: %s\n", p)
	}
	if len(problems) > 0 {
		return 1
	}
	return 0
}
