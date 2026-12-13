package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// Compose asks for each part of a message's first line (type, scope, whether it's
// a breaking change, and the description) and returns the line. Answers are read
// from in, one per line; questions and the choices offered are written to out.
// An answer that can't be used is asked for again. If in runs out before the line
// is complete, Compose returns an error rather than a partial line.
func Compose(in io.Reader, out io.Writer, types TypeList, scopes []string) (string, error) {
	answers := bufio.NewScanner(in)
	ask := func(question string) (string, error) {
		fmt.Fprint(out, question)
		if !answers.Scan() {
			if err := answers.Err(); err != nil {
				return "", err
			}
			return "", errors.New("stopped before the first line was complete")
		}
		return strings.TrimSpace(answers.Text()), nil
	}

	// Type: by number or by name.
	keys := types.Keys()
	width := 0
	for _, k := range keys {
		width = max(width, len(k))
	}
	fmt.Fprintln(out, "Types:")
	for i, t := range types.Types {
		fmt.Fprintf(out, "  %2d  %-*s  %s\n", i+1, width, t.Key, t.Description)
	}
	typ := ""
	for typ == "" {
		answer, err := ask("Type (number or name): ")
		if err != nil {
			return "", err
		}
		if typ = pick(answer, keys); typ == "" {
			fmt.Fprintf(out, "%q isn't one of the types above.\n", answer)
		}
	}

	// Scope: by number, by name (used before or new), or none.
	if len(scopes) > 0 {
		fmt.Fprintln(out, "Scopes used in this repo:")
		for i, s := range scopes {
			fmt.Fprintf(out, "  %2d  %s\n", i+1, s)
		}
	}
	scope := ""
	for {
		answer, err := ask("Scope (number, a name, or Enter for none): ")
		if err != nil {
			return "", err
		}
		if answer == "" {
			break
		}
		if scope = pick(answer, scopes); scope != "" {
			break
		}
		if _, isNumber := strconv.Atoi(answer); isNumber == nil {
			fmt.Fprintf(out, "There's no scope number %s.\n", answer)
			continue
		}
		if strings.ContainsAny(answer, "() \t") {
			fmt.Fprintln(out, "A scope can't contain parentheses or spaces.")
			continue
		}
		scope = answer // a new scope
		break
	}

	// Breaking change: the ! after the type and scope.
	answer, err := ask("Breaking change? (y/N): ")
	if err != nil {
		return "", err
	}
	breaking := slices.Contains([]string{"y", "yes"}, strings.ToLower(answer))

	// Description: one line, not empty.
	description := ""
	for description == "" {
		if description, err = ask("Description: "); err != nil {
			return "", err
		}
		if description == "" {
			fmt.Fprintln(out, "The description can't be empty.")
		}
	}

	header := typ
	if scope != "" {
		header += "(" + scope + ")"
	}
	if breaking {
		header += "!"
	}
	return header + ": " + description, nil
}

// pick returns the option an answer names, by its number in the list (from 1)
// or by the option itself, or "" when it names none of them.
func pick(answer string, options []string) string {
	if n, err := strconv.Atoi(answer); err == nil {
		if n >= 1 && n <= len(options) {
			return options[n-1]
		}
		return ""
	}
	if slices.Contains(options, answer) {
		return answer
	}
	return ""
}

// ScopesFromSubjects returns the scopes used in earlier first lines, each once,
// in alphabetical order. Lines that don't follow the convention are skipped.
func ScopesFromSubjects(subjects []string) []string {
	var scopes []string
	for _, s := range subjects {
		m := headerRe.FindStringSubmatch(s)
		if m == nil || m[2] == "" {
			continue
		}
		if scope := strings.Trim(m[2], "()"); !slices.Contains(scopes, scope) {
			scopes = append(scopes, scope)
		}
	}
	slices.Sort(scopes)
	return scopes
}

// WithHeader puts header at the top of a new message, above what git wrote there
// (its comment lines), with a blank line between. It refuses a message that
// already has text, so it can never overwrite one.
func WithHeader(message, header string) (string, error) {
	if len(messageLines(message)) > 0 {
		return "", errors.New("the message already has text; write only fills in a new one")
	}
	return header + "\n\n" + strings.TrimLeft(message, "\n"), nil
}
