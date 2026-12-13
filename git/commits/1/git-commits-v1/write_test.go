package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

// Compose asks for each part of the first line and returns it. Answers come from
// in, one per line; questions and the choices offered go to out.
func TestCompose(t *testing.T) {
	types := TypeList{Types: []Type{
		{Key: "feat", Description: "Adds a new capability."},
		{Key: "fix", Description: "Corrects behavior that was wrong."},
		{Key: "docs", Description: "Changes documentation only."},
	}}
	scopes := []string{"git", "zsh"}

	tests := []struct {
		name    string
		answers string // type, scope, breaking, description: one per line
		header  string
	}{
		{"everything by number", "2\n2\nn\nguard brew completions\n", "fix(zsh): guard brew completions"},
		{"type by name, no scope", "docs\n\n\nadd a guide\n", "docs: add a guide"},
		{"scope by name", "feat\ngit\nn\nadd hooks\n", "feat(git): add hooks"},
		{"a new scope", "feat\nemacs\nn\nadd a minimal config\n", "feat(emacs): add a minimal config"},
		{"breaking, with a scope", "1\n1\ny\ndrop the old option\n", "feat(git)!: drop the old option"},
		{"breaking, without a scope", "feat\n\nyes\ndrop the old option\n", "feat!: drop the old option"},
		{"a type that isn't in the list is asked again", "feature\n1\n\nn\nadd something\n", "feat: add something"},
		{"a number out of range is asked again", "9\n1\n\nn\nadd something\n", "feat: add something"},
		{"a scope with parentheses is asked again", "1\n(bad)\n\nn\nadd something\n", "feat: add something"},
		{"an empty description is asked again", "1\n\nn\n\n  \nadd something\n", "feat: add something"},
		{"surrounding spaces are trimmed", " fix \n zsh \n n \n  guard brew completions  \n", "fix(zsh): guard brew completions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			header, err := Compose(strings.NewReader(tt.answers), &out, types, scopes)
			if err != nil {
				t.Fatalf("unexpected error: %v\noutput:\n%s", err, out.String())
			}
			if header != tt.header {
				t.Errorf("header = %q, want %q", header, tt.header)
			}
		})
	}

	t.Run("shows each type with its description, and the scopes used before", func(t *testing.T) {
		var out bytes.Buffer
		if _, err := Compose(strings.NewReader("1\n\nn\nx\n"), &out, types, scopes); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"feat", "Adds a new capability.", "docs", "Changes documentation only.", "git", "zsh"} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("output doesn't show %q:\n%s", want, out.String())
			}
		}
	})

	t.Run("running out of answers stops with an error", func(t *testing.T) {
		var out bytes.Buffer
		if _, err := Compose(strings.NewReader("1\n"), &out, types, scopes); err == nil {
			t.Error("want an error, got none")
		}
	})
}

// ScopesFromSubjects collects the scopes used in earlier first lines.
func TestScopesFromSubjects(t *testing.T) {
	subjects := []string{
		"feat(zsh): add conventionsupdate",
		"fix(git)!: stop tracking the lockfile",
		"docs: update the README",
		"feat(zsh): add vconfigit",
		"Merge branch 'main'",
		"chore(nvim): update plugins",
	}
	if got := ScopesFromSubjects(subjects); !slices.Equal(got, []string{"git", "nvim", "zsh"}) {
		t.Errorf("scopes = %v, want [git nvim zsh]", got)
	}
}

// WithHeader puts the first line at the top of a new message, keeping what git
// wrote there (its comment lines), and refuses a message that already has text.
func TestWithHeader(t *testing.T) {
	t.Run("a new message keeps git's comments below the header", func(t *testing.T) {
		got, err := WithHeader("\n# Please enter the commit message for your changes.\n", "fix: guard brew completions")
		if err != nil {
			t.Fatal(err)
		}
		want := "fix: guard brew completions\n\n# Please enter the commit message for your changes.\n"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
	t.Run("a message that already has text is refused", func(t *testing.T) {
		if _, err := WithHeader("fix: something\n\n# Please enter\n", "feat: other"); err == nil {
			t.Error("want an error, got none")
		}
	})
}
