package main

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// A Type is one commit type: the key written in a message's first line, what it
// means, and where it comes from.
type Type struct {
	Key         string `yaml:"key"`
	Description string `yaml:"description"`
	Source      string `yaml:"source"`
}

// A Source is a published convention that types can name as where they come from.
type Source struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

// A TypeList is a type list file: this convention's types.yml, or a project's own
// list that replaces it.
type TypeList struct {
	Sources map[string]Source `yaml:"sources"`
	Types   []Type            `yaml:"types"`
}

// LoadTypes reads a type list. It refuses anything malformed, including a field
// it doesn't know, so a mistake in the file fails loudly instead of being ignored.
func LoadTypes(data []byte) (TypeList, error) {
	var list TypeList
	if err := yaml.Load(data, &list, yaml.WithKnownFields(true)); err != nil {
		return TypeList{}, fmt.Errorf("reading the type list: %w", err)
	}
	if len(list.Types) == 0 {
		return TypeList{}, errors.New("the type list has no types")
	}
	for i, t := range list.Types {
		if t.Key == "" {
			return TypeList{}, fmt.Errorf("type number %d in the list has no key", i+1)
		}
		if _, ok := list.Sources[t.Source]; t.Source != "" && !ok {
			return TypeList{}, fmt.Errorf("type %q names the source %q, which isn't listed under sources", t.Key, t.Source)
		}
	}
	return list, nil
}

// Keys returns the type keys, in the list's order.
func (l TypeList) Keys() []string {
	keys := make([]string, 0, len(l.Types))
	for _, t := range l.Types {
		keys = append(keys, t.Key)
	}
	return keys
}

var (
	// type(scope)!: description, with the scope and ! optional.
	headerRe = regexp.MustCompile(`^([a-z]+)(\([^()]+\))?(!)?: (.*)$`)
	// key: value, where the key is a word token with - in place of spaces.
	footerRe = regexp.MustCompile(`^([A-Za-z0-9-]+): (.+)$`)
	// Messages git writes itself, which are outside the convention (see README.md):
	// merges, and the fixup!/squash!/amend! commits folded into an earlier commit.
	exemptRe = regexp.MustCompile(`^(Merge (branch|branches|remote-tracking branch|tag|commit|pull request) |(fixup|squash|amend)! )`)
)

// The line git commit --verbose adds above the diff; nothing below it is part of the message.
const scissors = "# ------------------------ >8 ------------------------"

// Check checks a commit message against this convention and returns each problem
// it finds, or none when the message follows it. types is the list the message's
// type must be in. replaced says types is a project's own list, given for a
// commits-types footer, rather than this convention's types.yml.
func Check(message string, types TypeList, replaced bool) []string {
	lines := messageLines(message)
	if len(lines) == 0 {
		return []string{"the message is empty"}
	}
	if exemptRe.MatchString(lines[0]) {
		return nil
	}

	var problems []string
	add := func(format string, a ...any) {
		problems = append(problems, fmt.Sprintf(format, a...))
	}

	// Header
	header, typ := lines[0], ""
	if m := headerRe.FindStringSubmatch(header); m != nil {
		typ = m[1]
		if strings.TrimSpace(m[4]) == "" {
			add("the first line has no description after the colon: %s", header)
		}
	} else {
		add("the first line isn't 'type(scope): description' (scope optional): %s", header)
	}

	// Body: anything after the header starts after a blank line.
	if len(lines) > 1 && lines[1] != "" {
		add("the second line must be blank, to separate the first line from the rest: %s", lines[1])
	}

	// Footers: the last paragraph, after a blank line, made of key: value lines.
	lastBlank := 0
	for i := 1; i < len(lines); i++ {
		if lines[i] == "" {
			lastBlank = i
		}
	}
	hasConvention, hasTypes := false, false
	if lastBlank > 0 {
		var bad []string
		found := 0
		for _, line := range lines[lastBlank+1:] {
			m := footerRe.FindStringSubmatch(line)
			if m == nil {
				bad = append(bad, line)
				continue
			}
			found++
			switch m[1] {
			case "commits-convention":
				hasConvention = true
			case "commits-types":
				hasTypes = true
			}
		}
		// With no footer-shaped lines at all, the last paragraph is the body:
		// report the missing footer below, not every body line.
		if found > 0 {
			for _, line := range bad {
				add("footer line isn't 'key: value': %s", line)
			}
		}
	}
	if !hasConvention {
		add("missing the commits-convention footer, a link to the convention version this commit follows")
	}

	// The list used must match the footers.
	switch {
	case hasTypes && !replaced:
		add("the commits-types footer links a project's type list; that list has to be given to check against")
	case replaced && !hasTypes:
		add("a project's type list was given, but the message has no commits-types footer saying which list it uses")
	}

	// Type
	if typ != "" && !slices.Contains(types.Keys(), typ) {
		add("%q isn't in the type list", typ)
	}
	return problems
}

// messageLines splits a message the way git keeps it: comment lines skipped,
// nothing after the scissors line, and no blank lines at the end.
func messageLines(message string) []string {
	var lines []string
	for _, line := range strings.Split(message, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.HasPrefix(line, scissors) {
			break
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		lines = append(lines, line)
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}
