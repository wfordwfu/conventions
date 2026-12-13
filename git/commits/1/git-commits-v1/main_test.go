package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// writeFile writes content to name in dir and returns the file's path.
func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// The convention folder for these tests: a types.yml with two types.
func conventionFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "types.yml", "types:\n  - key: feat\n    description: Adds a new capability.\n  - key: fix\n    description: Corrects behavior that was wrong.\n")
	return dir
}

// The check command your commit-msg hook calls:
// git-commits-v1 check [--types <file>] <message-file>.
func TestRunCheck(t *testing.T) {
	dir := conventionFolder(t)
	projectTypes := writeFile(t, dir, "project-types.yml", "types:\n  - key: feature\n    description: A new feature.\n")
	good := writeFile(t, dir, "good", "fix: guard brew completions\n\ncommits-convention: "+convention+"\n")
	bad := writeFile(t, dir, "bad", "docs(commits) clarify commit elements\n")
	override := writeFile(t, dir, "override", "feature: add something\n\ncommits-convention: "+convention+"\ncommits-types: https://example.com/types.yml\n")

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
			code := run(tt.args, strings.NewReader(""), &stdout, &stderr, tt.convention)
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

// gitRepo makes a repository whose commits have the given first lines, and
// moves the test into it. Your own git config and hooks are ignored.
func gitRepo(t *testing.T, subjects ...string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := t.TempDir()
	t.Chdir(dir)
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	for _, s := range subjects {
		git("commit", "-q", "--allow-empty", "-m", s)
	}
}

// The write command your prepare-commit-msg hook calls:
// git-commits-v1 write [--types <file>] <message-file>. It asks on stdin and
// stdout, and puts the first line at the top of the message file.
func TestRunWrite(t *testing.T) {
	const fresh = "\n# Please enter the commit message for your changes.\n"

	t.Run("writes the first line into a new message", func(t *testing.T) {
		gitRepo(t)
		dir := conventionFolder(t)
		msg := writeFile(t, dir, "COMMIT_EDITMSG", fresh)
		var stdout, stderr bytes.Buffer
		code := run([]string{"write", msg}, strings.NewReader("2\n\nn\nguard brew completions\n"), &stdout, &stderr, dir)
		if code != 0 {
			t.Fatalf("exit status = %d; stderr:\n%s", code, stderr.String())
		}
		got, _ := os.ReadFile(msg)
		if want := "fix: guard brew completions\n\n# Please enter the commit message for your changes.\n"; string(got) != want {
			t.Errorf("message = %q, want %q", got, want)
		}
	})

	t.Run("offers the scopes this repo has used", func(t *testing.T) {
		gitRepo(t, "feat(zsh): add conventionsupdate", "fix(git): check commit messages")
		dir := conventionFolder(t)
		msg := writeFile(t, dir, "COMMIT_EDITMSG", fresh)
		var stdout, stderr bytes.Buffer
		if code := run([]string{"write", msg}, strings.NewReader("1\n2\nn\nadd a launcher\n"), &stdout, &stderr, dir); code != 0 {
			t.Fatalf("exit status = %d; stderr:\n%s", code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "zsh") || !strings.Contains(stdout.String(), "git") {
			t.Errorf("scopes not offered:\n%s", stdout.String())
		}
		got, _ := os.ReadFile(msg)
		if !strings.HasPrefix(string(got), "feat(zsh): add a launcher\n") {
			t.Errorf("message = %q", got)
		}
	})

	t.Run("uses a project's own list given with --types", func(t *testing.T) {
		gitRepo(t)
		dir := conventionFolder(t)
		projectTypes := writeFile(t, dir, "project-types.yml", "types:\n  - key: feature\n    description: A new feature.\n")
		msg := writeFile(t, dir, "COMMIT_EDITMSG", fresh)
		var stdout, stderr bytes.Buffer
		if code := run([]string{"write", "--types", projectTypes, msg}, strings.NewReader("feature\n\nn\nadd something\n"), &stdout, &stderr, dir); code != 0 {
			t.Fatalf("exit status = %d; stderr:\n%s", code, stderr.String())
		}
		got, _ := os.ReadFile(msg)
		if !strings.HasPrefix(string(got), "feature: add something\n") {
			t.Errorf("message = %q", got)
		}
	})

	failures := []struct {
		name    string
		message string
		answers string
		code    int
	}{
		{"a message that already has text is left alone", "fix: something\n" + fresh, "1\n\nn\nother\n", 1},
		{"answers that stop early leave the message alone", fresh, "1\n", 1},
	}
	for _, tt := range failures {
		t.Run(tt.name, func(t *testing.T) {
			gitRepo(t)
			dir := conventionFolder(t)
			msg := writeFile(t, dir, "COMMIT_EDITMSG", tt.message)
			var stdout, stderr bytes.Buffer
			if code := run([]string{"write", msg}, strings.NewReader(tt.answers), &stdout, &stderr, dir); code != tt.code {
				t.Errorf("exit status = %d, want %d", code, tt.code)
			}
			if got, _ := os.ReadFile(msg); string(got) != tt.message {
				t.Errorf("message changed to %q", got)
			}
			if !strings.Contains(stderr.String(), "git-commits-v1: ") {
				t.Errorf("no reason given: %q", stderr.String())
			}
		})
	}

	t.Run("no message file", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if code := run([]string{"write"}, strings.NewReader(""), &stdout, &stderr, t.TempDir()); code != 2 {
			t.Errorf("exit status = %d, want 2", code)
		}
		if !strings.Contains(stderr.String(), "git-commits-v1 write") {
			t.Errorf("usage doesn't mention write: %q", stderr.String())
		}
	})
}
