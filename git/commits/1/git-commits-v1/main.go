// Command git-commits-v1 applies version 1 of the commit convention.
//
//	git-commits-v1 check [--types <file>] <message-file>
//	git-commits-v1 write [--types <file>] <message-file>
//
// check reads a commit message and reports each way it doesn't follow the
// convention. It exits 0 when the message follows it, 1 when it doesn't or a type
// list can't be read, and 2 when it's called wrong.
//
// write asks for each part of a new message's first line, on standard input and
// output, and puts the line at the top of the message file, ready for an editor.
// It offers the scopes this repository has used. It exits 0 when it has written
// the line, 1 when it can't (the message already has text, the answers stopped
// early, or a type list can't be read), and 2 when it's called wrong.
//
// Both take their types from the convention's types.yml, in the folder above this
// program, or from a project's own list given with --types.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const usage = `usage: git-commits-v1 check [--types <file>] <message-file>
       git-commits-v1 write [--types <file>] <message-file>`

func main() {
	// The convention folder is the one above this program's folder: git/commits/1/,
	// whether the program was built there or downloaded into the same place in a
	// copy of the conventions repo.
	conventionDir := ""
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		conventionDir = filepath.Dir(filepath.Dir(exe))
	}
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, conventionDir))
}

// run runs the command named in args and returns the exit status. conventionDir
// is the folder holding the convention's types.yml.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer, conventionDir string) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	switch args[0] {
	case "check":
		return runCheck(args[1:], stderr, conventionDir)
	case "write":
		return runWrite(args[1:], stdin, stdout, stderr, conventionDir)
	default:
		fmt.Fprintln(stderr, usage)
		return 2
	}
}

// parseArgs reads a command's arguments: an optional --types file, then exactly
// one message file. ok is false when they don't fit.
func parseArgs(name string, args []string) (typesFile, messageFile string, ok bool) {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard) // problems with the arguments are reported as the usage
	types := flags.String("types", "", "a project's own type list, for a message with a commits-types footer")
	if err := flags.Parse(args); err != nil || flags.NArg() != 1 {
		return "", "", false
	}
	return *types, flags.Arg(0), true
}

// loadTypeList reads the type list in use: a project's own, when typesFile is
// given, or else the convention's types.yml. replaced says which.
func loadTypeList(typesFile, conventionDir string) (list TypeList, replaced bool, err error) {
	replaced = typesFile != ""
	path := typesFile
	if !replaced {
		path = filepath.Join(conventionDir, "types.yml")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return TypeList{}, replaced, fmt.Errorf("can't read the type list: %w", err)
	}
	if list, err = LoadTypes(data); err != nil {
		return TypeList{}, replaced, fmt.Errorf("%s: %w", path, err)
	}
	return list, replaced, nil
}

// runCheck checks one message file and prints each problem it finds.
func runCheck(args []string, stderr io.Writer, conventionDir string) int {
	typesFile, messageFile, ok := parseArgs("check", args)
	if !ok {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	message, err := os.ReadFile(messageFile)
	if err != nil {
		fmt.Fprintf(stderr, "git-commits-v1: can't read the message: %v\n", err)
		fmt.Fprintln(stderr, usage)
		return 2
	}
	list, replaced, err := loadTypeList(typesFile, conventionDir)
	if err != nil {
		fmt.Fprintf(stderr, "git-commits-v1: %v\n", err)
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

// runWrite asks for a new message's first line and puts it in the message file.
func runWrite(args []string, stdin io.Reader, stdout, stderr io.Writer, conventionDir string) int {
	typesFile, messageFile, ok := parseArgs("write", args)
	if !ok {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	message, err := os.ReadFile(messageFile)
	if err != nil {
		fmt.Fprintf(stderr, "git-commits-v1: can't read the message: %v\n", err)
		fmt.Fprintln(stderr, usage)
		return 2
	}
	// Refuse before asking anything, so no one answers questions for nothing.
	if len(messageLines(string(message))) > 0 {
		fmt.Fprintln(stderr, "git-commits-v1: the message already has text; write only fills in a new one")
		return 1
	}
	list, _, err := loadTypeList(typesFile, conventionDir)
	if err != nil {
		fmt.Fprintf(stderr, "git-commits-v1: %v\n", err)
		return 1
	}

	header, err := Compose(stdin, stdout, list, ScopesFromSubjects(recentSubjects()))
	if err != nil {
		fmt.Fprintf(stderr, "git-commits-v1: %v; the message was left as it was\n", err)
		return 1
	}
	updated, err := WithHeader(string(message), header)
	if err == nil {
		err = os.WriteFile(messageFile, []byte(updated), 0o644)
	}
	if err != nil {
		fmt.Fprintf(stderr, "git-commits-v1: %v\n", err)
		return 1
	}
	return 0
}

// recentSubjects returns the first lines of this repository's last 500 commits,
// or none when there's no repository or no commits yet.
func recentSubjects() []string {
	out, err := exec.Command("git", "log", "--max-count=500", "--format=%s").Output()
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}
