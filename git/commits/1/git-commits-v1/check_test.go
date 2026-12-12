package main

import (
	"slices"
	"strings"
	"testing"
)

const convention = "https://github.com/wfordwfu/conventions/tree/main/git/commits/1"

// A small stand-in for types.yml, and a project's own list that replaces it:
// the project's has "feature" but no "fix".
var (
	defaults = TypeList{Types: []Type{{Key: "feat"}, {Key: "fix"}, {Key: "docs"}}}
	project  = TypeList{Types: []Type{{Key: "feature"}}}
)

func TestCheck(t *testing.T) {
	tests := []struct {
		name     string
		msg      string
		types    TypeList
		replaced bool // types is a project's own list, given for a commits-types footer
		ok       bool
	}{
		// Good messages
		{"type, scope and footer", "fix(zsh): guard brew completions when brew is missing\n\ncommits-convention: " + convention + "\n", defaults, false, true},
		{"no scope, with a body", "docs: add commit guide\n\nExplains the parts of a commit message.\n\ncommits-convention: " + convention + "\n", defaults, false, true},
		{"breaking change marker", "feat!: drop the old option\n\ncommits-convention: " + convention + "\n", defaults, false, true},
		{"type from a commits-types override", "feature: add something\n\ncommits-convention: " + convention + "\ncommits-types: https://example.com/types.yml\n", project, true, true},
		{"comment lines are ignored", "fix: guard brew completions\n\ncommits-convention: " + convention + "\n# Types: feat, fix, docs\n", defaults, false, true},
		{"everything after the scissors line is ignored", "fix: guard brew completions\n\ncommits-convention: " + convention + "\n# ------------------------ >8 ------------------------\ndiff --git a/x b/x\n", defaults, false, true},

		// Header
		{"missing colon after the scope", "docs(commits) clarify commit elements\n\ncommits-convention: " + convention + "\n", defaults, false, false},
		{"empty description", "fix: \n\ncommits-convention: " + convention + "\n", defaults, false, false},
		{"type not in the convention's list", "feature: add something\n\ncommits-convention: " + convention + "\n", defaults, false, false},
		{"default type not in the commits-types override", "fix: guard brew completions\n\ncommits-convention: " + convention + "\ncommits-types: https://example.com/types.yml\n", project, true, false},

		// Body
		{"no blank line after the header", "fix: guard brew completions\ncommits-convention: " + convention + "\n", defaults, false, false},

		// Footers
		{"no footers", "fix: guard brew completions\n", defaults, false, false},
		{"commits-types without commits-convention", "feature: add something\n\ncommits-types: https://example.com/types.yml\n", project, true, false},
		{"footer without ': '", "fix: guard brew completions\n\ncommits-convention " + convention + "\n", defaults, false, false},

		// The list used must match the footers
		{"commits-types footer, but no list given for it", "feature: add something\n\ncommits-convention: " + convention + "\ncommits-types: https://example.com/types.yml\n", defaults, false, false},
		{"list given, but no commits-types footer", "feature: add something\n\ncommits-convention: " + convention + "\n", project, true, false},

		// Messages git writes itself, which are outside the convention
		{"merge of a branch", "Merge branch 'main' of github.com:wfordwfu/dotfiles\n", defaults, false, true},
		{"merge of a remote-tracking branch", "Merge remote-tracking branch 'origin/main'\n", defaults, false, true},
		{"merge of a pull request", "Merge pull request #12 from wfordwfu/topic\n\nfeat: add a thing\n", defaults, false, true},
		{"fixup commit", "fixup! feat(zsh): guard brew completions\n", defaults, false, true},
		{"squash commit", "squash! feat(zsh): guard brew completions\n\nFolds in the test I forgot.\n", defaults, false, true},
		{"amend commit", "amend! feat(zsh): guard brew completions\n\nfeat(zsh): guard brew completions when brew is missing\n", defaults, false, true},
		{"a message that only starts with Merge", "Merge my changes\n\ncommits-convention: " + convention + "\n", defaults, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			problems := Check(tt.msg, tt.types, tt.replaced)
			if tt.ok && len(problems) > 0 {
				t.Errorf("want no problems, got:\n%s", strings.Join(problems, "\n"))
			}
			if !tt.ok && len(problems) == 0 {
				t.Errorf("want problems, got none")
			}
			for _, p := range problems {
				if strings.TrimSpace(p) == "" {
					t.Errorf("a problem has no reason")
				}
			}
		})
	}
}

func TestLoadTypes(t *testing.T) {
	t.Run("reads the types and their sources", func(t *testing.T) {
		data := []byte(`sources:
  conventional-commits:
    name: Conventional Commits 1.0.0
    url: https://www.conventionalcommits.org/en/v1.0.0/
types:
  - key: feat
    description: Adds a new capability.
    source: conventional-commits
  - key: fix
    description: Corrects behavior that was wrong.
    source: conventional-commits
`)
		list, err := LoadTypes(data)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := list.Keys(); !slices.Equal(got, []string{"feat", "fix"}) {
			t.Errorf("keys = %v, want [feat fix]", got)
		}
		if got := list.Types[0].Description; got != "Adds a new capability." {
			t.Errorf("description = %q", got)
		}
	})

	failures := []struct {
		name string
		data string
	}{
		{"a misspelled field", "types:\n  - key: feat\n    descripton: Adds a new capability.\n"},
		{"no types", "types: []\n"},
		{"a type without a key", "types:\n  - description: Adds a new capability.\n"},
		{"a source that isn't listed", "types:\n  - key: feat\n    source: nowhere\n"},
		{"not YAML", "types: [unclosed\n"},
	}
	for _, tt := range failures {
		t.Run("refuses "+tt.name, func(t *testing.T) {
			if _, err := LoadTypes([]byte(tt.data)); err == nil {
				t.Errorf("want an error, got none")
			}
		})
	}
}
