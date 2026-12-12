package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The command your hooks call: git-commits-v1 check [--types <file>] <message-file>.
// It reads the convention's types.yml from the convention folder (the folder above
// the program), or a project's own list given with --types.
func TestRunCheck(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	// A stand-in convention folder, and a project's own type list
	write("types.yml", "types:\n  - key: feat\n    description: Adds a new capability.\n  - key: fix\n    description: Corrects behavior that was wrong.\n")
	projectTypes := write("project-types.yml", "types:\n  - key: feature\n    description: A new feature.\n")
	good := write("good", "fix: guard brew completions\n\ncommits-convention: "+convention+"\n")
	bad := write("bad", "docs(commits) clarify commit elements\n")
	override := write("override", "feature: add something\n\ncommits-convention: "+convention+"\ncommits-types: https://example.com/types.yml\n")

	tests := []struct {
		name       string
		args       []string
		convention string // the folder holding the convention's types.yml
		code       int
		stderr     []string // each must appear in what it prints to stderr
	}{
		{"a good message passes quietly", []string{"check", good}, dir, 0, nil},
		{"a bad message fails with its reasons", []string{"check", bad}, dir, 1, []string{"git-commits-v1: ", "the first line isn't", "missing the commits-convention footer"}},
		{"a project's own list, given with --types", []string{"check", "--types", projectTypes, override}, dir, 0, nil},
		{"a --types list that can't be read", []string{"check", "--types", filepath.Join(dir, "missing.yml"), override}, dir, 1, []string{"missing.yml"}},
		{"a convention folder without types.yml", []string{"check", good}, t.TempDir(), 1, []string{"types.yml"}},
		{"a message file that can't be read", []string{"check", filepath.Join(dir, "missing")}, dir, 2, []string{"usage: git-commits-v1 check"}},
		{"no command", nil, dir, 2, []string{"usage: git-commits-v1 check"}},
		{"an unknown command", []string{"lint", good}, dir, 2, []string{"usage: git-commits-v1 check"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr, tt.convention)
			if code != tt.code {
				t.Errorf("exit status = %d, want %d; stderr:\n%s", code, tt.code, stderr.String())
			}
			if tt.code == 0 && stderr.Len() > 0 {
				t.Errorf("want no output, got:\n%s", stderr.String())
			}
			for _, w := range tt.stderr {
				if !strings.Contains(stderr.String(), w) {
					t.Errorf("stderr %q doesn't contain %q", stderr.String(), w)
				}
			}
		})
	}
}
